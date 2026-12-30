#!/usr/bin/env python3
"""Build native injector reset values only after cross-baseline verification.
Factory traces must use trace_injector_choices.py. No vehicle files are accepted.
Host-only vehicle identity/notes/metadata are deliberately retained by GasScope;
this generator contains only file fields backed by native parameter sources plus
AEB's manufacturer flag reset. Loading still uses the complete restore planner.
"""
import argparse,hashlib,json
from pathlib import Path
p=argparse.ArgumentParser(description=__doc__);p.add_argument('traces',type=Path);p.add_argument('--bindings',type=Path,required=True,help='resource-only native trace retaining canonical object bindings');p.add_argument('--output',type=Path,required=True);p.add_argument('--evidence-output',type=Path,required=True);a=p.parse_args()
if a.output.exists()or a.evidence_output.exists():p.error('outputs must be new')
root=Path(__file__).resolve().parents[1];lookup=json.loads((root/'research/injector_presets_evidence.json').read_text());schema=json.loads((root/'internal/config/native_model2568d.json').read_text());manifest=json.loads((a.traces/'manifest.json').read_text());native={(f['section'],f['key']):f for f in schema['fields']}
canonical=json.loads(a.bindings.read_text());canonical_bindings={(x['section'],x['key']):x['offset']for x in canonical['bindings']}
assert canonical_bindings['Iniezione','TipoIniettoreSoftware']==0x22b8
presets=[];evidence=[]
for choice in lookup['choices']:
 code=choice['code'];traces=[]
 for variant in ['factory','perturbed']:
  entry=next(x for x in manifest['results']if x['code']==code and x['variant']==variant);path=a.traces/entry['trace'];data=path.read_bytes();assert hashlib.sha256(data).hexdigest()==entry['trace_sha256'];j=json.loads(data)
  assert j['injector_code']==code and [x['mode']for x in j['phases']]==[1,4,9,'parameters','pressure_dependency',4]
  assert all(x['reached_boundary']for x in j['phases']);assert all(j['selector_probes'][str(n)]==0 for n in [1,18,27])
  assert [(x['record'],x['index'],x['values'])for x in j['writes'][-2:]]==[(148,1,[code]),(148,0,[code])]
  traces.append(j)
 def values(j):return {(x['section'],x['key']):x['value']for x in j['preset_after']}
 av,bv=map(values,traces);bindings={(x['section'],x['key']):x['offset']for x in traces[0]['bindings']};touched=set(traces[0]['touched_offsets'])|set(traces[1]['touched_offsets'])
 # The pure custom-map helper reads the same type key into a stack local.
 # Prefer the separately traced object binding when that read shadows it.
 for key,offset in list(bindings.items()):
  if not 0<=offset<0x8000:bindings[key]=canonical_bindings.get(key,offset)
 fields={}
 for key,f in native.items():
  if not f['sources'] or key not in bindings or bindings[key]not in touched:continue
  assert key in av and key in bv and av[key]==bv[key],f'baseline-dependent {code} {key}: {av.get(key)} / {bv.get(key)}'
  n=av[key]
  assert isinstance(n,int),key
  if n>=0x80000000:n-=0x100000000
  fields['.'.join(key)]=str(n)
 assert all(av['MappaCoefficientiK',key]==12 for key in ['NumeroRighe','NumeroColonne'])
 assert fields['Iniezione.TipoIniettoreSoftware']==str(code)
 fields['Generale.Ufficiale']='0'
 presets.append({'code':code,'name':choice['name'],'values':fields})
 evidence.append({'code':code,'name':choice['name'],'reset_fields':len(fields),'trace_sha256':[hashlib.sha256((a.traces/next(x['trace']for x in manifest['results']if x['code']==code and x['variant']==variant)).read_bytes()).hexdigest()for variant in ['factory','perturbed']]})
common={k:v for k,v in presets[0]['values'].items()if all(x['values'].get(k)==v for x in presets)}
for preset in presets:preset['values']={k:v for k,v in preset['values'].items()if k not in common}
pressure=json.loads((a.traces/'pressure_compatibility-42.json').read_text());pv=values(pressure);assert pv['Generale','Flag1']==0x490
model={'exe_sha256':schema['binary_sha256'],'dll_sha256':lookup['dll_sha256'],'identification':'0038340b','timebase':2560,'flag1_normalized':0x2480,'flag2':0x89,'rows':12,'columns':12,'common':common,'presets':presets}
a.output.write_text(json.dumps(model,indent=2)+'\n')
a.evidence_output.write_text(json.dumps({'scope':'Ordinary LPG MODELLO_2568D preset reset; factory native defaults/map and electrical setters, plus pressure compatibility dependency. Database/INI/transport are modeled. Host-only vehicle metadata preserved. Vehicle validation pending.','exe_sha256':model['exe_sha256'],'dll_sha256':model['dll_sha256'],'canonical_bindings_sha256':hashlib.sha256(a.bindings.read_bytes()).hexdigest(),'common_fields':len(common),'presets':evidence,'pressure_compatibility':{'before_offset':-108,'before_slope':542,'result_flag1':0x490,'supported_by_editor':False},'model_sha256':hashlib.sha256(a.output.read_bytes()).hexdigest()},indent=2)+'\n')
print('Verified',len(presets),'presets across two baselines each;',len(common),'shared fields')
