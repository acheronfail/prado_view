#!/usr/bin/env python3
"""Verify injector-heating flags, temperature conversion and capability gates.
Hash-checked isolated native code, synthetic inputs, intercepted serial writes.
No entrypoint, GUI, import, OS or actual serial operation can execute.
"""
import argparse,hashlib,json,struct
from pathlib import Path
from extract_dfm import extract
from unicorn import Uc,UC_ARCH_X86,UC_MODE_32,UC_HOOK_CODE
from unicorn.x86_const import *
from capstone import Cs,CS_ARCH_X86,CS_MODE_32,CS_OP_IMM
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--output',type=Path,required=True);a=p.parse_args()
b=a.exe.read_bytes();sha=hashlib.sha256(b).hexdigest();assert sha=='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
pe=struct.unpack_from('<I',b,60)[0];opt=struct.unpack_from('<H',b,pe+20)[0]
sections=[struct.unpack_from('<4I',b,pe+24+opt+i*40+8)for i in range(struct.unpack_from('<H',b,pe+6)[0])]
def walk(node):
 yield node
 for child in node.get('children',[]):yield from walk(child)
form=next(f for f in extract(a.exe)['forms']if f['class']=='TFormConfig')

u=Uc(UC_ARCH_X86,UC_MODE_32)
for start,size in [(0x400000,0x1200000),(0x3000000,0x100000),(0x4000000,0x100000)]:u.mem_map(start,size)
for _,v,n,r in sections:u.mem_write(0x400000+v,b[r:r+n])
obj=0x3000000;sp=0x4080000;stop=0x300f000;tramp=0x300e000
md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True;cache={};writes=[];stopped=False;boundary=stop;selected=[];display_values={}
pure={0x453868,0x507810,0x4fbfe4,0x5052f0,0x5052a4,0x4f65c0,0x4f6454,0xad711c,0x507eac,0x500f08,0x507b4c,0x500cb0,0x507978,0x500058,0x4ffd10,0x50a990,0x50905c,0x509760,0x507108}
def w(addr,v):u.mem_write(addr,struct.pack('<I',v&0xffffffff))
def hook(u,addr,size,_):
 global stopped
 if addr in [stop,boundary]:stopped=True;u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic!='call':return
 if addr in [0x45c6d3,0x45c706,0x45c718,0x45c756,0x45c78a,0x45c79c]:
  assert u.reg_read(UC_X86_REG_EDX)&255==1;selected.append(u.reg_read(UC_X86_REG_EAX));u.reg_write(UC_X86_REG_EIP,addr+size);return
 if addr==0x479dcf:u.reg_write(UC_X86_REG_EAX,int(enabled));u.reg_write(UC_X86_REG_EIP,addr+size);return
 if addr in [0x4538ab,0x4538c9,0x4538e7,0x453905,0x453923,0x453941]:u.reg_write(UC_X86_REG_EIP,addr+size);return
 assert ins.operands[0].type==CS_OP_IMM,(hex(addr),ins.op_str)
 target=ins.operands[0].imm
 if target==0x8c1a5c:u.reg_write(UC_X86_REG_EAX,display_values[u.reg_read(UC_X86_REG_EAX)]);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target==0x56eaa4:u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target in [0x732148,0x8c2714]:visibility[u.reg_read(UC_X86_REG_EAX)]=bool(u.reg_read(UC_X86_REG_EDX)&255);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target in [0xadc010,0x8dacf4]:u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target in pure or target==0x507e88:return
 assert target in [0x550a1c,0x550b1c,0x550a9c],(hex(addr),hex(target))
 esp=u.reg_read(UC_X86_REG_ESP);flags=u.reg_read(UC_X86_REG_EDX)
 value=(list(struct.unpack('<2I',u.mem_read(u.reg_read(UC_X86_REG_ECX),8))) if target==0x550a9c else u.reg_read(UC_X86_REG_ECX)if target==0x550a1c else struct.unpack('<I',u.mem_read(esp,4))[0])
 writes.append({'record':flags&255,'width':2 if flags&512 else 1,'value':value,**({'index':u.reg_read(UC_X86_REG_ECX)}if target==0x550b1c else {})})
 if target==0x550b1c:u.reg_write(UC_X86_REG_ESP,esp+4)
 u.reg_write(UC_X86_REG_EAX,1);u.reg_write(UC_X86_REG_EIP,addr+size)
