#!/usr/bin/env python3
"""Verify narrowly recovered changeover handlers in the known AEB executable.

Reads PE sections directly; never executes the vendor binary or opens a port.
Prints derived addresses and relevant constants, not proprietary executable code.
"""
import argparse
import hashlib
import json
import struct
from pathlib import Path

parser = argparse.ArgumentParser()
parser.add_argument('exe', type=Path)
args = parser.parse_args()
data = args.exe.read_bytes()
digest = hashlib.sha256(data).hexdigest()
if digest != '714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433':
    parser.error('unsupported executable build')
pe = struct.unpack_from('<I', data, 60)[0]
count = struct.unpack_from('<H', data, pe+6)[0]
optional = struct.unpack_from('<H', data, pe+20)[0]
base = struct.unpack_from('<I', data, pe+24+28)[0]
sections = [struct.unpack_from('<4I', data, pe+24+optional+i*40+8) for i in range(count)]


def offset(address):
    for _, rva, size, raw in sections:
        if base+rva <= address < base+rva+size:
            return raw+address-base-rva
    raise ValueError(hex(address))


def expect(address, hex_bytes):
    expected = bytes.fromhex(hex_bytes)
    assert data[offset(address):offset(address)+len(expected)] == expected, hex(address)


def case(enum):
    index = data[offset(0x509792+enum)]
    return struct.unpack_from('<I', data, offset(0x50988a+4*index))[0]


assert case(15) == 0x509b45
# Normal profile calls the inverse gas/default curve, then writes scalar15
# without the word-width flag. Alternate profile uses a different inverse.
expect(0x509b83, 'a108fdc200')
assert 0x509b80 + struct.unpack_from('<i', data, offset(0x509b7c))[0] == 0x4f65c0
assert case(16) == 0x509d64
assert case(17) == 0x509de3
# Speed preserves mode bit, uses record-table entry 16 and word flag 0x200.
expect(0x509d6e, '8b8324250000')
expect(0x509d74, '83e00181e6feff00000bf0')
expect(0x509d7f, 'a10cfdc200')
expect(0x509d8a, '0d00020000')
# Delay uses record-table entry 17, without the word flag; divisor = 1.0.
expect(0x509de6, 'd83568a95000')
expect(0x509df3, 'a110fdc200')
assert struct.unpack_from('<f', data, offset(0x50a968))[0] == 1.0
# Common write path uses helper550a1c, then checks the dependent flag.
expect(0x50a919, 'e8fe600400')
expect(0x5052f6, 'f6801814000080')
# Dependent operation clears bit7 in vector53[0]. The Go editor refuses this
# baseline instead of changing the additional setting.
expect(0x5052c0, '81e67fffffff')
expect(0x5052d2, '8b15a0fdc200')
print(json.dumps(dict(exe_sha256=digest, speed_handler=hex(case(16)),
                      delay_handler=hex(case(17)), speed_record=16,
                      reducer_threshold_record=15, reducer_threshold_width=1,
                      reducer_threshold_inverse="0x4f65c0",
                      speed_width=2, delay_record=17, delay_width=1,
                      delay_seconds_multiplier=1,
                      mode_encoding={'acceleration': 0, 'deceleration': 1, 'start_on_gas': 'zero word (not writable in this increment)'},
                      dependent_gate={'record': 53, 'index': 0, 'must_be_clear': 128},
                      transport={'helper': '0x550a1c', 'legacy_dll_slot': '0xb8',
                                 'legacy_dll_handler': '0x419848', 'byte_command': 17,
                                 'word_command': 18}), indent=2))
