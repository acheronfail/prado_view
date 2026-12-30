#!/usr/bin/env python3
"""Verify canonical core-file sensor loads preserve signed bank corrections.
Runs the isolated native core loader on synthetic defaults for all21 ordinary
sensor selectors. Curve installation is modeled from independently verified
curves; all serial calls are intercepted. Component dispatch and actual ECU
behaviour remain outside this evidence.
"""
import argparse,configparser,hashlib,json,subprocess,sys,tempfile
from pathlib import Path
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--output',type=Path,required=True);a=p.parse_args()
root=Path(__file__).resolve().parent
sha=hashlib.sha256(a.exe.read_bytes()).hexdigest();assert sha=='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
trims=[-6,-5,-4,-3,-2,-1,0,1,2,3,4,5];cases=[]
with tempfile.TemporaryDirectory(prefix='aeb-sensor-restore-')as folder:
 folder=Path(folder);factory=folder/'factory.ini'
 subprocess.run([sys.executable,str(root/'make_restore_fixture.py'),'--output',str(factory)],check=True,capture_output=True,text=True)
 for reducer in range(7):
  for gas in range(3):
   selector=reducer|(gas<<5);cfg=configparser.ConfigParser(interpolation=None);cfg.optionxform=str;cfg.read(factory)
   cfg['Temperatura']['TipoSensoreTemperaturaGas']=str(selector)
   for i,value in enumerate(trims):cfg['Iniezione']['CorrSecondaBancata'+str(i)]=str(value)
   baseline=folder/f'selector-{selector}.ini'
   with baseline.open('w')as f:cfg.write(f)
   trace=folder/f'trace-{selector}.json'
   run=subprocess.run([sys.executable,str(root/'trace_native_restore.py'),str(a.exe),str(baseline),'--sensor-curves','--output',str(trace)],capture_output=True,text=True)
   if run.returncode:raise RuntimeError(f'selector{selector}: {run.stderr[-3500:]}')
   d=json.loads(trace.read_bytes());bank=[w for w in d['writes']if w['record']==158];sensor=[w for w in d['writes']if w['record']==134]
   assert len(bank)==1 and len(sensor)==1,(selector,bank,sensor)
   bank=bank[0];sensor=sensor[0]
   assert bank['width']==1 and bank['count']==12 and bank['code']&1024 and bank['index']is None
   assert bank['pointer']==0x2684 and bank['helper']=='0x550a9c'
   assert sensor['width']==2 and sensor['count']==1
   values=[v if v<0x80000000 else v-0x100000000 for v in bank['values']]
   assert values==trims and sensor['values']==[selector]
   assert d['writes'].index(sensor)<d['writes'].index(bank)
   cases.append({'selector':selector,'sensor_write_at':sensor['at'],'bank_write_at':bank['at'],'bank_helper':bank['helper'],'bank_flags':bank['code'],'bank_width':bank['width'],'bank_count':bank['count'],'bank_values':values,'bank_buffer':bank['pointer'],'sensor_before_bank':d['writes'].index(sensor)<d['writes'].index(bank),'legacy_unsigned_axis_writes':0})
report={'exe_sha256':sha,'scope':'Native core full-file loader for21 ordinary selectors on synthetic defaults and varied signed bank trims. Curve installation modeled; pure conversion helpers execute. Serial writes intercepted. Component orchestration, error handling and vehicle behaviour are not verified. Canonical file loading writes the twelve signed bank corrections, not the nine-point unsigned legacy sensor-handler axis.','bank_file_keys':'Iniezione.CorrSecondaBancata0..11','cases':cases}
a.output.write_text(json.dumps(report,indent=2)+'\n');print('Verified canonical bank-correction writes for',len(cases),'ordinary sensor profiles')
