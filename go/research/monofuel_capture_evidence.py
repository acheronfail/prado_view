#!/usr/bin/env python3
"""Retain minimal monofuel read evidence; never copy private payloads."""
import argparse
import hashlib
import json
from pathlib import Path

p = argparse.ArgumentParser(description=__doc__)
p.add_argument('transactions', type=Path)
p.add_argument('--output', type=Path, required=True)
a = p.parse_args()
source = a.transactions.read_bytes()
expected = {121:(0x08,2),48:(0x08,2),98:(0x08,2),108:(0x08,1),3: (0x28, 4), 104: (0x28, 2), 105: (0x28, 8), 110: (0x08, 1)}
found = {}
monofuel = None
timer_supported = None
for line in source.splitlines():
    item = json.loads(line)
    request = bytes.fromhex(item.get('request_hex', ''))
    if len(request) != 3 or request[1] not in expected or request[1] in found:
        continue
    record = request[1]
    command, size = expected[record]
    if request[0] != command:
        continue
    assert sum(request[:-1]) & 255 == request[-1]
    payload = bytes.fromhex(item['payload_hex'])
    assert item['status'] == 83 and len(payload) == size
    if item.get('response_hex'):
        response = bytes.fromhex(item['response_hex'])
        assert response[:2] == bytes([83, size]) and response[2:-1] == payload
        assert sum(response[:-1]) & 255 == response[-1]
    found[record] = dict(time=item.get('time', item.get('time_ns')),
                         request_hex=request.hex(), status=83, payload_bytes=size,
                         payload_sha256=hashlib.sha256(payload).hexdigest())
    if record == 121:
        timer_supported = int.from_bytes(payload, 'little') == 2560
    if record == 3:
        monofuel = bool(int.from_bytes(payload[:2], 'little') & 256)
assert set(found) == set(expected)
report = dict(scope='Positive official legacy reads of flag vector3, monofuel '
              'temperature vector104, limit vector105, priming110, filter48/98/108 and clock121. Shapes, '
              'requests and checksums checked; response framing checked when '
              'retained by the source. Payloads stay private. Read support and '
              'the saved mode do not prove write acceptance or physical behaviour.',
              source_sha256=hashlib.sha256(source).hexdigest(),
              observed_monofuel_enabled=monofuel, timebase2560_supported=timer_supported,
              transactions=[dict(record=record, **found[record]) for record in expected])
a.output.write_text(json.dumps(report, indent=2) + '\n')
print('Verified positive3/48/98/104/105/108/110/121 reads; private payloads omitted')
