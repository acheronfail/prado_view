#!/usr/bin/env python3
"""Extract derived ADC calibration tables, not executable code, from known EXE."""
import argparse
import hashlib
import json
import pathlib
import struct
from fractions import Fraction

parser = argparse.ArgumentParser()
parser.add_argument('exe', type=pathlib.Path)
parser.add_argument('--output', required=True, type=pathlib.Path)
args = parser.parse_args()
b = args.exe.read_bytes()
digest = hashlib.sha256(b).hexdigest()
if digest != '714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433':
    parser.error('unsupported EXE build')
pe = struct.unpack_from('<I', b, 60)[0]
n = struct.unpack_from('<H', b, pe + 6)[0]
opt = struct.unpack_from('<H', b, pe + 20)[0]

def offset(addr):
    for i in range(n):
        _, va, size, raw = struct.unpack_from('<4I', b, pe + 24 + opt + i * 40 + 8)
        if va <= addr - 0x400000 < va + size:
            return raw + addr - 0x400000 - va
    raise ValueError(hex(addr))

# count, base Celsius, resistor value, pullup, source VA from 504030/504740.
specs = {
    'default': (48, -55, 4700, 4700, 0xb8ec0c),
    'reducer1': (27, -10, 1000, 1000, 0xb8ed8c),
    'reducer2_38': (35, -40, 1, 4700, 0xb8edf8),
    'reducer2_other': (35, -40, 1, 2200, 0xb8edf8),
    'reducer3': (29, -20, 1, 4700, 0xb8ef0c),
    'reducer4': (35, -40, 10000, 4700, 0xb8ef80),
    'reducer5': (35, -40, 10000, 4700, 0xb8f00c),
    'reducer6': (34, -40, 2000, 4700, 0xb8f098),
    'gas1': (37, -40, 2200, 4700, 0xb8f120),
    'gas2': (35, -40, 10000, 4700, 0xb8f00c),
}
curves = {}
for name, (count, base, resistor, pullup, address) in specs.items():
    values = struct.unpack_from('<%df' % count, b, offset(address))
    # Native ad711c sets x87 RC=11: truncate toward zero, not round nearest.
    adc = [int(255 * resistor * Fraction(v) / (pullup + resistor * Fraction(v))) for v in values]
    curves[name] = dict(base_c=base, step_c=5, adc=adc, source_va=hex(address))
args.output.write_text(json.dumps(dict(exe_sha256=digest, curves=curves), indent=2) + '\n')
