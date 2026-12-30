#!/usr/bin/env python3
"""Compare six synthetic native MAP/diagnosis profile traces.
Inputs come from trace_native_restore.py --map-profile-audit with the same
synthetic fixture, varying Flag1 over9344/1152/1168 and Flag2 over137/129.
No native code executes here and no ECU or serial adapter is accessed.
"""
import argparse,hashlib,json
from pathlib import Path
p=argparse.ArgumentParser(description=__doc__);p.add_argument('traces',type=Path,nargs=6);p.add_argument('--output',type=Path,required=True);a=p.parse_args()
fingerprint=lambda value:hashlib.sha256(json.dumps(value,sort_keys=True,separators=(',',':')).encode()).hexdigest()
inputs=[(path,json.loads(path.read_bytes()))for path in a.traces];baseline=inputs[0][1]
assert len(baseline['reads'])==395 and len(baseline['bindings'])==1784 and len(baseline['writes'])==774
seen=set();profiles=[]
for path,trace in inputs:
 phases=trace['phases'];assert len(phases)==3
 flags=(phases[0]['flag1'],phases[0]['flag2']);assert flags[0]in [9344,1152,1168]and flags[1]in [137,129]and flags not in seen;seen.add(flags)
 assert phases==[dict(mode=mode,reached_boundary=True,flag1=flags[0],flag2=flags[1])for mode in [1,2,8]]
 assert trace['reads']==baseline['reads'] and trace['bindings']==baseline['bindings']
 assert len(trace['writes'])==774
 changed=[]
 for i,(left,right)in enumerate(zip(baseline['writes'],trace['writes'])):
  x={k:v for k,v in left.items()if k!='last_reads'};y={k:v for k,v in right.items()if k!='last_reads'}
  if x==y:continue
  assert i==0 and x['record']==y['record']==3
  assert {k:v for k,v in x.items()if k!='values'}=={k:v for k,v in y.items()if k!='values'}
  assert x['values']==[baseline['phases'][0]['flag1'],baseline['phases'][0]['flag2']]and y['values']==list(flags)
  changed.append(dict(record=3,values=list(flags)))
 profiles.append(dict(flag1=flags[0],flag2=flags[1],trace_sha256=hashlib.sha256(path.read_bytes()).hexdigest(),changed_writes=changed))
assert seen=={(f1,f2)for f1 in [9344,1152,1168]for f2 in [137,129]}
report=dict(exe_sha256='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433',scope='Synthetic native core modes1(file load),2(read),8(write). Read transports model success while preserving seeded values; metadata width probe unresolved. This proves core descriptors/layouts for these flags only, not component callbacks, GUI workflow, firmware support or vehicle behaviour.',trace_tool_sha256=hashlib.sha256((Path(__file__).parent/'trace_native_restore.py').read_bytes()).hexdigest(),profiles=profiles,read_descriptors=395,read_descriptors_sha256=fingerprint(baseline['reads']),file_bindings=1784,file_bindings_sha256=fingerprint(baseline['bindings']),write_calls=774,write_layouts_sha256=fingerprint([{k:v for k,v in w.items()if k not in ['last_reads','values']}for w in baseline['writes']]))
a.output.write_text(json.dumps(report,indent=2)+'\n');print('Verified six MAP/diagnosis profiles:395 read descriptors,1784 file bindings and774 write layouts; only record3 flag values differ')
