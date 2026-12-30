#!/usr/bin/env python3
"""Check fitted manual-correction read support without copying vehicle payloads."""
import argparse,hashlib,json
from pathlib import Path
p=argparse.ArgumentParser(description=__doc__);p.add_argument('transactions',type=Path);p.add_argument('--output',type=Path,required=True);a=p.parse_args()
source=a.transactions.read_bytes()
expected={(84,row):(41,12)for row in range(13)}
expected.update({(149,row):(41,4)for row in range(4)})
expected.update({(3,-1):(40,4),(55,-1):(40,24),(61,-1):(40,24),(121,-1):(8,2)})
found={};clock=False
for line in source.splitlines():
 item=json.loads(line);request=bytes.fromhex(item.get('request_hex',''))
 if len(request)not in[3,4]:continue
 key=(request[1],request[2]if request[0]==41 else -1)
 if key not in expected or key in found:continue
 command,size=expected[key]
 if request[0]!=command:continue
 assert sum(request[:-1])&255==request[-1]
 payload=bytes.fromhex(item['payload_hex']);assert item['status']==83 and len(payload)==size
 if item.get('response_hex'):
  response=bytes.fromhex(item['response_hex']);assert response[:2]==bytes([83,size])and response[2:-1]==payload and sum(response[:-1])&255==response[-1]
 found[key]=dict(time=item.get('time',item.get('time_ns')),request_hex=request.hex(),status=83,payload_bytes=size,payload_sha256=hashlib.sha256(payload).hexdigest())
 if key[0]==121:clock=int.from_bytes(payload,'little')==2560
assert set(found)==set(expected) and clock
report=dict(source_sha256=hashlib.sha256(source).hexdigest(),timebase2560_supported=clock,
 scope='Positive fitted reads for all13 stored84 rows, all4 signed149 rows, axes55/61, flags3 and clock121. Framing/checksums/sizes verified. Payloads remain private. This proves read support, not write acceptance, product visibility or physical adjustment behaviour.',
 transactions=[dict(record=r,row=row,**found[r,row])for r,row in sorted(expected)])
a.output.write_text(json.dumps(report,indent=2)+'\n');print('Verified21 positive manual-correction/profile reads, including stored K row13; private payloads excluded')
