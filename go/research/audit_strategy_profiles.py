#!/usr/bin/env python3
"""Generate and compare complete native core traces for strategy/turbo profiles.
Synthetic inputs only. Native trace helper intercepts every external/transport
call. This audit does not establish component conversion or write permission.
"""
import argparse,configparser,hashlib,json,subprocess,sys
from pathlib import Path
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--baseline',type=Path,required=True);p.add_argument('--output-dir',type=Path,required=True);a=p.parse_args()
assert not a.output_dir.exists();a.output_dir.mkdir();root=Path(__file__).resolve().parent
base=configparser.ConfigParser(interpolation=None);base.optionxform=str;base.read(a.baseline)
assert base['Generale']['Centralina']=='MODELLO_2568D'
fingerprint=lambda v:hashlib.sha256(json.dumps(v,sort_keys=True,separators=(',',':')).encode()).hexdigest()
traces=[];profiles=[]
for strategy in range(5):
 for turbo in [False,True]:
  c=configparser.ConfigParser(interpolation=None);c.optionxform=str;c.read_dict(base)
  f1=9344|(64 if strategy in [2,4]else 0);f2=137|(16384 if strategy==1 else 0)|(32 if turbo else 0);f4=64 if strategy in [3,4]else 0
  for key,value in [('Flag1',f1),('Flag2',f2),('Flag3',0),('Flag4',f4)]:c['Generale'][key]=str(value)
  stem=f'strategy-{strategy}-turbo-{int(turbo)}';ini=a.output_dir/(stem+'.ini');dest=a.output_dir/(stem+'.json')
  with ini.open('w')as f:c.write(f)
  run=subprocess.run([sys.executable,str(root/'trace_native_restore.py'),str(a.exe),str(ini),'--map-profile-audit','--output',str(dest)],capture_output=True,text=True)
  assert run.returncode==0,(stem,run.stderr[-5000:])
  trace=json.loads(dest.read_bytes());expected=[dict(mode=mode,reached_boundary=True,flag1=f1,flag2=f2)for mode in [1,2,8]];assert trace['phases']==expected,(stem,trace['phases'])
  flags={w['record']:w['values']for w in trace['writes']if w['record']in[3,192]};assert flags=={3:[f1,f2],192:[0,f4]},(stem,flags)
  traces.append(trace);profiles.append(dict(strategy=strategy,turbo=turbo,flags=[f1,f2,0,f4],input_sha256=hashlib.sha256(ini.read_bytes()).hexdigest(),trace_sha256=hashlib.sha256(dest.read_bytes()).hexdigest()))
  print('Traced',stem,flush=True)
first=traces[0]
layout=lambda writes:[{k:v for k,v in w.items()if k not in ['values','last_reads']}for w in writes]
for profile,trace in zip(profiles,traces):
 profile.update(read_descriptors=len(trace['reads']),file_bindings=len(trace['bindings']),write_calls=len(trace['writes']),same_reads=trace['reads']==first['reads'],same_bindings=trace['bindings']==first['bindings'],same_write_layout=layout(trace['writes'])==layout(first['writes']))
 differences=[]
 if profile['same_write_layout']:
  for i,(before,after)in enumerate(zip(first['writes'],trace['writes'])):
   if before['values']!=after['values']and before['record']not in[3,192]:differences.append(dict(index=i,record=before['record'],before=before['values'],after=after['values']))
 profile['other_value_differences']=differences
report=dict(exe_sha256=hashlib.sha256(a.exe.read_bytes()).hexdigest(),scope=__doc__,profiles=profiles,baseline=dict(read_descriptors=len(first['reads']),file_bindings=len(first['bindings']),write_calls=len(first['writes']),reads_sha256=fingerprint(first['reads']),bindings_sha256=fingerprint(first['bindings']),write_layout_sha256=fingerprint(layout(first['writes']))),harness_sha256=hashlib.sha256((root/'trace_native_restore.py').read_bytes()).hexdigest())
(a.output_dir/'evidence.json').write_text(json.dumps(report,indent=2)+'\n')
print('Core comparison',[(x['strategy'],x['turbo'],x['same_reads'],x['same_bindings'],x['same_write_layout'],len(x['other_value_differences']))for x in profiles])