u.hook_add(UC_HOOK_CODE,hook)
u.reg_write(UC_X86_REG_FPCW,0x1272)
u.mem_write(obj+0x3d2,b'\1');u.mem_write(obj+0x20d4,bytes.fromhex('0038340b'));w(obj+0x2358,2560);w(obj+0x235c,0x2480);w(obj+0x2360,0x89)
for i in range(256):w(0xc2fccc+4*i,i)


w(0xc30608,obj);w(0xc2ee28,obj+0x13000);w(obj+0x13000,obj)
form_addr=obj+0x10000;widget=obj+0x11000;visibility={}
for off in [0xbf4,0x1134,0x1124,0x1130,0x1128,0x112c,0xbd4,0xdbc,0x1074,0x1078,0x1088,0x1080,0x1084,0x107c]:w(form_addr+off,widget+off)
def r(addr):return struct.unpack('<I',u.mem_read(addr,4))[0]
def run(entry,args=b'',eax=0,edx=0,ecx=0,end=stop,ebx=0):
 global stopped,boundary
 boundary=end;stopped=False;writes.clear();w(sp,stop);u.mem_write(sp+4,args)
 for reg,value in [(UC_X86_REG_ESP,sp),(UC_X86_REG_EAX,eax),(UC_X86_REG_EDX,edx),(UC_X86_REG_ECX,ecx),(UC_X86_REG_EBX,ebx)]:u.reg_write(reg,value)
 u.emu_start(entry,stop+1,count=100000);assert stopped
cases=[]
for f1 in [9344,1152,1168,9856,1664,1680]:
 for f2 in [1,9,129,137,257,265,385,393]:
  for f3 in [0,64,0xa5a5,0xffff]:
   for f4 in [0,65535]:
    for enabled in [False,True]:
     w(obj+0x235c,f1);w(obj+0x2360,f2);w(obj+0x2364,f3);w(obj+0x2368,f4);w(obj+0x1418,128)
     canaries=list(range(111,122))
     for i,n in enumerate(canaries):w(obj+0x2488+i*4,n)
     run(0x479dbc,eax=form_addr,edx=widget)
     expected=f3|64 if enabled else f3&~64
     assert r(obj+0x2364)==expected and r(obj+0x2368)==f4 and r(obj+0x235c)==f1 and r(obj+0x2360)==f2
     assert [r(obj+0x2488+i*4)for i in range(11)]==canaries
     assert [v for v in writes if v['record']!=53]==[dict(record=192,width=2,value=[expected,f4])]
     cases.append([f1,f2,f3,f4,enabled,expected])
# Initialisation refresh must not write.
u.mem_write(form_addr+0x1190,b'\1');run(0x479dbc,eax=form_addr,edx=widget);assert not writes;u.mem_write(form_addr+0x1190,b'\0')
capabilities=[]
for available in [False,True]:
 for byte in [0,1,2,128,255]:
  u.mem_write(obj+0x2440,bytes([int(available)]));w(obj+0x23e0,byte)
  run(0x507810,struct.pack('<I',obj));actual=bool(u.reg_read(UC_X86_REG_EAX));assert actual==(available and bool(byte&1));capabilities.append([available,byte,actual])
valves=[]
for value in [0,1,4,255]:
 u.mem_write(0xc305f0,bytes([value]));visibility.clear();run(0x4530b0,ebx=form_addr,end=0x453190)
 assert visibility[widget+0xbf4]==bool(value&4);valves.append([value,visibility[widget+0xbf4]])
