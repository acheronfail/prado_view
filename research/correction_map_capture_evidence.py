#!/usr/bin/env python3
"""Check fitted correction-map reads; retain hashes and framing, no payloads."""
import argparse,hashlib,json
from pathlib import Path
p=argparse.ArgumentParser(description=__doc__);p.add_argument('transactions',type=Path);p.add_argument('--output',type=Path,required=True);a=p.parse_args();source=a.transactions.read_bytes();found={}
expected={bytes([0x29,235,row]):6 for row in range(12)}
expected.update({bytes([0x28,code]):size for code,size in [(3,4),(55,24),(61,24)]})
expected[bytes([8,121])]=2
for line in source.splitlines():
 item=json.loads(line);q=bytes.fromhex(item.get('request_hex',''));prefix=q[:-1]
 if prefix not in expected or prefix in found:continue
 assert sum(q[:-1])&255==q[-1]
 payload=bytes.fromhex(item['payload_hex']);size=expected[prefix]
 assert item['status']==83 and len(payload)==size
 response=bytes.fromhex(item['response_hex']);assert response[:2]==bytes([83,size])and response[2:-1]==payload and sum(response[:-1])&255==response[-1]
 found[prefix]=dict(record=q[1],row=q[2]if q[0]==0x29 else -1,request_hex=q.hex(),status=83,payload_bytes=size,payload_sha256=hashlib.sha256(payload).hexdigest())
assert set(found)==set(expected)
a.output.write_text(json.dumps(dict(source_sha256=hashlib.sha256(source).hexdigest(),scope='Positive fitted235 rows0..11 and matching axes/clock/flag read framing. Private payloads excluded. Read support only; no write acceptance or fuelling inference.',transactions=[found[k]for k in sorted(found)]),indent=2)+'\n');print('Verified all12 correction rows and four shared profile/axis reads; payloads excluded')
