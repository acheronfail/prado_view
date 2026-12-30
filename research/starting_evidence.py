#!/usr/bin/env python3
"""Verify ordinary start-on-gas routing and emergency-start allowance.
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
pure={0x503a10,0x5039f8,0x50799c,0x4fbfe4,0x5052f0,0x5052a4,0x4f65c0,0x4f6454,0xad711c,0x507eac,0x500f08,0x507b4c,0x500cb0,0x507978,0x500058,0x4ffd10,0x50a990,0x50905c,0x509760,0x507108}
def w(addr,v):u.mem_write(addr,struct.pack('<I',v&0xffffffff))
def hook(u,addr,size,_):
 global stopped
 if addr in [stop,boundary]:stopped=True;u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic!='call':return
 if addr in [0x45c6d3,0x45c706,0x45c718,0x45c756,0x45c78a,0x45c79c]:
  assert u.reg_read(UC_X86_REG_EDX)&255==1;selected.append(u.reg_read(UC_X86_REG_EAX));u.reg_write(UC_X86_REG_EIP,addr+size);return
 if addr in [0x450fd3,0x450fe6]:u.reg_write(UC_X86_REG_EAX,mode);u.reg_write(UC_X86_REG_EIP,addr+size);return
 assert ins.operands[0].type==CS_OP_IMM,(hex(addr),ins.op_str)
 target=ins.operands[0].imm
 if target==0x8c1a5c:u.reg_write(UC_X86_REG_EAX,requested);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target==0x8c1a78:shown.append(u.reg_read(UC_X86_REG_EDX));u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target==0x758824:u.reg_write(UC_X86_REG_EAX,0);u.reg_write(UC_X86_REG_EIP,addr+size);return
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
form_addr=obj+0x10000;widget=obj+0x11000;key=obj+0x12000;shown=[]
w(form_addr+0x10a8,widget);w(form_addr+0x45c,widget);u.mem_write(key,b'\r\0')
def r(addr):return struct.unpack('<I',u.mem_read(addr,4))[0]
def run(entry,args=b'',eax=0,edx=0,ecx=0,end=stop):
 global stopped,boundary
 boundary=end;stopped=False;writes.clear();shown.clear();w(sp,stop);u.mem_write(sp+4,args)
 for reg,value in [(UC_X86_REG_ESP,sp),(UC_X86_REG_EAX,eax),(UC_X86_REG_EDX,edx),(UC_X86_REG_ECX,ecx)]:u.reg_write(reg,value)
 u.emu_start(entry,stop+1,count=100000);assert stopped
profiles=[];representative=None;modes=[]
for f1 in [9344,1152,1168,9856,1664,1680]:
 for f2 in [1,9,129,137,257,265,385,393]:
  counts=[]
  for requested in range(256):
   first=f1|((requested%4)*0x800);w(obj+0x235c,first);w(obj+0x2360,f2);w(obj+0x1418,128);w(obj+0x2470,requested^255)
   run(0x47b45c,eax=form_addr,edx=widget,ecx=key)
   assert shown==[requested] and r(obj+0x235c)==first and r(obj+0x2360)==f2
   primary=[v for v in writes if v['record']!=53];assert primary==[dict(record=213,width=1,value=requested)]
   assert [v for v in writes if v['record']==53]==[dict(record=53,width=1,value=0,index=0)]
   counts.append([requested,shown[0]])
  if representative is None:representative=counts
  assert counts==representative
  profiles.append(dict(flag1=f1,flag2=f2,count_cases=256,cases_sha256=hashlib.sha256(json.dumps(counts,separators=(',',':')).encode()).hexdigest()))
  for initial in [0,1500,1501,65534,65535]:
   for previous in [0,1700,1701]:
    for mode in range(3):
     w(obj+0x235c,f1);w(obj+0x2360,f2);w(obj+0x1418,128);w(obj+0x2524,initial);w(obj+0x5b0,previous)
     run(0x450f90,eax=form_addr,edx=widget,ecx=key,end=0x451072)
     speed=0 if mode==2 else ((previous or initial or 1600)&~1)|mode
     assert r(obj+0x2524)==speed and r(obj+0x5b0)==(initial if mode==2 else 0)
     assert [v for v in writes if v['record']==16]==[dict(record=16,width=2,value=speed)]
     assert [v for v in writes if v['record']==3]==[dict(record=3,width=2,value=[f1,f2])]
     assert all(v['record']in[16,3,53]for v in writes)
     assert r(obj+0x235c)==f1 and r(obj+0x2360)==f2
     run(0x5039f8,eax=obj);assert u.reg_read(UC_X86_REG_EAX)==(2 if speed==0 else speed&1)
     modes.append([f1,f2,initial,previous,mode,speed,r(obj+0x5b0)])
# Capability predicate: available194 byte8 mask1.
capabilities=[]
for available in [False,True]:
 for value in [0,1,2,128,255]:
  u.mem_write(obj+0x2440,bytes([int(available)]));w(obj+0x23e8,value)
  run(0x50799c,struct.pack('<I',obj));actual=bool(u.reg_read(UC_X86_REG_EAX));assert actual==(available and bool(value&1));capabilities.append([available,value,actual])
# Priming is bound to110 but displayed only when enum0 is true; the ordinary
# mode0/1/2 path explicitly clears that separate special flag.
special=[]
for enabled in [False,True]:
 w(obj+0x235c,9344);w(obj+0x2360,137);w(obj+0x1418,128)
 run(0x500058,eax=obj,edx=0,ecx=int(enabled));after=[r(obj+0x235c),r(obj+0x2360)];assert after==[9344|(256 if enabled else 0),137]
 run(0x4ffd10,eax=obj,edx=0);assert bool(u.reg_read(UC_X86_REG_EAX))==enabled;special.append([enabled,after])
# Non-Enter must remain inert.
u.mem_write(key,b'\0\0');requested=123;run(0x47b45c,eax=form_addr,edx=widget,ecx=key);assert not writes and not shown

def code(start,end):
 for _,v,n,r0 in sections:
  if 0x400000+v<=start<end<=0x400000+v+n:return b[r0+start-0x400000-v:r0+end-0x400000-v]
 raise ValueError(hex(start))
assert code(0x43453d,0x43454d)==bytes.fromhex('8b8aa8040000c781040300006e000000')
controls={name:next(n['properties']for n in walk(form)if n['name']==name)for name in ['ComboCambio','EditPartenzeEmergenza','EditCicchetto']}
assert controls['ComboCambio']['Items.Strings']==['In accelerazione','In decelerazione','Partenza a gas'] and controls['EditPartenzeEmergenza']['MaxValue']==255
lang=json.JSONDecoder().raw_decode(b[b.index(b'{\r\n    "LBL"'):].decode('utf8',errors='replace'))[0]['LBL'];assert lang[760]['id']=='LABELPARTENZEINEMERGENZA'
report=dict(exe_sha256=sha,scope='Complete primary emergency-count Enter handler; ordinary ComboCambio Enter write path stopped before UI refresh, with numeric/combo boundaries modelled. Native scalar/count and changeover helpers, mode getter and capability predicate execute; every transport intercepted. No application, OS or serial operations. Special priming flag is classified, not enabled in production.',emergency=dict(record=213,field='Accensione-Cambio.Prt0024',minimum=0,maximum=255,translation={k:lang[760][k]for k in ['id','eng','ita']},case_columns=['requested','native_display'],cases=representative,profiles=profiles,total_cases=48*256),changeover=dict(record=16,default_rpm=1600,case_columns=['flag1','flag2','initial_speed','cached_previous_speed','mode','stored_speed','cached_after'],representative_cases=[row for row in modes if row[:2]==[9344,137]],total_cases=len(modes),cases_sha256=hashlib.sha256(json.dumps(modes,separators=(',',':')).encode()).hexdigest()),capability_columns=['available194','byte8','can_edit_count'],capabilities=capabilities,priming=dict(record=110,special_flag1_mask=256,flag_cases=special,available_in_ordinary_modes=False),routines={name:dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(code(start,end)).hexdigest())for name,(start,end)in {'primary_emergency_enter':(0x47b45c,0x47b4c0),'ordinary_combo_write':(0x450f90,0x451006),'mode_helper':(0x503a10,0x503b3a),'mode_getter':(0x5039f8,0x503a10),'priming_binding':(0x43453d,0x43454d),'priming_gate':(0x451324,0x451370),'emergency_gate':(0x50799c,0x5079c0)}.items()})
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print('Verified12288 emergency count edits,',len(modes),'ordinary mode writes and10 capability cases')