# Native indexed231/0 uses the selected gas curve, not the reducer curve.
get=tramp;result=tramp+1024
program=b'\x6a\x00\x68'+struct.pack('<I',231)+b'\x68'+struct.pack('<I',obj)
program+=b'\xe8'+struct.pack('<i',0x50905c-(get+len(program)+5))+bytes.fromhex('83c40cdd1d')+struct.pack('<I',result)+b'\xc3';u.mem_write(get,program)
curves=json.loads((Path(__file__).resolve().parents[1]/'internal/temperature/sensor_curves.json').read_text());conversions=[]
for gas,name in enumerate(['default','gas1','gas2']):
 curve=curves['curves'][name];w(obj+0x20e8,gas<<5);w(0xc30620,len(curve['adc']));w(0xc30624,curve['base_c']);w(0xc30628,curve['step_c'])
 for i,value in enumerate(curve['adc']):w(0xb8f308+i*4,value)
 forward=[];inverse=[]
 for raw in range(256):
  w(obj+0x24a4,raw);run(get);actual=struct.unpack('<d',u.mem_read(result,8))[0];forward.append([raw,actual])
 for temp in range(-20,81):
  for i,n in enumerate([111,222,33,44]):w(obj+0x24a4+4*i,n)
  w(obj+0x1418,128);run(0x50a990,struct.pack('<IIId',obj,231,0,temp));raw=r(obj+0x24a4)
  assert [r(obj+0x24a4+4*i)for i in [1,2,3]]==[222,33,44]
  assert [v for v in writes if v['record']==231]==[dict(record=231,width=1,value=raw,index=0)]
  run(get);actual=struct.unpack('<d',u.mem_read(result,8))[0];inverse.append([temp,raw,actual])
 conversions.append(dict(gas=gas,forward=forward,inverse=inverse))
def code(start,end):
 for _,v,n,r0 in sections:
  if 0x400000+v<=start<end<=0x400000+v+n:return b[r0+start-0x400000-v:r0+end-0x400000-v]
 raise ValueError(hex(start))
assert code(0x43465d,0x43466d)==bytes.fromhex('8b8abc0d0000c78104030000e7000000')
report=dict(exe_sha256=sha,scope='Complete native checkbox479dbc through native flag setter/getter and453868 refresh; checkbox/widget/synchronisation calls modelled. All transports intercepted, no application/OS/serial. Native heating capability and fitted-model valve visibility gate; complete gas-curve forward domain and requested inverse values. Runtime brand-dependent input bounds are identified, not inferred from DFM.',toggle_case_columns=['flag1','flag2','flag3','flag4','enabled','result_flag3'],toggle_cases=cases,capability_columns=['available194','byte6','heating_allowed'],capabilities=capabilities,valve_gate_columns=['byte16','preactivation_visible_model38'],valve_gate=valves,heating_mask=64,temperature=dict(record=231,index=0,count=4,gas_profiles=conversions),bounds=dict(legacy_minimum_by_product=[0,-20],legacy_maximum=50,advanced_minimum=-20,advanced_maximum=80,product_route_resolved=False),routines={name:dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(code(start,end)).hexdigest())for name,(start,end)in {'checkbox':(0x479dbc,0x479e33),'refresh':(0x453868,0x45394b),'sync_without_events':(0x56eaa4,0x56eaf4),'heating_capability':(0x507810,0x507834),'valve_gate':(0x4530b0,0x453190),'temperature_binding':(0x43465d,0x43466d),'runtime_legacy_bounds':(0x435d14,0x435de4),'advanced_panel_gate':(0x437a8f,0x437aa7)}.items()})
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print('Verified',len(cases),'heating toggles,10 capability cases,4 valve gates and',3*(256+101),'temperature conversions')
