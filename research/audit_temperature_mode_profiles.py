#!/usr/bin/env python3
"""Compare synthetic native load/read/write traces across24 temperature modes.
No entrypoint, UI, OS or real transport executes: trace_native_restore.py
whitelists and intercepts all external calls. This establishes host schema/layout
compatibility, not firmware acceptance, physical sensor wiring or edit semantics.
"""
import argparse,configparser,gzip,hashlib,json,subprocess,sys
from pathlib import Path
from concurrent.futures import ThreadPoolExecutor
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--output-dir',type=Path,required=True);p.add_argument('--output',type=Path,required=True);p.add_argument('--ordinary-gas-matrix',action='store_true',help='audit768 ordinary contexts with gas-temperature criterion off/on');a=p.parse_args()
root=Path(__file__).resolve().parents[1];native=root/'internal/config/native_model2568d.json';component=root/'internal/config/components_model2568d.json.gz'
a.output_dir.mkdir(exist_ok=False)
base=configparser.ConfigParser(interpolation=None);base.optionxform=str
for f in json.loads(native.read_bytes())['fields']+json.loads(gzip.decompress(component.read_bytes()))['profiles'][0]['fields']:
 if f['section']not in base:base[f['section']]={}
 base[f['section']][f['key']]=str(f['default'])
base['Generale']['Centralina']='MODELLO_2568D';base['MappaCoefficientiK']['NumeroRighe']='12';base['MappaCoefficientiK']['NumeroColonne']='12'
contexts=[(f1,136|bits)for f1 in [9344,1152,1168]for bits in range(8)]
if a.ordinary_gas_matrix:contexts=[((base if valve else base&~128)|(256 if mono else 0),f2|gas)for base in [9344,1152,1168,9856,1664,1680]for valve in [False,True]for mono in [False,True]for f2 in [1,9,129,137,257,265,385,393,8193,8201,8321,8329,8449,8457,8577,8585]for gas in [0,2]]
# Prepare files sequentially; subprocess traces are independent.
inputs=[]
for f1,f2 in contexts:
 base['Generale']['Flag1']=str(f1);base['Generale']['Flag2']=str(f2);stem=a.output_dir/f'flags-{f1}-{f2}';ini=stem.with_suffix('.ini');out=stem.with_suffix('.json')
 with ini.open('w')as f:base.write(f)
 inputs.append((f1,f2,ini,out))
def run(item):
 f1,f2,ini,out=item
 result=subprocess.run([sys.executable,str(Path(__file__).with_name('trace_native_restore.py')),str(a.exe),str(ini),'--map-profile-audit','--output',str(out)],capture_output=True,text=True)
 assert result.returncode==0,(f1,f2,result.stderr[-1000:])
 x=json.loads(out.read_bytes());assert x['phases']==[dict(mode=mode,reached_boundary=True,flag1=f1,flag2=f2)for mode in [1,2,8]]
 return dict(flag1=f1,flag2=f2,input_sha256=hashlib.sha256(ini.read_bytes()).hexdigest(),trace_sha256=hashlib.sha256(out.read_bytes()).hexdigest()),x
with ThreadPoolExecutor(max_workers=4)as pool:results=list(pool.map(run,inputs))
original=results[1][1];assert [len(original[k])for k in ['reads','bindings','writes']]==[395,1784,774]
for profile,x in results:
 assert x['reads']==original['reads']and x['bindings']==original['bindings']and len(x['writes'])==774
 changes=[]
 for before,after in zip(original['writes'],x['writes']):
  left,right=[{k:v for k,v in w.items()if k!='last_reads'}for w in [before,after]]
  if left!=right:
   assert left['record']==right['record']==3 and {k:v for k,v in left.items()if k!='values'}=={k:v for k,v in right.items()if k!='values'}
   assert right['values']==[profile['flag1'],profile['flag2']];changes.append(3)
 profile['changed_records']=changes
fingerprint=lambda x:hashlib.sha256(json.dumps(x,sort_keys=True,separators=(',',':')).encode()).hexdigest()
report=dict(exe_sha256=hashlib.sha256(a.exe.read_bytes()).hexdigest(),scope=__doc__+(' Additional matrix:768 ordinary MAP/sensitivity/valve/monofuel/petrol/diagnostic contexts, varying only gas-temperature criterion bit2; engine input and reducer-off remain outside production support.'if a.ordinary_gas_matrix else ''),input_schema_sha256={str(path.relative_to(root)):hashlib.sha256(path.read_bytes()).hexdigest()for path in [native,component]},trace_tool_sha256=hashlib.sha256(Path(__file__).with_name('trace_native_restore.py').read_bytes()).hexdigest(),profiles=[x for x,_ in results],read_descriptors=395,file_bindings=1784,write_calls=774,read_descriptors_sha256=fingerprint(original['reads']),file_bindings_sha256=fingerprint(original['bindings']),write_layouts_sha256=fingerprint([{k:v for k,v in w.items()if k not in ['last_reads','values']}for w in original['writes']]))
a.output.write_text(json.dumps(report,indent=2)+'\n');print(f'Verified{len(contexts)} temperature profiles:395 reads,1784 bindings and774 writes; only record3 flags differ')
