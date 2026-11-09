#!/usr/bin/env python3
"""Compare five synthetic native core traces for level-sensor selectors.
Generate each trace using trace_native_restore.py --map-profile-audit from
identical synthetic INIs, varying only SensoreDiLivello.TipoSensore over129/7/2/4/131. This audit
executes no native code and performs no device I/O. Component conversions,
arbitrary firmware and product metadata are outside this core comparison.
"""
import argparse, hashlib, json
from pathlib import Path
p=argparse.ArgumentParser(description=__doc__)
p.add_argument('traces',type=Path,nargs=5);p.add_argument('--output',type=Path,required=True);a=p.parse_args()
inputs=[(path,json.loads(path.read_bytes()))for path in a.traces];baseline=inputs[0][1]
assert len(baseline['reads'])==395 and len(baseline['bindings'])==1784 and len(baseline['writes'])==774
profiles=[];seen=set()
for path,trace in inputs:
 assert trace['phases']==[dict(mode=mode,reached_boundary=True,flag1=9344,flag2=137)for mode in [1,2,8]]
 assert trace['reads']==baseline['reads']and trace['bindings']==baseline['bindings']and len(trace['writes'])==774
 flags=[w for w in trace['writes']if w['record']==36];assert len(flags)==1 and len(flags[0]['values'])==1
 selector=flags[0]['values'][0];assert selector in [129,7,2,4,131]and selector not in seen;seen.add(selector)
 for left,right in zip(baseline['writes'],trace['writes']):
  x={k:v for k,v in left.items()if k!='last_reads'};y={k:v for k,v in right.items()if k!='last_reads'}
  if x!=y:
   assert x['record']==y['record']==36
   assert {k:v for k,v in x.items()if k!='values'}=={k:v for k,v in y.items()if k!='values'}
 profiles.append(dict(selector=selector,trace_sha256=hashlib.sha256(path.read_bytes()).hexdigest()))
assert seen=={129,7,2,4,131}
fingerprint=lambda value:hashlib.sha256(json.dumps(value,sort_keys=True,separators=(',',':')).encode()).hexdigest()
report=dict(exe_sha256='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433',scope='Complete isolated native core file load/read/write across five installed ordinary level-sensor states. Read descriptors and bindings agree; only36 values differ. Synthetic seeds and intercepted transport. Component metadata, other profiles, firmware and physical behaviour remain outside this core audit.',profiles=profiles,read_descriptors=395,file_bindings=1784,write_calls=774,read_descriptors_sha256=fingerprint(baseline['reads']),file_bindings_sha256=fingerprint(baseline['bindings']),trace_tool_sha256=hashlib.sha256(Path(__file__).with_name('trace_native_restore.py').read_bytes()).hexdigest())
a.output.write_text(json.dumps(report,indent=2)+'\n');print('Verified five level-sensor profiles:395 reads,1784 bindings,774 writes; only36 changes')
