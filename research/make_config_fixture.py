#!/usr/bin/env python3
"""Make an offline synthetic read corpus with captured request/reply shapes only.

No car values, serial numbers, timestamps or configuration text are retained.
Use the output with trace_config_schema.py to obtain independent native expected
values; then compare the Go assembler. This tool never contacts an ECU.
"""
import argparse,json
from pathlib import Path
p=argparse.ArgumentParser(description=__doc__)
p.add_argument('transactions',type=Path)
p.add_argument('--output',type=Path,required=True)
a=p.parse_args();out=[];seen=set()
for line in a.transactions.read_text().splitlines():
 t=json.loads(line);q=bytes.fromhex(t['request_hex'])
 if not q or q[0] not in [8,9,10,40,41] or q in seen:continue
 seen.add(q);response=bytes.fromhex(t['response_hex'])
 if len(response)<3 or sum(response[:-1])&255!=response[-1] or len(response)!=response[1]+3:raise ValueError('invalid input response')
 record=q[1];data=bytes(response[1])
 if response[0]==83:
  # Preserve shapes, not the original values. Vary ordinary numeric records
  # so wrong coordinates/element bindings are observable in the native fixture.
  if record==3 and q[0]==40:data=bytes.fromhex('80248900')
  elif record==121 and q[0]==8:data=bytes.fromhex('000a')
  elif record==134:data=bytes(len(data))
  elif record==53 and q[0]==40:data=b'\x80\0CONFIG TEST\0'.ljust(30,b'\0')
  elif record==27:data=bytes([((q[2]+1)*11)&255])
  elif record==84 and q[0]==41:data=bytes(((q[2]+1)*11+i)%200 for i in range(len(data)))
  elif record==120 and q[0]==40:data=bytes.fromhex('6400f401c80058022c01bc02')
  else:data=bytes(len(data))
 else:data=bytes.fromhex('10')
 frame=bytes([response[0],len(data)])+data
 frame+=bytes([sum(frame)&255])
 out.append(dict(request_hex=q.hex(),response_hex=frame.hex(),status=response[0],payload_hex=data.hex()))
with a.output.open('x') as f:
 for row in out:f.write(json.dumps(row,separators=(',',':'))+'\n')
print(f'{len(out)} synthetic transactions; no original payloads retained')
