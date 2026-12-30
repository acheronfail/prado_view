#!/usr/bin/env python3
"""Compare map-reset progress-enabled core effects with the audited preset model.

Inputs are previously generated synthetic factory/perturbed traces, never vehicle
configurations. Child emulators intercept INI/database/transport/progress UI. This
checks data effects, not real programming traffic or firmware support.
"""
import argparse,concurrent.futures,hashlib,json,subprocess,sys,tempfile
from pathlib import Path
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('traces',type=Path);p.add_argument('resources',type=Path);p.add_argument('--output',type=Path,required=True);a=p.parse_args()
root=Path(__file__).resolve().parents[1];model_path=root/'internal/config/strategy_presets_model2568d.json';model=json.loads(model_path.read_bytes());manifest=json.loads((a.traces/'evidence.json').read_bytes());schema=json.loads((root/'internal/config/native_model2568d.json').read_bytes());parameter_keys={f['section']+'.'+f['key']for f in schema['fields']if f['sources']}
assert hashlib.sha256(a.exe.read_bytes()).hexdigest()==model['exe_sha256']==manifest['exe_sha256']
lookup=json.loads((root/'research/injector_presets_evidence.json').read_bytes());rows=[r for r in manifest['results']if r['kind']=='strategy'and r['choice']==0];assert len(rows)==60
resource_hashes={r['id']:r['decoded_sha256']for r in lookup['resources']}
def values(j,name):return {r['section']+'.'+r['key']:str(r['value']if not isinstance(r['value'],int)or r['value']<0x80000000 else r['value']-0x100000000)for r in j[name]}
with tempfile.TemporaryDirectory(prefix='gasscope-map-reset-')as temporary:
 def one(row):
  code=row['injector_code'];variant=row['variant'];stem=(f'injector-{code}-'if code!=42 else'')+f'strategy-0-{variant}';baseline=a.traces/(stem+'.ini');old=a.traces/(stem+'.json');resource=a.resources/f'resource-{row["resource"]}.ini'
  assert hashlib.sha256(baseline.read_bytes()).hexdigest()==row['input_sha256'] and hashlib.sha256(old.read_bytes()).hexdigest()==row['trace_sha256']
  assert hashlib.sha256(resource.read_bytes()).hexdigest()==row['resource_sha256']==resource_hashes[row['resource']]
  output=Path(temporary)/(stem+'.json');run=subprocess.run([sys.executable,str(root/'research/map_reset_core_trace.py'),str(a.exe),str(baseline),'--injector-resource',str(resource),'--factory-mask','2','--output',str(output)],capture_output=True,text=True);assert run.returncode==0,(stem,run.stderr[-2000:])
  raw=output.read_bytes();j=json.loads(raw);assert j['factory_mask']==2 and all(p['reached_boundary']for p in j['phases'])
  expected=model['common']|next(p['values']for p in model['presets']if p['code']==code);expected={k:v for k,v in expected.items()if k!='Generale.Ufficiale'};before,after=values(j,'preset_before'),values(j,'preset_after');assert len(expected)==337 and all(after[k]==v for k,v in expected.items()),stem
  unrelated={k:[before[k],after[k]]for k in parameter_keys&before.keys()&after.keys()if k not in expected and before[k]!=after[k]};assert not unrelated,(stem,unrelated)
  return dict(injector=code,variant=variant,resource=row['resource'],parameters=337,input_sha256=row['input_sha256'],resource_sha256=row['resource_sha256'],trace_sha256=hashlib.sha256(raw).hexdigest())
 with concurrent.futures.ThreadPoolExecutor(max_workers=2)as pool:results=list(pool.map(one,rows))
report=dict(scope=__doc__,exe_sha256=model['exe_sha256'],dll_sha256=model['dll_sha256'],model_sha256=hashlib.sha256(model_path.read_bytes()).hexdigest(),common_harness_sha256=hashlib.sha256((root/'research/trace_native_restore.py').read_bytes()).hexdigest(),wrapper_sha256=hashlib.sha256((root/'research/map_reset_core_trace.py').read_bytes()).hexdigest(),progress_flag=1,progress_window_children=0,results=results)
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print(f'Verified {len(results)} reset-core baselines across {len(model["presets"])} injector types')
