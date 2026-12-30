#!/usr/bin/env python3
"""Verify retained fitted sensor/source dependency reads; no payloads retained."""
import argparse,hashlib,json
from pathlib import Path
p=argparse.ArgumentParser(description=__doc__);p.add_argument('transactions',type=Path);p.add_argument('--output',type=Path,required=True);a=p.parse_args();source=a.transactions.read_bytes()
expected={3:(83,4),117:(83,1),81:(83,4),92:(83,10),47:(83,9),138:(83,5),139:(83,30),15:(83,1),195:(83,1),144:(83,1),102:(202,1),42:(83,10),158:(83,12),231:(83,4),104:(83,2)};found={}
for line in source.splitlines():
 t=json.loads(line);q=bytes.fromhex(t.get('request_hex',''))
 if len(q)!=3 or q[0]not in [8,40]or q[1]not in expected or q[1]in found:continue
 code=q[1];status,size=expected[code];payload=bytes.fromhex(t['payload_hex']);response=bytes.fromhex(t['response_hex'])
 assert sum(q[:-1])&255==q[-1]and t['status']==status and len(payload)==size
 assert response[:2]==bytes([status,size])and response[2:-1]==payload and sum(response[:-1])&255==response[-1]
 if status==202:assert payload==b'\x10'
 found[code]=dict(record=code,request_hex=q.hex(),status=status,payload_bytes=size,payload_sha256=hashlib.sha256(payload).hexdigest())
assert set(found)==set(expected)
a.output.write_text(json.dumps(dict(source_sha256=hashlib.sha256(source).hexdigest(),scope='Fitted read framing/availability only, not firmware write acceptance or sensor wiring. Private payloads excluded. All basic gas-changeover dependencies are positive. Engine-source dependency102 is canonically unavailable; available138/139 alone does not establish engine-source support.',transactions=[found[k]for k in sorted(found)]),indent=2)+'\n');print('Verified15 fitted dependency reads;102 is unavailable and private payloads are excluded')
