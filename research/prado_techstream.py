#!/usr/bin/env python3
"""Compare a small read-only GRJ/P3 profile in two local Toyota databases.

No installer or installed application is run. Use the default layout described
in docs/prado-obd.md, or supply two already extracted EU database directories.
The program doesn't create an application database or transmit anything.
"""

import argparse
from pathlib import Path
import struct
import subprocess
import tempfile

# Only the controllers used for diagnostics. Occupant detection is a reference
# for interpreting the DTC slots and is NOT on the selected vehicle profile.
SYSTEMS = {
    1: ("Engine_P3", 0x13),
    55: ("CCS_P3", 0x13),
    8: ("ABS_P3", 0x29),
    12: ("AHC_P3", 0x38),
    15: ("A_B_P3", 0x58),
    47: ("Body_New_P3", 0x40),
    21: ("D_Door_P3", 0xA1),
}
REFERENCE = "OCC_DETECT_P3"
FILES = ["Toyota", "M_English", REFERENCE] + [k for k, addr in SYSTEMS.values()]


def check(valid, message):
    if not valid:
        raise ValueError(message)


def u16(data, pos=0):
    return struct.unpack_from("<H", data, pos)[0]


def u32(data, pos=0):
    return struct.unpack_from("<I", data, pos)[0]


def unpack_data(data):
    """A length, marker and a 4 KiB LZSS window, with LSB-first flags."""
    size = u32(data)
    check(size <= 32 * 1024 * 1024 and data[4] == 255, "unknown section format")
    window = bytearray(4096)
    out = bytearray()
    i, cursor = 5, 0xFEE
    while len(out) < size:
        flags = data[i]
        i += 1
        for bit in range(8):
            if len(out) == size:
                break
            literal = flags & (1 << bit)
            if literal:
                start, length = i, 1
                i += 1
            else:
                start = data[i] | ((data[i+1] & 0xF0) << 4)
                length = 3 + (data[i+1] & 15)
                i += 2
            for j in range(length):
                b = data[start] if literal else window[(start + j) & 4095]
                out.append(b)
                window[cursor] = b
                cursor = (cursor + 1) & 4095
    check(len(out) == size, "bad section length")
    return out


class Database:
    def __init__(self, root, name):
        self.data = (root / (name + ".ddb")).read_bytes()
        check(self.data[10:28] == b"DiagTool DataCtrl\0", "not a DataCtrl file")

    def section(self, number):
        start = u32(self.data, 36 + number * 4)
        if not start:
            return 0, b""
        ident, count, size = struct.unpack_from("<HII", self.data, start)
        check(ident in (number, number + 256), "unknown table format")
        contents = self.data[start+10:start+10+size]
        check(len(contents) == size, "short table")
        return count, unpack_data(contents) if ident > 255 else contents

    def rows(self, number):
        count, data = self.section(number)
        if count:
            check(len(data) >= count and len(data) % count == 0, "uneven records")
            width = len(data) // count
            for i in range(0, len(data), width):
                yield data[i:i+width]

    def pool(self):
        count, data = self.section(0)
        check(len(data) >= count*6, "short string index")

        def item(index):
            check(1 <= index <= count, "invalid string index")
            offset, length = struct.unpack_from("<IH", data, 6*(index-1))
            start = count*6 + offset
            check(start + length <= len(data), "short string")
            return bytes(data[start:start+length])
        return item


def label(data):
    return data.decode("utf-16le").split("\0", 1)[0]


def routes(master):
    # Match the slow-init GRJ record. Later variants use different routes.
    ids = {u16(r, 50) for r in master.rows(41) if r[2:6] == b"\x11GRJ"}
    check(ids == {43}, "unexpected GRJ profile")
    groups = {u16(r, 6) for r in master.rows(5) if u16(r, 4) in ids}
    systems = {(u16(r, 6), r[19]) for r in master.rows(44) if u16(r, 4) in groups}
    index = {(u16(r, 2), r[4]) for r in master.rows(57) if u16(r) in ids}
    names = {u16(r, 68): label(r[:40]) for r in master.rows(16)}
    rates = {u16(r, 4): u32(r) for r in master.rows(15)}
    links = list(master.rows(13))
    for category, (name, address) in SYSTEMS.items():
        check(names[category] == name + ".ddb", "unexpected module name")
        check((category, 17) in systems & index, "missing GRJ module " + name)
        found = {(u16(r, 8), rates[u16(r, 2)]) for r in links
                 if u16(r) == category and r[{24: 22, 28: 24}[len(r)]] == 17}
        check(found == {(address, 9600)}, "unexpected link for " + name)


