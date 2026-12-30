#!/usr/bin/env python3
"""Verify calibration-setting read shapes without publishing vehicle payloads."""
import argparse,hashlib,json
from pathlib import Path
p=argparse.ArgumentParser(description=__doc__);p.add_argument('transactions',type=Path);p.add_argument('--output',type=Path,required=True);a=p.parse_args()
source=a.transactions.read_bytes()
expected={(record,-1):(command,size)for record,command,size in [(3,40,4),(121,8,2),(134,8,1),(144,8,1),(145,40,4),(147,8,2),(150,8,2),(151,40,3),(219,40,12),(122,8,1)]}
expected.update({(143,row):(41,4)for row in range(8)})
found={}
for line in source.splitlines():
 item=json.loads(line);request=bytes.fromhex(item.get('request_hex',''))
 if len(request)not in[3,4]:continue
 key=(request[1],request[2]if request[0]==41 else -1)
 if key not in expected or key in found:continue
 command,size=expected[key]
 if request[0]!=command:continue
 assert sum(request[:-1])&255==request[-1]
 payload=bytes.fromhex(item['payload_hex']);status=item['status']
 if key[0]==122:assert status==202 and payload==b'\x10'
 else:assert status==83 and len(payload)==size
 if item.get('response_hex'):
  response=bytes.fromhex(item['response_hex']);assert response[:2]==bytes([status,len(payload)])and response[2:-1]==payload and sum(response[:-1])&255==response[-1]
 found[key]=dict(time=item.get('time',item.get('time_ns')),request_hex=request.hex(),status=status,payload_bytes=len(payload),payload_sha256=hashlib.sha256(payload).hexdigest())
assert set(found)==set(expected)
report=dict(source_sha256=hashlib.sha256(source).hexdigest(),scope='Positive calibration-setting and profile reads, plus canonical unavailable122. Request/reply framing, checksums and sizes checked. Payloads remain private; read support is not write or calibration validation.',transactions=[dict(record=r,row=row,**found[r,row])for r,row in sorted(expected)])
a.output.write_text(json.dumps(report,indent=2)+'\n');print('Verified17 positive calibration/profile reads and unavailable122; private payloads excluded')
