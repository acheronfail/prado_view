#!/usr/bin/env python3
"""Batch isolated injector traces across choices and distinct synthetic baselines.
Runs the existing call-intercepting trace harness; never starts AEB or serial I/O.
"""
import argparse,configparser,hashlib,json,subprocess,sys
from pathlib import Path
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--resources-dir',type=Path,required=True);p.add_argument('--baseline',type=Path,required=True);p.add_argument('--reference-trace',type=Path,required=True);p.add_argument('--output-dir',type=Path,required=True);p.add_argument('--codes',type=int,nargs='*');a=p.parse_args()
if a.output_dir.exists():p.error('output directory must be new')
a.output_dir.mkdir();root=Path(__file__).resolve().parent
lookup=json.loads((root/'injector_presets_evidence.json').read_text());native=json.loads((root.parent/'internal/config/native_model2568d.json').read_text());reference=json.loads(a.reference_trace.read_text());touched=set(reference['touched_offsets']);bindings={(x['section'],x['key']):x for x in reference['bindings']}
cfg=configparser.ConfigParser(interpolation=None);cfg.optionxform=str;cfg.read(a.baseline)
# Perturb fields actually touched by resource/parameter application. Preserve
# geometry and capability selectors so the second baseline stays in this profile.
variants={'factory':a.baseline}
for variant in ['perturbed','pressure_compatibility']:
 c=configparser.ConfigParser(interpolation=None);c.optionxform=str;c.read(a.baseline)
 if variant=='perturbed':
  for f in native['fields']:
   key=(f['section'],f['key']);binding=bindings.get(key)
   if not binding or binding['offset']not in touched or 'Numero'in f['key'] or any(s['record']in [3,13,20,52,53,121,134,148]for s in f['sources']):continue
   value=c.get(*key,fallback='')
   try:n=int(value)
   except ValueError:continue
   low,high=-32768,32767
   if f['sources']:
    s=f['sources'][0];bits=8*s['width'];low=-(1<<(bits-1))if s['signed']else 0;high=(1<<(bits-1))-1 if s['signed']else (1<<bits)-1
   c[f['section']][f['key']]=str((0 if n else 1) if f['boolean'] else n-1 if n>=high else n+1)
 else:
  c['Generale']['OffsetDiff']='-108';c['Generale']['PendenzaDiff']='542'
 dest=a.output_dir/(variant+'.ini')
 with dest.open('w')as out:c.write(out)
 variants[variant]=dest
results=[]
choices=[x for x in lookup['choices']if not a.codes or x['code']in a.codes]
for choice in choices:
 code=choice['code'];resource=lookup['resource_selection_model_0x38'][str(code)]['lpg']
 for variant,baseline in variants.items():
  # All choices get two baselines; one representative exercises the independent
  # pressure compatibility branch, whose condition does not depend on the type.
  if variant=='pressure_compatibility'and code!=42:continue
  dest=a.output_dir/f'{variant}-{code}.json'
  cmd=[sys.executable,str(root/'trace_native_restore.py'),str(a.exe),str(baseline),'--injector-resource',str(a.resources_dir/f'resource-{resource}.ini'),'--injector-code',str(code),'--output',str(dest)]
  run=subprocess.run(cmd,capture_output=True,text=True)
  if run.returncode:raise RuntimeError(f'{variant} injector {code}:\n'+run.stderr[-5000:])
  results.append({'code':code,'variant':variant,'trace':dest.name,'trace_sha256':hashlib.sha256(dest.read_bytes()).hexdigest()})
 print('Traced injector',code,choice['name'],flush=True)
(a.output_dir/'manifest.json').write_text(json.dumps({'scope':'synthetic offline selected-injector traces; no GUI/ECU','results':results},indent=2)+'\n');print('Completed',len(results),'native traces')
