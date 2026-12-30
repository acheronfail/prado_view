#!/usr/bin/env python3
"""Verify advanced eligibility and record194 capability bit mapping.
Hash-checked synthetic native objects. UI, OS, imports and all transport are
intercepted. This does not execute the newer component acquisition workflow or
establish a complete advanced lifecycle, firmware support or physical replies.
"""
import argparse,hashlib,json,struct
from pathlib import Path
from unicorn import Uc,UC_ARCH_X86,UC_MODE_32,UC_HOOK_CODE
from unicorn.x86_const import *
from capstone import Cs,CS_ARCH_X86,CS_MODE_32,CS_OP_IMM
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--output',type=Path,required=True);a=p.parse_args();b=a.exe.read_bytes();sha=hashlib.sha256(b).hexdigest();assert sha=='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
pe=struct.unpack_from('<I',b,60)[0];opt=struct.unpack_from('<H',b,pe+20)[0];ss=[struct.unpack_from('<4I',b,pe+24+opt+i*40+8)for i in range(struct.unpack_from('<H',b,pe+6)[0])];u=Uc(UC_ARCH_X86,UC_MODE_32)
for start,size in [(0,0x1000),(0x400000,0x1200000),(0x3000000,0x100000),(0x4000000,0x100000)]:u.mem_map(start,size)
for _,v,n,r in ss:u.mem_write(0x400000+v,b[r:r+n])
obj=0x3000000;ecu=obj+0x10000;sp=0x4080000;stop=obj+0xf000;cache={};events=[];phase='router';boundary=stop;stopped=False
md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True
r=lambda addr:struct.unpack('<I',u.mem_read(addr,4))[0]
def w(addr,value):u.mem_write(addr,struct.pack('<I',value&0xffffffff))
def code(start,end):return bytes(u.mem_read(start,end-start))
w(0xc2ee28,obj+0x8000);w(obj+0x8000,ecu);w(0xc30608,ecu);w(ecu+0x6c,obj+0x9000);w(obj+0x9040,obj+0xa000);w(obj+0xa000,obj+0xb000)
w(0xc2eee8,obj+0xc000);w(obj+0xc000,obj+0xd000);w(0xc2ee1c,obj+0xe000);w(obj+0xe000,0)
for offset in [0x570,0x4bc,0x49c]:w(obj+offset,obj+0x20000+offset);w(obj+0x20000+offset,obj+0xb000)
for i in range(256):w(0xc2fccc+4*i,i)
u.mem_write(ecu+0x3d2,b'\1');u.mem_write(ecu+0x20d4,bytes.fromhex('0038340b'));w(ecu+0x235c,9344);w(ecu+0x2360,137);u.reg_write(UC_X86_REG_FPCW,0x1272)
phase='eligibility';status=0;connected=True;boundary=stop
# Confirm native194 mapping to an array of30 byte values cached as dwords.
assert code(0x5108ce,0x5108da)==bytes.fromhex('81c1c823000081ca00e10100')
def hook(u,addr,size,_):
 global stopped
 if addr==boundary:stopped=True;u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic!='call':return
 assert phase=='eligibility'
 if addr==0x54e286:u.reg_write(UC_X86_REG_EAX,int(connected))
 elif addr==0x54e2c6:u.reg_write(UC_X86_REG_EAX,status)
 else:
  assert ins.operands[0].type==CS_OP_IMM and ins.operands[0].imm==0x55086c,(hex(addr),ins.op_str)
  assert u.reg_read(UC_X86_REG_EDX)==0xa1d9;events.append('read217')
 u.reg_write(UC_X86_REG_EIP,addr+size)
u.hook_add(UC_HOOK_CODE,hook)
def run(entry):
 global stopped
 stopped=False;events.clear();w(sp,stop);w(sp+4,ecu);u.reg_write(UC_X86_REG_ESP,sp);u.emu_start(entry,stop+1,count=10000);assert stopped;return u.reg_read(UC_X86_REG_EAX)
eligibility=[]
for connected in [False,True]:
 for model in [0x38,0x4f]:
  for status in [0,1,4]:
   for stale in [0,1,255]:
    u.mem_write(ecu+0x20d5,bytes([model]));w(ecu+0x2780,stale);actual=bool(run(0x54e274));expected=not(status&4)if connected else model==0x4f
    assert actual==expected and events==(['read217']if connected else[])and r(ecu+0x2780)==stale
    eligibility.append([connected,model,status,stale,actual])
phase='capability';capabilities=[]
for available in [False,True]:
 for value in range(256):
  for i in range(30):w(ecu+0x23c8+4*i,value if i==9 else 0)
  u.mem_write(ecu+0x2440,bytes([int(available)]));actual=bool(run(0x507abc));assert actual==(available and bool(value&8));capabilities.append([available,value,actual])
report=dict(exe_sha256=sha,scope='Synthetic native eligibility54e274 and reset-style predicate507abc. Read217/status and transport predicate intercepted; no UI/OS/serial/entrypoint. Static194 cache binding verified. Unavailable status mask4 suppresses advanced eligibility even with stale active cache. Other status bits are not an affirmative success guarantee for GasScope.',capability_record=194,capability_length=30,capability_byte=9,capability_mask=8,eligibility_columns=['connected','model','status_flags','stale_mode','native_eligible'],eligibility=eligibility,capability_columns=['available','byte9','native_reset_style'],capabilities=capabilities,routines={name:dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(code(start,end)).hexdigest())for name,(start,end)in {'eligibility':(0x54e274,0x54e2da),'reset_style':(0x507abc,0x507ade),'capability194_binding':(0x5108c5,0x5108e2)}.items()})
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print('Verified',len(eligibility),'eligibility and',len(capabilities),'capability mapping cases')
