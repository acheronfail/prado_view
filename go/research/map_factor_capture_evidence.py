#!/usr/bin/env python3
"""Verify fitted record188/flag read support without retaining vehicle payloads."""
import argparse,hashlib,json
from pathlib import Path
p=argparse.ArgumentParser(description=__doc__);p.add_argument('transactions',type=Path);p.add_argument('--output',type=Path,required=True);a=p.parse_args();source=a.transactions.read_bytes();found={}
for line in source.splitlines():
 item=json.loads(line);request=bytes.fromhex(item.get('request_hex',''))
 if request not in [bytes.fromhex('08bcc4'),bytes.fromhex('28032b')]or request[1]in found:continue
 assert sum(request[:-1])&255==request[-1]
 payload=bytes.fromhex(item['payload_hex']);size=1 if request[1]==188 else 4
 assert item['status']==83 and len(payload)==size
 response=bytes.fromhex(item['response_hex']);assert response[:2]==bytes([83,size])and response[2:-1]==payload and sum(response[:-1])&255==response[-1]
 found[request[1]]=dict(time=item.get('time'),request_hex=request.hex(),status=83,payload_bytes=size,payload_sha256=hashlib.sha256(payload).hexdigest())
assert set(found)=={3,188}
a.output.write_text(json.dumps(dict(source_sha256=hashlib.sha256(source).hexdigest(),scope='Positive fitted188 scalar and3 flag reads with verified framing, status, size and checksums. Private payloads excluded. This establishes read support only; write acceptance and physical fuelling behaviour remain unvalidated.',transactions=[dict(record=r,**found[r])for r in sorted(found)]),indent=2)+'\n');print('Verified fitted map-K and flag reads; private payloads excluded')
