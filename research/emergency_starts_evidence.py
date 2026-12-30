#!/usr/bin/env python3
"""Execute the full used-start reset event with intercepted transport and UI.

No EXE entrypoint, OS, serial device or actual application runs. String/resource/
caption/exception scaffolding is modelled; the real enum78 getter/setter and its
integer conversion execute. The number supplied to caption formatting is checked,
not the text produced by the modelled formatter.
"""
import argparse, hashlib, json, struct
from pathlib import Path
from unicorn import Uc, UC_ARCH_X86, UC_MODE_32, UC_HOOK_CODE
from unicorn.x86_const import *
from capstone import Cs, CS_ARCH_X86, CS_MODE_32, CS_OP_IMM

p=argparse.ArgumentParser(description=__doc__)
p.add_argument('exe',type=Path);p.add_argument('--output',type=Path,required=True)
a=p.parse_args();b=a.exe.read_bytes();sha=hashlib.sha256(b).hexdigest()
assert sha=='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
pe=struct.unpack_from('<I',b,60)[0];optional=struct.unpack_from('<H',b,pe+20)[0]
sections=[struct.unpack_from('<4I',b,pe+24+optional+i*40+8)for i in range(struct.unpack_from('<H',b,pe+6)[0])]
u=Uc(UC_ARCH_X86,UC_MODE_32)
for start,size in [(0,4096),(0x400000,0x1200000),(0x3000000,0x100000),(0x4000000,0x100000)]:u.mem_map(start,size)
for _,v,n,r in sections:u.mem_write(0x400000+v,b[r:r+n])
obj=0x3000000;form=obj+0x10000;label=form+0x1000;string=form+0x2000;sp=0x4080000;stop=0x300f000
def w(addr,n):u.mem_write(addr,struct.pack('<I',n&0xffffffff))
def r(addr):return struct.unpack('<I',u.mem_read(addr,4))[0]
for i in range(256):w(0xc2fccc+4*i,i)
w(0xc2ee28,obj+0x14000);w(obj+0x14000,obj);w(form+0xc3c,label)
u.mem_write(obj+0x3d2,b'\1');u.mem_write(obj+0x20d4,bytes.fromhex('0038340b'))
u.reg_write(UC_X86_REG_FPCW,0x1272)
md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True;cache={};writes=[];reads=[];numbers=[];captions=[];stopped=False
pure={0x509760,0x507eac,0xad711c,0x5052f0,0x5052a4,0x4fbfe4}
def hook(vm,pc,size,_):
 global stopped,counter
 if pc==stop:stopped=True;vm.emu_stop();return
 ins=cache.get(pc)
 if ins is None:ins=next(md.disasm(bytes(vm.mem_read(pc,size)),pc));cache[pc]=ins
 if ins.mnemonic!='call':return
 assert ins.operands[0].type==CS_OP_IMM,(hex(pc),ins.op_str)
 target=ins.operands[0].imm
 if target in pure:return
 esp=vm.reg_read(UC_X86_REG_ESP)
 if target==0x550a1c:
  flags=vm.reg_read(UC_X86_REG_EDX);value=vm.reg_read(UC_X86_REG_ECX)
  writes.append([flags&255,2 if flags&512 else 1,value]);assert flags==78 and value==0
  if accepted:counter=0
  vm.reg_write(UC_X86_REG_EAX,int(accepted))
 elif target==0x550b1c:
  flags=vm.reg_read(UC_X86_REG_EDX);index=vm.reg_read(UC_X86_REG_ECX);value=r(esp)
  assert flags==53 and index==0
  writes.append([53,1,value]);vm.reg_write(UC_X86_REG_ESP,esp+4);vm.reg_write(UC_X86_REG_EAX,int(accepted))
 elif target==0x55086c:
  flags=vm.reg_read(UC_X86_REG_EDX);assert flags==78
  reads.append([flags,1,counter]);w(vm.reg_read(UC_X86_REG_ECX),counter)
  vm.reg_write(UC_X86_REG_EAX,1)
 elif target==0x5a4c74:
  numbers.append(vm.reg_read(UC_X86_REG_EAX));vm.reg_write(UC_X86_REG_EAX,string)
 elif target in [0xae11b4,0x4046e8]:
  w(r(esp),string);vm.reg_write(UC_X86_REG_EAX,string)
 elif target==0x732298:captions.append(vm.reg_read(UC_X86_REG_EAX));assert captions[-1]==label
 else:assert target in [0xadc010,0xae148c,0xae1438],(hex(pc),hex(target))
 vm.reg_write(UC_X86_REG_EIP,pc+size)
u.hook_add(UC_HOOK_CODE,hook)
cases=[]
for initial in range(256):
 for accepted in [False,True]:
  for official in [0,128,0x55,0xd5]:
   counter=initial;writes.clear();reads.clear();numbers.clear();captions.clear();stopped=False
   w(obj+0x1418,official);w(obj+0x2564,initial);w(sp,stop)
   vm=u;vm.reg_write(UC_X86_REG_ESP,sp);vm.reg_write(UC_X86_REG_EAX,form)
   vm.emu_start(0x47bef0,stop+1,count=100000);assert stopped
   expected=0 if accepted else initial
   expected_writes=[[78,1,0]]+([[53,1,official&~128]]if accepted and initial!=0 and official&128 else[])
   assert writes==expected_writes and reads==[[78,1,expected]] and numbers==[expected] and captions==[label]
   cases.append([initial,accepted,official,expected,writes.copy()])
def code(start,end):
 for _,v,n,r in sections:
  if 0x400000+v<=start<end<=0x400000+v+n:return b[r+start-0x400000-v:r+end-0x400000-v]
 raise ValueError(hex(start))
report=dict(exe_sha256=sha,scope=__doc__,columns=['initial_count','model_transport_accepts','metadata_byte','formatted_count','writes'],cases=cases,routines={name:dict(start=hex(lo),end=hex(hi),sha256=hashlib.sha256(code(lo,hi)).hexdigest())for name,lo,hi in [('complete_handler',0x47bef0,0x47bfd0),('getter_case',0x50883a,0x50886c),('setter_case',0x50a1b8,0x50a1d5)]})
a.output.write_text(json.dumps(report,indent=2)+'\n');print('Verified',len(cases),'complete reset events, including the native official-state dependency')
