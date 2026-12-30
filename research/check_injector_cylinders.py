#!/usr/bin/env python3
"""Check the ordinary engine-count applicability of the recovered injector reset."""
import argparse,configparser,hashlib,json,subprocess,sys
from pathlib import Path
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--baseline',required=True,type=Path);p.add_argument('--resource',required=True,type=Path);p.add_argument('--output-dir',required=True,type=Path);p.add_argument('--evidence-output',required=True,type=Path);a=p.parse_args()
if a.output_dir.exists()or a.evidence_output.exists():p.error('outputs must be new')
a.output_dir.mkdir();root=Path(__file__).resolve().parents[1];model=json.loads((root/'internal/config/injector_presets_model2568d.json').read_text());desired=model['common']|next(x['values']for x in model['presets']if x['code']==42);results=[]
for count in [3,5,6,8]:
 cfg=configparser.ConfigParser(interpolation=None);cfg.optionxform=str;cfg.read(a.baseline);cfg['Arricchimento']['TipoIniezione']=str(count-1)
 baseline=a.output_dir/f'cylinders-{count}.ini'
 with baseline.open('w')as f:cfg.write(f)
 dest=a.output_dir/f'cylinders-{count}.json';cmd=[sys.executable,str(root/'research/trace_native_restore.py'),str(a.exe),str(baseline),'--injector-resource',str(a.resource),'--injector-code','42','--output',str(dest)]
 run=subprocess.run(cmd,capture_output=True,text=True)
 if run.returncode:raise RuntimeError(run.stderr[-4000:])
 trace=json.loads(dest.read_text());values={x['section']+'.'+x['key']:x['value']for x in trace['preset_after']}
 for key,value in desired.items():
  actual=values[key]
  if isinstance(actual,int)and actual>=0x80000000:actual-=0x100000000
  assert str(actual)==value,(count,key,actual,value)
 assert values['Arricchimento.TipoIniezione']==count-1
 results.append({'cylinders':count,'trace_sha256':hashlib.sha256(dest.read_bytes()).hexdigest(),'reset_fields_matched':len(desired),'engine_count_retained':True})
 print('Verified native preset for',count,'cylinders',flush=True)
a.evidence_output.write_text(json.dumps({'scope':'Synthetic ordinary engine-count applicability; injector42 representative. All30 choices independently checked at factory4-cylinder baseline and a perturbed baseline. Vehicle validation pending.','model_sha256':hashlib.sha256((root/'internal/config/injector_presets_model2568d.json').read_bytes()).hexdigest(),'results':results},indent=2)+'\n')
