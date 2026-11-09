#!/usr/bin/env python3
"""Retain minimal minimum-gas fallback read evidence; never copy private payloads."""
import argparse
import hashlib
import json
from pathlib import Path

p = argparse.ArgumentParser(description=__doc__)
p.add_argument('transactions', type=Path)
p.add_argument('--output', type=Path, required=True)
a = p.parse_args()
source = a.transactions.read_bytes()
expected = {3:(0x28,4),192:(0x28,4),194:(0x28,30)}
found = {}
states = {}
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
    if record == 3:
        states['advance_sequence_enabled'] = bool(int.from_bytes(payload[:2],'little') & 32)
    if record == 192:
        states['minimum_gas_fallback_enabled'] = bool(int.from_bytes(payload[:2],'little') & 32768)
    if record == 194:
        states['minimum_gas_fallback_advertised'] = bool(payload[8] & 2)
assert set(found) == set(expected)
report = dict(scope='Positive official3/192/194 reads with request/reply framing and '
    'checksums verified. Only relevant capability/saved Boolean state is projected; '
    'payloads stay private. Availability does not prove writes or physical behaviour.',
    source_sha256=hashlib.sha256(source).hexdigest(),states=states,
    transactions=[dict(record=record,**found[record])for record in expected])
a.output.write_text(json.dumps(report,indent=2)+'\n')
print('Verified minimum-gas fallback read capability and sequence guard; private payloads excluded')
