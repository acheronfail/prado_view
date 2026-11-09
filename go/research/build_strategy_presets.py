#!/usr/bin/env python3
"""Derive strategy reset constants after independent synthetic baseline checks.
Research model only: not embedded by GasScope until the coupled edit/review/load
workflow and its applicability checks are implemented. No vehicle input accepted.
"""
import argparse,hashlib,json
from pathlib import Path
p=argparse.ArgumentParser(description=__doc__);p.add_argument('traces',type=Path);p.add_argument('--model',type=Path,required=True);p.add_argument('--evidence',type=Path,required=True);a=p.parse_args();assert not a.model.exists()and not a.evidence.exists()
root=Path(__file__).resolve().parents[1];schema=json.loads((root/'internal/config/native_model2568d.json').read_bytes());keys={f['section']+'.'+f['key']for f in schema['fields']if f['sources']}
manifest=json.loads((a.traces/'evidence.json').read_bytes());lookup=json.loads((root/'research/injector_presets_evidence.json').read_bytes());assert lookup['dll_sha256']==manifest['dll_sha256'];resource_hashes={r['id']:r['decoded_sha256']for r in lookup['resources']};choices=lookup['choices'];assert len(manifest['results'])==2*len(choices)==60
presets=[];evidence=[]
for choice in choices:
 code=choice['code'];versions=[];inputs=[]
 for variant in ['factory','perturbed']:
  row=next(r for r in manifest['results']if r['injector_code']==code and r['kind']=='strategy'and r['choice']==0 and r['variant']==variant)
  path=a.traces/((f'injector-{code}-'if code!=42 else'')+f'strategy-0-{variant}.json');raw=path.read_bytes();assert hashlib.sha256(raw).hexdigest()==row['trace_sha256']
  j=json.loads(raw);assert row['resource_sha256']==j['resource_sha256']==resource_hashes[row['resource']]
  assert j['factory_mask']==2 and all(p['reached_boundary']for p in j['phases'])
  bindings={r['section']+'.'+r['key']:r['offset']for r in j['bindings']};touched=set(j['touched_offsets']);all_values={r['section']+'.'+r['key']:r['value']for r in j['preset_after']}
  assert all_values['MappaCoefficientiK.NumeroRighe']==12 and all_values['MappaCoefficientiK.NumeroColonne']==12
  values={k:str(v if v<0x80000000 else v-0x100000000)for k,v in all_values.items()if k in keys and bindings.get(k)in touched}
  assert 'Generale.Flag1'not in values and 'Generale.Flag2'not in values and 'Generale.Flag3'not in values and 'Generale.Flag4'not in values
  assert 'Iniezione.TipoIniettoreSoftware'not in values
  if variant=='perturbed':
   assert set(row['perturbed_parameters'])==set(values)and not row['unseeded_parameters'],('incomplete baseline perturbation',code)
  versions.append(values);inputs.append({k:row[k]for k in ['trace_sha256','input_sha256','resource_sha256']})
 assert versions[0]==versions[1],('baseline-dependent reset',code,{k:(v,versions[1].get(k))for k,v in versions[0].items()if v!=versions[1].get(k)})
 assert len(versions[0])==337,(code,len(versions[0]))
 versions[0]['Generale.Ufficiale']='0'
 presets.append(dict(code=code,name=choice['name'],values=versions[0]));evidence.append(dict(code=code,reset_parameters=337,inputs=inputs))
assert len({tuple(sorted(x['values']))for x in presets})==1
common={k:v for k,v in presets[0]['values'].items()if all(x['values'][k]==v for x in presets)}
for preset in presets:preset['values']={k:v for k,v in preset['values'].items()if k not in common}
outer=json.loads((root/'research/injection_strategy_evidence.json').read_bytes());axis=[w['value']for w in next(c for c in outer['cases']if c['selection']==2 and c['reply']==6)['writes']if w['record']==55]
assert len(axis)==12
model=dict(scope=__doc__,exe_sha256=manifest['exe_sha256'],dll_sha256=manifest['dll_sha256'],timebase=2560,factory_mask=2,common=common,presets=presets,full_group_axis_raw=axis)
a.model.write_text(json.dumps(model,separators=(',',':'))+'\n')
a.evidence.write_text(json.dumps(dict(scope=__doc__,exe_sha256=model['exe_sha256'],dll_sha256=model['dll_sha256'],model_sha256=hashlib.sha256(a.model.read_bytes()).hexdigest(),harness_sha256=manifest['harness_sha256'],shared_values=len(common),profiles=evidence),indent=2)+'\n')
print('Derived',len(presets),'strategy presets with',len(common),'shared reset values; 337 native fields per type plus manufacturer flag')
