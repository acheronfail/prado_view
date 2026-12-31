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
import unicodedata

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
FILES = ["Toyota", "M_English", "A_B_P4", "A_B_CAN_P4", REFERENCE] + [k for k, addr in SYSTEMS.values()]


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
    profiles = {u16(r, 4): r for r in master.rows(15)}
    links = list(master.rows(13))
    for category, (name, address) in SYSTEMS.items():
        check(names[category] == name + ".ddb", "unexpected module name")
        check((category, 17) in systems & index, "missing GRJ module " + name)
        selected = [(u16(r, 8), profiles[u16(r, 2)]) for r in links
                    if u16(r) == category and r[{24: 22, 28: 24}[len(r)]] == 17]
        found = {(target, u32(profile)) for target, profile in selected}
        check(found == {(address, 9600)}, "unexpected link for " + name)
        # T15 contains two identical timing entries. The values differ
        # between controller families even at the same line rate. No
        # claim that either is an ELM327 ST register or an init timeout.
        timing = 250 if category in (47, 21) else 100 if category in (1, 55) else 55
        check(all(u16(p, 32) == u16(p, 50) == timing and u16(p, 36) == 5000 for _, p in selected),
              "unexpected link timing for " + name)


def commands(master, modern):
    # The newer catalogue identifies protocol strings starting at 10001.
    pool = master.pool()
    templates = {u16(r): r for r in master.rows(17)}
    def part(tpl, offset):
        index = u16(tpl, offset)
        return pool(index - (10000 if modern else 0)) if index else b""

    flags = {(part(t, 4), part(t, 6)) for t in templates.values() if part(t, 2) == b"\x01\xd8"}
    check(flags == {(bytes([255, 255, 1 << bit]), bytes([0x41, 0xd8, 1 << bit]))
                    for bit in range(8)}, "unexpected D8 bit tests")
    result = {k: set() for k in (*SYSTEMS, 59)}
    for r in master.rows(18):
        category, slot = u16(r), u16(r, 2)
        startup = category in (21, 47) and slot in (104, 105, 107)
        if category not in result or u16(r, 8) or (not startup and slot not in (7, 8, 10, 11, 15, 16, 21)):
            continue
        tpl = templates[u16(r, 6)]
        parts = [part(tpl, offset).hex().upper() for offset in (2, 4, 6)]
        result[category].add((slot, *parts))
    # Templates do not specify the adapter's physical wake-up sequence.
    for key in (21, 47):
        check({(104, "81", "", ""), (105, "2100", "", "61"), (107, "2100", "", "61")}
              <= result[key], "body and door startup")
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


