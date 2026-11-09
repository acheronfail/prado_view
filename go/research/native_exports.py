#!/usr/bin/env python3
"""Find exported native function addresses without executing the AEB binary."""
import argparse
import hashlib
from pathlib import Path
import struct

SHA = '714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
p = argparse.ArgumentParser(description=__doc__)
p.add_argument('exe', type=Path)
p.add_argument('--match', required=True, help='literal substring of the exported name')
a = p.parse_args()
b = a.exe.read_bytes()
if hashlib.sha256(b).hexdigest() != SHA:
    p.error('unsupported executable')
pe = struct.unpack_from('<I', b, 60)[0]
optional = pe + 24
assert struct.unpack_from('<H', b, optional)[0] == 0x10b
image_base = struct.unpack_from('<I', b, optional + 28)[0]
size = struct.unpack_from('<H', b, pe + 20)[0]
sections = [struct.unpack_from('<4I', b, optional + size + i * 40 + 8)
            for i in range(struct.unpack_from('<H', b, pe + 6)[0])]


def offset(rva):
    for _, address, count, start in sections:
        if address <= rva < address + count:
            return start + rva - address
    raise ValueError(f'RVA outside file-backed sections: {rva:x}')


export_rva, _ = struct.unpack_from('<II', b, optional + 96)
header = struct.unpack_from('<IIHHIIIIIII', b, offset(export_rva))
_, _, _, _, _, _, count, names_count, functions, names, ordinals = header
for i in range(names_count):
    name_offset = offset(struct.unpack_from('<I', b, offset(names) + i * 4)[0])
    name = b[name_offset:b.index(b'\0', name_offset)].decode('ascii')
    if a.match not in name:
        continue
    ordinal = struct.unpack_from('<H', b, offset(ordinals) + i * 2)[0]
    assert ordinal < count
    rva = struct.unpack_from('<I', b, offset(functions) + ordinal * 4)[0]
    print(f'{image_base + rva:08x} {name}')
