#!/usr/bin/env python3
"""Trace strategy/turbo factory masks against synthetic baselines only.
DLL resource selector runs in a guarded emulator. Child traces use native core
with intercepted transport/database/INI calls. No application or ECU executes.
No output is a production preset model or a claim of profile read/write support.
"""
import argparse,configparser,hashlib,json,struct,subprocess,sys
from pathlib import Path
from unicorn import Uc,UC_ARCH_X86,UC_MODE_32,UC_HOOK_CODE
from unicorn.x86_const import *
from capstone import Cs,CS_ARCH_X86,CS_MODE_32
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('dll',type=Path);p.add_argument('--baseline',type=Path,required=True);p.add_argument('--resources-dir',type=Path,required=True);p.add_argument('--output-dir',type=Path,required=True);a=p.parse_args()
assert not a.output_dir.exists();a.output_dir.mkdir()
root=Path(__file__).resolve().parents[1];schema=json.loads((root/'internal/config/native_model2568d.json').read_text())
assert hashlib.sha256(a.exe.read_bytes()).hexdigest()=='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
b=a.dll.read_bytes();dll_sha=hashlib.sha256(b).hexdigest();assert dll_sha=='eb7d1200b034f555bbd8e9c3b14d275e20e7d4847b32bfad25efbe806da2ad1e'
pe=struct.unpack_from('<I',b,60)[0];opt=struct.unpack_from('<H',b,pe+20)[0];ss=[struct.unpack_from('<4I',b,pe+24+opt+i*40+8)for i in range(struct.unpack_from('<H',b,pe+6)[0])]
u=Uc(UC_ARCH_X86,UC_MODE_32);u.mem_map(0x400000,0x1200000);u.mem_map(0x3000000,0x10000)
for _,v,n,r in ss:u.mem_write(0x400000+v,b[r:r+n])
md=Cs(CS_ARCH_X86,CS_MODE_32)
def guard(vm,addr,size,_):
 assert 0x402b44<=addr<0x402bcc,hex(addr)
 assert next(md.disasm(bytes(vm.mem_read(addr,size)),addr)).mnemonic!='call'
u.hook_add(UC_HOOK_CODE,guard)
def resource(group,turbo):
 # Installed selector ignores turbo (name/subclient args) and group, but both
 # branch inputs remain explicit. The handler's separate mask controls resets.
 args=[0x38,0,int(group),42,0,0];u.mem_write(0x3008000,struct.pack('<7I',0x3001000,*args));u.reg_write(UC_X86_REG_ESP,0x3008000);u.emu_start(0x402b44,0x3001000,count=10000);assert u.reg_read(UC_X86_REG_EIP)==0x3001000;return u.reg_read(UC_X86_REG_EAX)
base=configparser.ConfigParser(interpolation=None);base.optionxform=str;base.read(a.baseline)
assert base['Generale']['Centralina']=='MODELLO_2568D'
base['Iniezione']['TipoIniettoreSoftware']='42'
parameter_keys={f['section']+'.'+f['key']for f in schema['fields']if f['sources']}
results=[]
for kind,choices,mask in [('strategy',range(5),2),('turbo',range(2),128)]:
 for choice in choices:
  for variant in ['factory','perturbed']:
   c=configparser.ConfigParser(interpolation=None);c.optionxform=str;c.read_dict(base)
   group=kind=='strategy'and choice in [2,4];mj=kind=='strategy'and choice==1;group_mj=kind=='strategy'and choice in [3,4];turbo=kind=='turbo'and choice==1
   c['Generale']['Flag1']=str((int(c['Generale']['Flag1'])&~64)|(64 if group else 0));c['Generale']['Flag2']=str((int(c['Generale']['Flag2'])&~(32|16384))|(16384 if mj else 0)|(32 if turbo else 0));c['Generale']['Flag4']=str((int(c['Generale']['Flag4'])&~64)|(64 if group_mj else 0))
   if variant=='perturbed':
    for section,key in [('Accensione-Cambio','RitardoMinimoCambio'),('Iniezione','TempiMappa0'),('Generale','OffsetDiff')]:
     if c.has_option(section,key):c[section][key]=str(int(c[section][key])+1)
    for f in schema['fields']:
     if f['section']=='MappaCoefficientiK'and f['key'].startswith('MappaK'):c[f['section']][f['key']]=str(int(c[f['section']][f['key']])+1)
   stem=f'{kind}-{choice}-{variant}';ini=a.output_dir/(stem+'.ini');trace=a.output_dir/(stem+'.json')
   with ini.open('w')as f:c.write(f)
   rid=resource(group,turbo);factory=a.resources_dir/f'resource-{rid}.ini';assert factory.is_file()
   cmd=[sys.executable,str(root/'research/trace_native_restore.py'),str(a.exe),str(ini),'--injector-resource',str(factory),'--factory-mask',str(mask),'--output',str(trace)]
   run=subprocess.run(cmd,capture_output=True,text=True);assert run.returncode==0,(stem,run.stderr[-5000:])
   raw=trace.read_bytes();j=json.loads(raw);assert j['factory_mask']==mask and all(x['reached_boundary']for x in j['phases'])
   old={x['section']+'.'+x['key']:x['value']for x in j['preset_before']};new={x['section']+'.'+x['key']:x['value']for x in j['preset_after']}
   changes={k:[old[k],v]for k,v in new.items()if k in old and old[k]!=v and k in parameter_keys}
   results.append(dict(kind=kind,choice=choice,variant=variant,mask=mask,resource=rid,trace_sha256=hashlib.sha256(raw).hexdigest(),input_sha256=hashlib.sha256(ini.read_bytes()).hexdigest(),resource_sha256=hashlib.sha256(factory.read_bytes()).hexdigest(),writes=j['writes'],changed_parameters=changes,touched_offsets=j['touched_offsets'],map_lookups=j['map_lookups']))
   print('Traced',stem,'changed',len(changes),'fields',flush=True)
report=dict(exe_sha256=hashlib.sha256(a.exe.read_bytes()).hexdigest(),dll_sha256=dll_sha,scope=__doc__,injector_code=42,harness_sha256=hashlib.sha256((root/'research/trace_native_restore.py').read_bytes()).hexdigest(),results=results)
(a.output_dir/'evidence.json').write_text(json.dumps(report,separators=(',',':'))+'\n')
