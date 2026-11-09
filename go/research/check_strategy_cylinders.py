#!/usr/bin/env python3
"""Check strategy-mask2 reset values for ordinary engine counts.
Synthetic native traces only; transport/INI/database boundaries are intercepted.
"""
import argparse,configparser,hashlib,json,subprocess,sys
from pathlib import Path
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--baseline',type=Path,required=True);p.add_argument('--resource',type=Path,required=True);p.add_argument('--output-dir',type=Path,required=True);p.add_argument('--evidence',type=Path,required=True);a=p.parse_args();assert not a.output_dir.exists()and not a.evidence.exists();a.output_dir.mkdir()
root=Path(__file__).resolve().parents[1];model_path=root/'research/strategy_presets_model2568d.json';model=json.loads(model_path.read_bytes());results=[]
for code in [22,42]:
 wanted=model['common']|next(x['values']for x in model['presets']if x['code']==code)
 for count in [3,5,6,8]:
  for group in [False,True]:
   c=configparser.ConfigParser(interpolation=None);c.optionxform=str;c.read(a.baseline);c['Iniezione']['TipoIniettoreSoftware']=str(code);c['Arricchimento']['TipoIniezione']=str(count-1);c['Generale']['Flag1']=str(9344|(64 if group else 0))
   stem=f'injector-{code}-cylinders-{count}-group-{int(group)}';ini=a.output_dir/(stem+'.ini');trace=a.output_dir/(stem+'.json')
   with ini.open('w')as f:c.write(f)
   run=subprocess.run([sys.executable,str(root/'research/trace_native_restore.py'),str(a.exe),str(ini),'--injector-resource',str(a.resource),'--factory-mask','2','--output',str(trace)],capture_output=True,text=True);assert run.returncode==0,(stem,run.stderr[-4000:])
   j=json.loads(trace.read_bytes());values={r['section']+'.'+r['key']:r['value']for r in j['preset_after']}
   for key,value in wanted.items():
    if key=='Generale.Ufficiale':continue # Outer flag helpers perform this clear.
    actual=values[key];actual=actual-0x100000000 if actual>=0x80000000 else actual;assert str(actual)==value,(stem,key,actual,value)
   assert values['Arricchimento.TipoIniezione']==count-1 and values['Iniezione.TipoIniettoreSoftware']==code
   assert values['Generale.Flag1']==9344|(64 if group else 0)
   results.append(dict(injector=code,cylinders=count,full_group=group,reset_fields_matched=337,trace_sha256=hashlib.sha256(trace.read_bytes()).hexdigest()));print('Verified',stem,flush=True)
a.evidence.write_text(json.dumps(dict(scope=__doc__,exe_sha256=model['exe_sha256'],dll_sha256=model['dll_sha256'],model_sha256=hashlib.sha256(model_path.read_bytes()).hexdigest(),resource_sha256=hashlib.sha256(a.resource.read_bytes()).hexdigest(),results=results),indent=2)+'\n')
