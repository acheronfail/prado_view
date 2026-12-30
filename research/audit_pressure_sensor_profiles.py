#!/usr/bin/env python3
"""Check native core serialization across the seven pressure preset coefficients.
Synthetic data only; native code runs in the existing isolated trace harness with
all serial/UI/OS boundaries intercepted. Component compatibility is separate.
"""
import argparse,configparser,hashlib,json,subprocess,sys,tempfile
from pathlib import Path
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--output',type=Path,required=True);a=p.parse_args();root=Path(__file__).resolve().parent
choices=json.loads((root/'pressure_sensor_evidence.json').read_bytes())['presets'];results=[]
fp=lambda v:hashlib.sha256(json.dumps(v,sort_keys=True,separators=(',',':')).encode()).hexdigest()
with tempfile.TemporaryDirectory(prefix='aeb-pressure-profiles-')as tmp:
 d=Path(tmp);base=d/'base.ini';subprocess.run([sys.executable,str(root/'make_restore_fixture.py'),'--output',str(base)],check=True,capture_output=True)
 baseline=None
 for i,preset in enumerate(choices):
  c=configparser.ConfigParser(interpolation=None);c.optionxform=str;c.read(base);c['Generale']['OffsetDiff']=str(preset['offset']);c['Generale']['PendenzaDiff']=str(preset['slope']);c['Generale']['Flag1']=str(1168 if i==0 else 9344)
  c['Temperatura']['TipoSensoreTemperaturaGas']=str(preset['reducer']);ini=d/f'{i}.ini';trace=d/f'{i}.json'
  with ini.open('w')as f:c.write(f)
  run=subprocess.run([sys.executable,str(root/'trace_native_restore.py'),str(a.exe),str(ini),'--map-profile-audit','--sensor-curves','--output',str(trace)],capture_output=True,text=True);assert run.returncode==0,(preset['name'],run.stderr[-2000:])
  j=json.loads(trace.read_bytes());layouts=[{k:v for k,v in w.items()if k not in ['last_reads','values']}for w in j['writes']]
  if baseline is None:baseline=j;layout=layouts
  result=dict(name=preset['name'],input_sha256=hashlib.sha256(ini.read_bytes()).hexdigest(),trace_sha256=hashlib.sha256(trace.read_bytes()).hexdigest(),reads=len(j['reads']),bindings=len(j['bindings']),writes=len(j['writes']),same_reads=j['reads']==baseline['reads'],same_bindings=j['bindings']==baseline['bindings'],same_write_layout=layouts==layout,reads_sha256=fp(j['reads']),bindings_sha256=fp(j['bindings']),layouts_sha256=fp(layouts))
  results.append(result);print(preset['name'],result['reads'],result['bindings'],result['writes'],result['same_reads'],result['same_bindings'],result['same_write_layout'],flush=True)
a.output.write_text(json.dumps(dict(scope=__doc__,exe_sha256=hashlib.sha256(a.exe.read_bytes()).hexdigest(),harness_sha256=hashlib.sha256((root/'trace_native_restore.py').read_bytes()).hexdigest(),profiles=results),indent=2)+'\n')
