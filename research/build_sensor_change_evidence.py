#!/usr/bin/env python3
"""Build synthetic native sensor-change dependency evidence for all ordinary IDs.
Uses the repository's serializer bindings and generated factory defaults. No
vehicle files, serial access, AEB GUI or native entrypoints are used.
"""
import argparse,configparser,hashlib,json,subprocess,sys,tempfile
from pathlib import Path
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--output',type=Path,required=True);a=p.parse_args()
root=Path(__file__).resolve().parent;bindings=root/'config_schema_evidence.json';cases=[]
with tempfile.TemporaryDirectory(prefix='aeb-sensor-change-')as folder:
 folder=Path(folder);factory=folder/'factory.ini'
 subprocess.run([sys.executable,str(root/'make_restore_fixture.py'),'--output',str(factory)],check=True,capture_output=True,text=True)
 for reducer in range(7):
  for gas in range(3):
   old=reducer|(gas<<5);cfg=configparser.ConfigParser(interpolation=None);cfg.optionxform=str;cfg.read(factory)
   cfg['Generale']['Ufficiale']='1';cfg['Temperatura']['TipoSensoreTemperaturaGas']=str(old)
   cfg['Accensione-Cambio']['TemperaturaCambio']='113';cfg['Accensione-Cambio']['TemperaturaMotoreCambio']='113'
   for i,v in enumerate([247,12,195,155]):cfg['Diagnosi']['TempDiagnosi'+str(i)]=str(v)
   for prefix in ['RifMot','Rif']:
    for i,v in enumerate([0,38,50,67,88,100,113,127,141,255]):cfg['Temperatura'][prefix+str(i)]=str(v)
   for i,v in enumerate([231,224,215,206,195,182,169,155,141]):cfg['Accensione-Cambio']['Prt00'+str(180+i)]=str(v)
   baseline=folder/f'selector-{old}.ini'
   with baseline.open('w')as f:cfg.write(f)
   for kind,count in [('reducer',7),('gas',3)]:
    for code in range(count):
     trace=folder/'trace.json'
     run=subprocess.run([sys.executable,str(root/'trace_sensor_change.py'),str(a.exe),'--bindings',str(bindings),'--baseline',str(baseline),'--kind',kind,'--code',str(code),'--output',str(trace)],capture_output=True,text=True)
     if run.returncode:raise RuntimeError(f'old={old}, {kind}={code}: {run.stderr[-2500:]}')
     d=json.loads(trace.read_bytes());assert d['official_flag_after']==0
     cases.append({'old_selector':old,'kind':kind,'code':code,'baseline_sha256':d['baseline_sha256'],'writes':[{k:w[k]for k in ['record','index','width','signed','value']}for w in d['writes']],'changed_fields':[{k:f[k]for k in ['section','key','before','after']}for f in d['changed_fields']],'component_callbacks':d['component_callbacks'],'component_raw_after':d['component_raw_after']})
print('Reached native parent returns in',len(cases),'sensor transitions')
report={'exe_sha256':hashlib.sha256(a.exe.read_bytes()).hexdigest(),'bindings_sha256':hashlib.sha256(bindings.read_bytes()).hexdigest(),'capabilities_hex':d['capabilities_hex'],'scope':'210 isolated native parent transitions: all21 ordinary source selectors and seven reducer/three gas targets. Raw fields come from synthetic factory defaults plus fixed varied thresholds/axes. Curve installation and known VCL component dispatch are explicitly modeled; complete component conversion/precision wrappers, callbacks and core setters execute natively. Serial calls are intercepted with success. Not ECU compatibility, component serial orchestration or vehicle validation. Same-selector cases deliberately record native re-encoding; production should preserve no-op drafts.','baseline_overrides':{'official':1,'changeover_raw':113,'engine_changeover_raw':113,'diagnosis_raw':[247,12,195,155],'temperature_axes_raw':[0,38,50,67,88,100,113,127,141,255],'starting_temperature_raw':[231,224,215,206,195,182,169,155,141],'preinjection_component_c':20},'cases':cases}
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n')