def choices(db, message, pid, first):
    # T10 references the enum by number. T14 stores the display order
    # separately from the wire value. The latter moved in GTS+.
    enums = {u16(r, 22) for row in db.rows(10) for r in [row[-36:]]
             if not r[-2] and r[-5] == pid and u16(r, 14) == first}
    check(len(enums) == 1 and 0 not in enums, "ambiguous value definition")
    result = {}
    for row in db.rows(14):
        key, offset = {20: (4, 10), 24: (12, 4)}[len(row)]
        if u16(row, key) in enums:
            result[u32(row, offset)] = message(u32(row))
    return result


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
        if key == 1:
            check({(1, 0, 0, "MIL Status"), (1, 1, 7, "Number of Emission DTC")} <=
                  {f[:4] for f in fields[key]}, "unexpected first status byte")
            check(choices(db, message, 0xd1, 0) ==
                  {1: "NO EGR", 2: "EGR GAS", 3: "MAP", 4: "OTHERS"}, "EGR type")
            check(choices(db, message, 0xb1, 0) == {0: "OK", 1: "NG"}, "judder")
            # Reviewed direct reads for this vehicle's short A0 response.
            shape = {(pid, a, b): scale for pid, a, b, _, scale in fields[key]}
            for pid, scale in {
                0x81: (25, 32, 0, 0, 1, "V"), 0x82: (64, 25, 0, 0, 1, "ms"),
                0x83: (25, 8, 0, 0, 2, ""), 0x84: (125, 16, 0, 0, 3, ""),
                0x85: (25, 32, -100, 0, 0, "%"), 0x86: (25, 32, -100, 0, 0, "%"),
                0x87: (5, 1, -640, 0, 1, "°"), 0x88: (5, 1, 0, 0, 1, "KW"),
                0x94: (2000, 51, 0, 0, 2, "%"), 0x95: (1, 1, 0, 0, 0, "step"),
                0x9b: (1, 1, -40, 0, 0, "℃"),
            }.items():
                check(shape[pid, 0, 7] == scale, f"unexpected scale for {pid:02X}")
            check(shape[0xa9, 0, 15] == (625, 2, 0, 0, 7, "ml"), "injection volume")
            for pid, size in ((0x89, 3), (0xa9, 2), (0xb1, 1), (0xb2, 6), (0xb3, 6),
                              (0xb7, 3), (0xb8, 3), (0xbc, 1), (0xbd, 1), (0xbe, 1)):
                check(max(b for q, a, b in shape if q == pid) == size * 8 - 1,
                      f"unexpected width for {pid:02X}")
            for pid in (0xb7, 0xb8):
                check(shape[pid, 0, 7] == (5, 1, 0, 0, 3, "V") and
                      shape[pid, 8, 15] == (781, 1000, -100, 0, 0, "%") and
                      shape[pid, 17, 23] == (14, 1, 0, 0, 2, "mA"), "lean sensor")
            for pid in (0xec, 0xf6):
                check(choices(db, message, pid, 7) == {0: "COMPL", 1: "INCMPL"}, "test flags")
        if key == 8:
            check((14, 0, 15, "Steering Angle Sensor", (9, 8, -36864, 0, 0, "deg"))
                  in fields[key], "steering scale")
            check(not any(f[0] == 0x30 for f in fields[key]), "new ABS text mapping")
            check(choices(db, message, 0x22, 40) ==
                  {0: "Normal", 1: "too High", 2: "too Low"}, "ABS supply")
        if key in (8, 12, 15):
            dtcs = {u16(r, 20): label(r[:10]) for r in db.rows(5)}
            expected = {8: {0x5223: "C1223", 0x5241: "C1241"},
                        12: {0x5735: "C1735"}, 15: {0x9153: "B1153"}}
            check(expected[key].items() <= dtcs.items(), "unrecognised code in " + name)
        if key == 12:
            check((7, 0, 7, "Engine Speed", (100, 1, 0, 0, 0, "rpm")) in fields[key], "TEMS RPM")
        if key == 21:
            check(any(f[:4] == (4, 0, 0, "Courtesy Switch") for f in fields[key]), "door switch")
        if key == 15:
            check(not fields[key], "unexpected SRS data list")
        if key == 47:
            check({(0xe2, 24, 24, "D Door Curtsey SW"), (0xe2, 31, 31, "D-Door Lock Pos SW")}
                  <= {f[:4] for f in fields[key]}, "driver door switches")
            for start, switch in ((8, "D"), (9, "P")):
                check(any(f[:4] == (0xE2, start, start, switch+" Seat Buckle SW")
                          for f in fields[key]), "body switch layout")
    # P4 is a different protocol profile. A matching local ID alone
    # does not justify decoding four P3 bytes using this five-byte layout.
    p4 = root / "A_B_P4.ddb"
    if p4.exists():
        seats = {(a, b): name for pid, a, b, name, _ in signals(Database(root, "A_B_P4"), message)
                 if pid == 4}
        check(seats == {(0, 7): "Driver Seat Position", (8, 15): "Passenger Classification",
                        (16, 23): "Passenger Detection", (24, 31): "Left side Buckle SW",
                        (32, 39): "Right side Buckle SW"}, "P4 seat data layout")
    if (root / "A_B_CAN_P4.ddb").exists():
        can = {(a, b): name for pid, a, b, name, _ in signals(Database(root, "A_B_CAN_P4"), message)
               if pid == 4}
        check(can[24, 31] == "Right side Buckle SW" and can[32, 39] == "Left side Buckle SW",
              "CAN P4 front buckle order")
    reference = set(signals(Database(root, REFERENCE), message))
    for pid, period in ((0xE1, "Present"), (0xE2, "Past")):
        check(any(f[:4] == (pid, 0, 7, "Number of "+period+" DTC") for f in reference),
              "reference counter layout")
    return requests, fields


