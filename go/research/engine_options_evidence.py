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
for start,size in [(0,0x1000),(0x400000,0x1200000),(0x3000000,0x100000),(0x4000000,0x100000)]:u.mem_map(start,size)
for _,v,n,r in sections:u.mem_write(0x400000+v,b[r:r+n])
obj=0x3000000;sp=0x4080000;stop=0x300f000;tramp=0x300e000
md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True;cache={};writes=[];stopped=False;boundary=stop;selected=[];display_values={}
pure={0x50790c,0x453868,0x507810,0x4fbfe4,0x5052f0,0x5052a4,0x4f65c0,0x4f6454,0xad711c,0x507eac,0x500f08,0x507b4c,0x500cb0,0x507978,0x500058,0x4ffd10,0x50a990,0x50905c,0x509760,0x507108}
def w(addr,v):u.mem_write(addr,struct.pack('<I',v&0xffffffff))
def hook(u,addr,size,_):
 global stopped
 if addr in [stop,boundary]:stopped=True;u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic!='call':return
 if addr in [0x45c6d3,0x45c706,0x45c718,0x45c756,0x45c78a,0x45c79c]:
  assert u.reg_read(UC_X86_REG_EDX)&255==1;selected.append(u.reg_read(UC_X86_REG_EAX));u.reg_write(UC_X86_REG_EIP,addr+size);return
 if addr in [0x479a4d,0x479a6e,0x479c84,0x479c4f]:u.reg_write(UC_X86_REG_EAX,int(enabled));u.reg_write(UC_X86_REG_EIP,addr+size);return
 if addr==0x479c64:
  assert u.reg_read(UC_X86_REG_EDX)==int(not enabled);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if addr in [0x4538ab,0x4538c9,0x4538e7,0x453905,0x453923,0x453941]:u.reg_write(UC_X86_REG_EIP,addr+size);return
 assert ins.operands[0].type==CS_OP_IMM,(hex(addr),ins.op_str)
 target=ins.operands[0].imm
 if target==0x4046e8:
  # Resource lookup returns null text; caller owns both pushed stack slots.
  u.reg_write(UC_X86_REG_EAX,0);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target==0x732244:u.reg_write(UC_X86_REG_EAX,0);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target==0xae1edd:u.reg_write(UC_X86_REG_EAX,reply);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target==0xae1438:u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target==0x4fd5ac:finalisations.append(True);u.reg_write(UC_X86_REG_EIP,addr+size);return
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
for off in [0x8bc,0x8c0,0xbf4,0x1134,0x1124,0x1130,0x1128,0x112c,0xbd4,0xdbc,0x1074,0x1078,0x1088,0x1080,0x1084,0x107c]:w(form_addr+off,widget+off)
def r(addr):return struct.unpack('<I',u.mem_read(addr,4))[0]
def run(entry,args=b'',eax=0,edx=0,ecx=0,end=stop,ebx=0):
 global stopped,boundary
 boundary=end;stopped=False;writes.clear();w(sp,stop);u.mem_write(sp+4,args)
 for reg,value in [(UC_X86_REG_ESP,sp),(UC_X86_REG_EAX,eax),(UC_X86_REG_EDX,edx),(UC_X86_REG_ECX,ecx),(UC_X86_REG_EBX,ebx)]:u.reg_write(reg,value)
 u.emu_start(entry,stop+1,count=100000);assert stopped
cases=[];finalisations=[];reply=6
for name,entry,mask in [('valvetronik',0x479a24,4),('multiair',0x479bac,8)]:
 for f3 in [0,4,8,12,64,0xa5a5,0xffff]:
  for f4 in [0,65535]:
   for enabled in [False,True]:
    for reply in ([6]if name=='valvetronik'else[6,7]):
     w(obj+0x2364,f3);w(obj+0x2368,f4);w(obj+0x1418,128);finalisations.clear()
     run(entry,eax=form_addr)
     accepted=reply!=7 or name=='valvetronik'
     expected=(f3|mask if enabled else f3&~mask)if accepted else f3
     assert r(obj+0x2364)==expected and r(obj+0x2368)==f4
     changes=[v for v in writes if v['record']!=53]
     assert changes==([dict(record=192,width=2,value=[expected,f4])]if accepted else[])
     assert bool(finalisations)==(name=='multiair'and accepted)
     cases.append([name,f3,f4,enabled,reply,expected,accepted])
 # The native init guard prevents writes and finalisation.
 u.mem_write(form_addr+0x1190,b'\1');finalisations.clear();run(entry,eax=form_addr);assert not writes and not finalisations;u.mem_write(form_addr+0x1190,b'\0')
capabilities=[]
for available in [False,True]:
 for value in [0,1,64,128,255]:
  u.mem_write(obj+0x2440,bytes([int(available)]));w(obj+0x23e0,value)
  run(0x50790c,struct.pack('<I',obj));actual=bool(u.reg_read(UC_X86_REG_EAX));assert actual==(available and bool(value&128));capabilities.append([available,value,actual])
def code(start,end):
 for _,v,n,r0 in sections:
  if 0x400000+v<=start<end<=0x400000+v+n:return b[r0+start-0x400000-v:r0+end-0x400000-v]
 raise ValueError(hex(start))
report=dict(exe_sha256=sha,scope='Complete native Valvetronik and MultiAir handlers with synthetic UI/resource/dialog calls. Native flag setter executes; all transport is intercepted. MultiAir finalisation4fd5ac is a recorded boundary, not executed. Both accepted/rejected dialog outcomes and init guards verified. No ECU/OS/application entrypoint.',case_columns=['option','flag3','flag4','enabled','dialog_reply','result_flag3','accepted'],cases=cases,capability_columns=['available194','byte6','options_allowed'],capabilities=capabilities,masks=dict(valvetronik=4,multiair=8),routines={name:dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(code(start,end)).hexdigest())for name,(start,end)in {'valvetronik':(0x479a24,0x479ae7),'multiair':(0x479bac,0x479cbd),'capability':(0x50790c,0x50792e),'ui_enable':(0x44f3a2,0x44f41b),'ui_getters':(0x44f45b,0x44f4b5),'finalisation':(0x4fd5ac,0x4fd657)}.items()})
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print('Verified',len(cases),'native engine-option cases and',len(capabilities),'capability cases')
