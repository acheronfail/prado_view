#!/usr/bin/env python3
"""Retain minimal injection-filter read evidence; never copy private payloads."""
import argparse
import hashlib
import json
from pathlib import Path

p = argparse.ArgumentParser(description=__doc__)
p.add_argument('transactions', type=Path)
p.add_argument('--output', type=Path, required=True)
a = p.parse_args()
source = a.transactions.read_bytes()
expected = {121:(0x08,2),3:(0x28,4),61:(0x28,24),114:(0x28,24),115:(0x28,12),152:(0x28,16)}
found = {}
rows = {}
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
for line in source.splitlines():
    item = json.loads(line)
    request = bytes.fromhex(item.get('request_hex', ''))
    if len(request) != 4 or request[:2] != bytes([0x29,113]):
        continue
    row = request[2]
    assert row < 12 and sum(request[:-1]) & 255 == request[-1]
    payload = bytes.fromhex(item['payload_hex'])
    assert item['status'] == 83 and len(payload) == 12
    if item.get('response_hex'):
        response = bytes.fromhex(item['response_hex'])
        assert response[:2] == bytes([83,12]) and response[2:-1] == payload
        assert sum(response[:-1]) & 255 == response[-1]
    rows.setdefault(row, dict(time=item.get('time',item.get('time_ns')),
        request_hex=request.hex(),status=83,payload_bytes=12,
        payload_sha256=hashlib.sha256(payload).hexdigest()))
assert set(found) == set(expected) and set(rows) == set(range(12))
report = dict(scope='Positive official reads of filter matrix113 (all12 rows), '
    'time axis114, release115, timer vector152, shared RPM61, flags3 and clock121. '
    'Shapes and request/reply checksums verified. Private payloads excluded. '
    'This proves read availability, not write acceptance or physical behaviour.',
    source_sha256=hashlib.sha256(source).hexdigest(),
    timebase2560_supported=timer_supported,
    transactions=[dict(record=record, **found[record]) for record in expected],
    matrix_rows=[dict(record=113,row=row,**rows[row]) for row in range(12)])
a.output.write_text(json.dumps(report,indent=2)+'\n')
print('Verified18 positive injection-filter/profile reads; private payloads omitted')
