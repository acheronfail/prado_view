#!/usr/bin/env python3
"""Compare three synthetic native core traces plus starting-mode components.
No native code or device I/O executes here. Generate the traces with
trace_native_restore.py --map-profile-audit from identical synthetic INIs,
changing only Accensione-Cambio.GiriPerCambio to0,1500,1501.
"""
import argparse,hashlib,json
from pathlib import Path

p=argparse.ArgumentParser(description=__doc__);p.add_argument('traces',type=Path,nargs=3);p.add_argument('--output',type=Path,required=True);a=p.parse_args()
root=Path(__file__).resolve().parent
fingerprint=lambda v:hashlib.sha256(json.dumps(v,sort_keys=True,separators=(',',':')).encode()).hexdigest()
inputs=[(path,json.loads(path.read_bytes()))for path in a.traces];baseline=inputs[0][1]
assert len(baseline['reads'])==395 and len(baseline['bindings'])==1784 and len(baseline['writes'])==774
seen=set();profiles=[]
for path,trace in inputs:
 assert trace['phases']==[dict(mode=mode,reached_boundary=True,flag1=9344,flag2=137)for mode in [1,2,8]]
 assert trace['reads']==baseline['reads']and trace['bindings']==baseline['bindings']and len(trace['writes'])==774
 speed_writes=[w for w in trace['writes']if w['record']==16];assert len(speed_writes)==1 and len(speed_writes[0]['values'])==1
 speed=speed_writes[0]['values'][0];assert speed in [0,1500,1501]and speed not in seen;seen.add(speed)
 for left,right in zip(baseline['writes'],trace['writes']):
  x={k:v for k,v in left.items()if k!='last_reads'};y={k:v for k,v in right.items()if k!='last_reads'}
  if x!=y:
   assert x['record']==y['record']==16
   assert {k:v for k,v in x.items()if k!='values'}=={k:v for k,v in y.items()if k!='values'}
 profiles.append(dict(speed=speed,trace_sha256=hashlib.sha256(path.read_bytes()).hexdigest()))
assert seen=={0,1500,1501}
components=json.loads((root/'starting_component_evidence.json').read_bytes());previous=json.loads((root/'map_component_evidence.json').read_bytes())
assert components['binary_sha256']==previous['binary_sha256']and components['component_entries']==previous['component_entries']==553
assert not components['observed_flag_word_reads']and components['entries_sha256']==previous['entries_sha256']
assert {p['speed']for p in components['profiles']}==seen and all(p['entries_sha256']==previous['entries_sha256']for p in components['profiles'])
report=dict(exe_sha256=components['binary_sha256'],scope='Complete isolated native core file load/read/write in three ordinary starting modes. Read transports preserve synthetic seeds. Descriptors/bindings/layouts agree; only record16 values differ. Component defaults agree and do not read the mode or flag words. No GUI/OS/ECU executes; firmware and arbitrary product metadata remain unvalidated.',profiles=profiles,read_descriptors=395,file_bindings=1784,write_calls=774,component_entries=553,read_descriptors_sha256=fingerprint(baseline['reads']),file_bindings_sha256=fingerprint(baseline['bindings']),component_entries_sha256=components['entries_sha256'],trace_tool_sha256=hashlib.sha256((root/'trace_native_restore.py').read_bytes()).hexdigest(),component_tool_sha256=hashlib.sha256((root/'component_defaults.py').read_bytes()).hexdigest())
a.output.write_text(json.dumps(report,indent=2)+'\n');print('Verified three starting modes:395 reads,1784 bindings,774 writes and553 component conversions')