def check_vvt(root):
    # Both EU catalogues label only individual DA/DB bytes. The Japanese
    # files explain the same six-byte shape. This is a cross-market hint,
    # not evidence that the JP vehicle profile applies to an Australian GRJ.
    db = Database(root, "Engine_P3")
    strings = Database(root, "M_Japanese").pool()
    fields = {(pid, a, b): (name, scale) for pid, a, b, name, scale in
              signals(db, lambda n: unicodedata.normalize("NFKC", label(strings(n))))}
    for pid, bank in ((0xda, 1), (0xdb, 2)):
        for start, name, multiplier in ((0, "目標変位角", (125, 128, "°")),
                                        (16, "変位角", (125, 128, "°")),
                                        (32, "OCV", (625, 1024, "%"))):
            label_text, scale = fields[pid, start, start + 15]
            num, den, unit = multiplier
            check(name in label_text and f"バンク{bank}" in label_text and
                  scale == (num, den, 0, 0, 2, unit), "unexpected JP VVT field")
    for row in db.rows(10):
        if row[-5] in (0xda, 0xdb) and not row[-2]:
            check(u32(row, len(row)-52) == (0x4000 if row[-1] == 4 else 0x1800),
                  "unexpected VVT raw bound")


def extract(src, dest):
    old = dest / "old.pkg"
    with old.open("wb") as package:
        subprocess.run(["bsdtar", "-xOf", src / "Techstream 9.10.037.rar",
                        "Techstream 9.10.037/Toyota Techstream V9.10.037.exe"],
                       stdout=package, check=True)
    new = src / "GTSplus-v2025.04.001/EU/Setup_DB.exe"
    jp_files = ["Engine_P3", "M_Japanese"]
    for package, group, names in ((old, "Techstream_DB_EU", FILES),
                                  (old, "Techstream_DB_JP", jp_files),
                                  (new, "GTSPlus", FILES + ["M_Japanese"])):
        subprocess.run(["unshield", "-g", group, "-d", dest, "x", package,
                        *(name + ".ddb" for name in names)], check=True,
                       stdout=subprocess.DEVNULL)
    return dest / "Techstream_DB_EU", dest / "GTSPlus/EU/DB/Gen"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--extracted", metavar=("OLD", "NEW"), type=Path, nargs=2)
    parser.add_argument("--japanese", metavar=("OLD_JP", "NEW_JP"), type=Path, nargs=2,
                        help="optional JP catalogues to accompany --extracted")
    parser.add_argument("--field", help="show a specific signal group, e.g. 40:21E2")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory() as tmp:
        roots = args.extracted or extract(Path(__file__).parent / "techstream", Path(tmp))
        old, new = [inspect(root, i == 1) for i, root in enumerate(roots)]
        have_p4 = all((root / "A_B_P4.ddb").exists() for root in roots)
        jp = args.japanese
        if not args.extracted:
            jp = Path(tmp) / "Techstream_DB_JP", Path(tmp) / "GTSPlus/JP/DB/Gen"
        for root in jp or ():
            check_vvt(root)
    check(old[0] == new[0], "read service templates differ")
    print("GRJ profile 43, route 0x11, 9600 baud. Both catalogues agree.")
    print("T15 timing fields · Body and door 250, engine 100, ABS, suspension and SRS 55.")
    if have_p4:
        print("58 P3 has no signal list. P4 seat group 04 spans five bytes, GRJ returned four.")
    print("40 / A1 startup templates · 81 and 2100. 40 21E2 D.7 courtesy, D.0 lock.")
    print("13 direct 81–89, 94, 95, 9B reviewed. A9 AB / 32000 mL. 38 2107 A × 100 rpm.")
    print("13 short A0 check · A9 B1 B2 B3 B7 B8 BC BD BE layouts verified.")
    print("13 0101 byte A contains MIL and emission count. 01D1 01 means no EGR.")
    print("13 01D8 has eight individual masks. Flag names remain unverified.")
    if jp:
        print("JP reference only · DA/DB banks 1/2 VVT. AB and CD × 125/12800°, EF × 625/102400%.")
    print("29 ABS 5223 → C1223, 5241 → C1241. 38 suspension 5735 → C1735.")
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
