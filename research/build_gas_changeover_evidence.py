#!/usr/bin/env python3
"""Retain actual serialized effects of42 native gas-changeover mode transitions.
Synthetic baseline only, hash-checked against the retained profile audit. All
transport is intercepted by trace_sensor_change.py. No entrypoint, GUI, OS,
Wine or vehicle access. Conversion table installation retains that tool's scope.
"""
import argparse,collections,configparser,hashlib,json,subprocess,sys
from pathlib import Path
from concurrent.futures import ThreadPoolExecutor
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--baseline',type=Path,required=True);p.add_argument('--bindings',type=Path,required=True);p.add_argument('--output-dir',type=Path,required=True);p.add_argument('--output',type=Path,required=True);a=p.parse_args();root=Path(__file__).parent
profile=json.loads((root/'temperature_mode_profile_evidence.json').read_bytes());origin=next(p for p in profile['profiles']if p['flag1']==9344 and p['flag2']==137)
assert hashlib.sha256(a.baseline.read_bytes()).hexdigest()==origin['input_sha256']and hashlib.sha256(a.bindings.read_bytes()).hexdigest()==origin['trace_sha256']
a.output_dir.mkdir(exist_ok=False)
keys=['Generale.Flag1','Generale.Flag2','Generale.Ufficiale','Temperatura.TipoSensoreTemperaturaGas','Accensione-Cambio.TemperaturaMotoreCambio']
keys += [f'Diagnosi.TempDiagnosi{i}'for i in range(4)]+[f'Accensione-Cambio.Prt{180+i:05d}'for i in range(9)]+[f'Temperatura.RifMot{i}'for i in range(10)]
inputs=[]
for reducer in range(7):
 for gas in range(3):
  for enabled in [False,True]:
   cfg=configparser.ConfigParser(interpolation=None);cfg.optionxform=str;cfg.read(a.baseline);selector=reducer|(gas<<5)
   cfg['Temperatura']['TipoSensoreTemperaturaGas']=str(selector);cfg['Generale']['Flag2']='137'if enabled else '139';cfg['Generale']['Ufficiale']='1'
   path=a.output_dir/f'{selector}-{int(enabled)}';ini=path.with_suffix('.ini');out=path.with_suffix('.json')
   with ini.open('w')as f:cfg.write(f)
   values={k:cfg[k.split('.')[0]][k.split('.')[1]]for k in keys};inputs.append((selector,enabled,ini,out,values))
def run(item):
 selector,enabled,ini,out,values=item
 proc=subprocess.run([sys.executable,str(root/'trace_sensor_change.py'),str(a.exe),'--bindings',str(a.bindings),'--baseline',str(ini),'--kind','gas-changeover','--code',str(int(enabled)),'--output',str(out)],capture_output=True,text=True);assert proc.returncode==0,(selector,enabled,proc.stderr[-1000:])
 x=json.loads(out.read_bytes());assert len(x['writes'])==26
 changes={f['section']+'.'+f['key']:str(f['after'])for f in x['changed_fields']};assert set(changes)<=set(keys)
 assert changes['Generale.Flag2']==('139'if enabled else'137');changes['Generale.Ufficiale']='0'
 return dict(selector=selector,enabled=enabled,inputs=values,changes=changes,trace_sha256=hashlib.sha256(out.read_bytes()).hexdigest())
with ThreadPoolExecutor(max_workers=4)as pool:cases=list(pool.map(run,inputs))
a.output.write_text(json.dumps(dict(exe_sha256=profile['exe_sha256'],scope=__doc__,trace_tool_sha256=hashlib.sha256((root/'trace_sensor_change.py').read_bytes()).hexdigest(),cases=cases),separators=(',',':'))+'\n');print('Verified42 complete gas-changeover transitions across all21 known sensor pairs')
