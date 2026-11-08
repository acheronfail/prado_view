#!/usr/bin/env python3
"""Build Go component schemas from native factory evidence and DFM bindings."""
import argparse,collections,gzip,json,re
from pathlib import Path
p=argparse.ArgumentParser(description=__doc__);p.add_argument('defaults',type=Path);p.add_argument('--output',required=True,type=Path);a=p.parse_args()
root=Path(__file__).resolve().parents[1]
with gzip.open(a.defaults,'rt') as f:native=json.load(f)
catalog=json.loads((root/'internal/telemetry/catalog.json').read_text())
if native['binary_sha256']!=catalog['binary_sha256']:p.error('native/DFM build mismatch')
lookup={c['name']:c for c in catalog['components']}
formats={};profiles=[]
for profile in native['profiles']:
 counts=collections.Counter(x['name'] for x in profile['entries']);groups=collections.defaultdict(list)
 names={x['name'] for x in profile['entries']}
 for name in names:
  c=lookup[name];props=c['properties']
  if c['class']=='TAebNumber':groups[props['SerialCode']].append(props)
 optimized={}
 for code,props in groups.items():
  indices=sorted(p.get('RowIndex',0) for p in props)
  shapes={(p.get('DataLength',1),p.get('Signed',False),p.get('Precision',0)) for p in props}
  if len(shapes)==1 and all(p.get('Type')=='ntVectorElement' and not p.get('ReadOnly',False) for p in props) and indices==list(range(len(indices))):optimized[code]=len(indices)
 fields=[]
 for entry in profile['entries']:
  name=entry['name'];c=lookup[name];props=c['properties'];code=props['SerialCode'];kind=props.get('Type','');row=-1;column=-1;vector=False;element=0;count=1
  suffix=entry['key'][len(props['FileKeyName']):]
  if c['class']=='TAebVector' or c['class']=='TAebMatrix' and kind=='mtVector':
   vector=True;element=int(suffix);count=counts[name]
  elif c['class']=='TAebMatrix':
   row,element=map(int,suffix.split('_'));vector=True;count=props['ColCount']
  elif kind=='ntVectorElement':
   row=props.get('RowIndex',0)
   if code in optimized:element=row;row=-1;vector=True;count=optimized[code]
  elif kind=='ntMatrixElement':row=props.get('RowIndex',0);column=props.get('ColIndex',0)
  formats[name]={k:props[k] for k in ['DataLength','DataMask','Signed','Transformation','Coeffs','Precision'] if k in props}
  formats[name]['StoreUserValue']=props.get('StoreUserValue',True)
  fields.append(dict(name=name,section=entry['section'],key=entry['key'],default=entry['value'],source=dict(record=code,row=row,column=column,vector=vector,element=element,count=count,width=props.get('DataLength',1),signed=props.get('Signed',False))))
 profiles.append(dict(module=profile['module_selector'],fields=fields))
result=dict(binary_sha256=native['binary_sha256'],formats=formats,profiles=profiles,custom_tables=native['custom_tables'])
with a.output.open('xb') as f:
 with gzip.GzipFile(fileobj=f,mode='wb',mtime=0) as z:z.write(json.dumps(result,separators=(',',':')).encode())
print('Generated component schemas:',[(p['module'],len(p['fields'])) for p in profiles])