def commands(master, modern):
    # The newer catalogue identifies protocol strings starting at 10001.
    pool = master.pool()
    templates = {u16(r): r for r in master.rows(17)}
    result = {k: set() for k in (*SYSTEMS, 59)}
    for r in master.rows(18):
        category, slot = u16(r), u16(r, 2)
        if category not in result or slot not in (7, 8, 10, 11, 15, 16, 21) or u16(r, 8):
            continue
        tpl = templates[u16(r, 6)]
        parts = [pool(i - (10000 if modern else 0)).hex().upper() if i else ""
                 for i in (u16(tpl, 2), u16(tpl, 4), u16(tpl, 6))]
        result[category].add((slot, *parts))
    for key in (15, 59):
        for slot, ident in ((7, "E1"), (8, "E2")):
            check((slot, "21"+ident, "0000FF", "61"+ident) in result[key], "DTC layout")
    return result


def signals(db, message):
    units = {u16(r, 4): message(u32(r)) for r in db.rows(15) if u32(r)}
    scales = {u16(r, 12): (*struct.unpack_from("<iii", r), r[20], r[21], units.get(u16(r, 14), ""))
              for r in db.rows(13)}
    for record in db.rows(10):
        check(len(record) in (84, 104), "unknown field layout")
        r = record[-36:]
        if r[-2] or not u32(r):
            continue
        first, last = u16(r, 14), u16(r, 16)
        yield (r[-5], first, last, message(u32(r)), scales.get(u16(r, 12)))


def inspect(root, modern):
    master = Database(root, "Toyota")
    routes(master)
    requests = commands(master, modern)
    messages = Database(root, "M_English").pool()

    def message(index):
        return label(messages(index))
    fields = {}
    for key, (name, address) in SYSTEMS.items():
        db = Database(root, name)
        fields[key] = set(signals(db, message))
        if key == 15:
            check(not fields[key], "unexpected SRS data list")
            dtcs = {u16(r, 20): label(r[:10]) for r in db.rows(5)}
            check(dtcs.get(0x9153) == "B1153", "unrecognised SRS code")
        if key == 47:
            for start, switch in ((8, "D"), (9, "P")):
                check(any(f[:4] == (0xE2, start, start, switch+" Seat Buckle SW")
                          for f in fields[key]), "body switch layout")
    reference = set(signals(Database(root, REFERENCE), message))
    for pid, period in ((0xE1, "Present"), (0xE2, "Past")):
        check(any(f[:4] == (pid, 0, 7, "Number of "+period+" DTC") for f in reference),
              "reference counter layout")
    return requests, fields


def extract(src, dest):
    old = dest / "old.pkg"
    with old.open("wb") as package:
        subprocess.run(["bsdtar", "-xOf", src / "Techstream 9.10.037.rar",
                        "Techstream 9.10.037/Toyota Techstream V9.10.037.exe"],
                       stdout=package, check=True)
    new = src / "GTSplus-v2025.04.001/EU/Setup_DB.exe"
    for package, group in ((old, "Techstream_DB_EU"), (new, "GTSPlus")):
        subprocess.run(["unshield", "-g", group, "-d", dest, "x", package,
                        *(name + ".ddb" for name in FILES)], check=True,
                       stdout=subprocess.DEVNULL)
    return dest / "Techstream_DB_EU", dest / "GTSPlus/EU/DB/Gen"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--extracted", metavar=("OLD", "NEW"), type=Path, nargs=2)
    parser.add_argument("--field", help="show a specific signal group, e.g. 40:21E2")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory() as tmp:
        roots = args.extracted or extract(Path(__file__).parent / "techstream", Path(tmp))
        old, new = [inspect(root, i == 1) for i, root in enumerate(roots)]
    check(old[0] == new[0], "read service templates differ")
    print("GRJ profile 43, route 0x11, 9600 baud. Both catalogues agree.")
    for k, (name, addr) in SYSTEMS.items():
        fields = old[1][k] & new[1][k]
        requests = sorted({t[1] for t in old[0][k]})
        print(f"{addr:02X}  {name:14}  {len(fields):3} matching fields   {' '.join(requests)}")
        service = "01" if addr == 0x13 else "21"
        for pid, a, b, signal, scale in sorted(fields):
            if args.field and args.field.upper() == f"{addr:02X}:{service}{pid:02X}":
                value = f"{chr(65+a//8)}.{7-a%8}" if a == b else f"bits {a}–{b}, scale {scale}"
                print(f"    {signal}   {value}")
    print("58 SRS 9153 → B1153. E1/E2 count interpretation is inferred from matching slots.")
    print("40 body 21E2 driver B.7, passenger B.6. Physical polarity is untested.")


if __name__ == "__main__":
    main()
