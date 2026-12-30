#!/usr/bin/env python3
"""Verify the low rail-pressure setter/getter and petrol timing headings.
Hash-checked synthetic ECU0x38 state only. All transport intercepted; no native
entrypoint, UI, import, OS or serial code executes. Unicorn2.1.4/Capstone5.0.9.
"""
import argparse,hashlib,json,struct
from pathlib import Path
from unicorn import Uc,UC_ARCH_X86,UC_MODE_32,UC_HOOK_CODE
from unicorn.x86_const import *
from capstone import Cs,CS_ARCH_X86,CS_MODE_32,CS_OP_IMM
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--output',type=Path,required=True);a=p.parse_args()
b=a.exe.read_bytes();sha=hashlib.sha256(b).hexdigest();assert sha=='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
pe=struct.unpack_from('<I',b,60)[0];opt=struct.unpack_from('<H',b,pe+20)[0];sections=[struct.unpack_from('<4I',b,pe+24+opt+i*40+8)for i in range(struct.unpack_from('<H',b,pe+6)[0])]
def code(start,end):
 for _,v,n,r in sections:
  if 0x400000+v<=start<end<=0x400000+v+n:return b[r+start-0x400000-v:r+end-0x400000-v]
 raise ValueError(hex(start))
u=Uc(UC_ARCH_X86,UC_MODE_32)
for start,size in [(0x400000,0x1200000),(0x3000000,0x100000),(0x4000000,0x100000)]:u.mem_map(start,size)
for _,v,n,r in sections:u.mem_write(0x400000+v,b[r:r+n])
obj=0x3000000;sp=0x4080000;stop=obj+0xf000;result=obj+0xd000;md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True;cache={};writes=[];stopped=False
pure={0x505dd0,0x501c64,0x502534,0x507108,0x4fbfe4,0x5052f0,0x5052a4,0xad711c}
def w(addr,n):u.mem_write(addr,struct.pack('<I',n&0xffffffff))
def r(addr):return struct.unpack('<I',u.mem_read(addr,4))[0]
for i in range(256):w(0xc2fccc+4*i,i)
w(0xc30608,obj);w(obj+0x2358,2560);w(obj+0x8c8,11);u.mem_write(obj+0x3d2,b'\1');u.mem_write(obj+0x20d4,bytes.fromhex('0038340b'));u.reg_write(UC_X86_REG_FPCW,0x1272)
def hook(u,addr,size,_):
 global stopped
 if addr==stop:stopped=True;u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic!='call':return
 assert ins.operands[0].type==CS_OP_IMM,(hex(addr),ins.op_str)
 target=ins.operands[0].imm
 if target in pure:return
 assert target==0x550b1c,(hex(addr),hex(target))
 esp=u.reg_read(UC_X86_REG_ESP);flags=u.reg_read(UC_X86_REG_EDX)
 writes.append(dict(record=flags&255,index=u.reg_read(UC_X86_REG_ECX),width=2 if flags&512 else 1,signed=bool(flags&1024),value=r(esp)))
 u.reg_write(UC_X86_REG_ESP,esp+4);u.reg_write(UC_X86_REG_EAX,1);u.reg_write(UC_X86_REG_EIP,addr+size)
u.hook_add(UC_HOOK_CODE,hook)
wrappers={0x505dd0:obj+0xe000,0x501c64:obj+0xe100}
for entry,address in wrappers.items():u.mem_write(address,b'\xe8'+struct.pack('<i',entry-(address+5))+b'\xdd\x1d'+struct.pack('<I',result)+b'\xc3')
def invoke(entry,index,value=None):
 global stopped
 stopped=False;writes.clear();w(sp,stop);w(obj+0x1418,128)
 if value is not None:u.mem_write(sp+4,struct.pack('<d',value))
 u.reg_write(UC_X86_REG_ESP,sp);u.reg_write(UC_X86_REG_EAX,obj);u.reg_write(UC_X86_REG_EDX,index)
 u.emu_start(wrappers.get(entry,entry),stop+1,count=100000);assert stopped
 return struct.unpack('<d',u.mem_read(result,8))[0]if entry in wrappers else r(obj+0x1e08+4*index)
cases=[];baseline=[400+i*30 for i in range(12)]
for flag1 in [9344,1152,1168]:
 for flag2 in [137,129]:
  w(obj+0x235c,flag1);w(obj+0x2360,flag2)
  for index in range(12):
   values=range(12001)if(flag1,flag2,index)==(1152,137,4)else[-1,0,1,99,100,499,500,501,999,1000,1001,1050,11999,12000,12001,13000]
   for mbar in values:
    for i,n in enumerate(baseline):w(obj+0x1e08+4*i,n)
    raw=invoke(0x505e0c,index,mbar/1000)
    primary=[v for v in writes if v['record']==189]
    assert primary==[dict(record=189,index=index,width=2,signed=False,value=raw)]and 0<=raw<=12000
    assert all(r(obj+0x1e08+4*i)==n for i,n in enumerate(baseline)if i!=index)
    actual=invoke(0x505dd0,index);assert actual==raw/1000
    cases.append([flag1,flag2,index,mbar,raw])
headings=[]
for i,n in enumerate([1,781,977,1172,1367,1758,2344,3125,3906,4687,5469,7031]):
 w(obj+0x868+4*i,n);headings.append([i,n,invoke(0x501c64,i)])
assert code(0x489c97,0x489c9b)==bytes.fromhex('85f6744f')
assert code(0x489de8,0x489ded)==bytes.fromhex('e81fc00700')
assert code(0x4897fe,0x489803)==bytes.fromhex('e861840700')
ranges={'setter':(0x505e0c,0x505eb9),'getter':(0x505dd0,0x505dfd),'timing_header':(0x501c64,0x501cc6),'grid_editor':(0x489c58,0x489e4d)}
a.output.write_text(json.dumps(dict(exe_sha256=sha,scope='Native indexed pressure setter/getter over all three MAP modes and both diagnosis states, plus timing headings. Serial intercepted, siblings preserved. Grid row/header and editor setter bindings checked; no native UI, OS, imports or serial. Does not validate product UI availability or firmware/vehicle behaviour.',record=189,axis_record=55,range_mbar=[0,12000],case_columns=['flag1','flag2','index','requested_mbar','stored_mbar'],cases=cases,heading_columns=['index','raw','ms'],headings=headings,routines={name:dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(code(start,end)).hexdigest())for name,(start,end)in ranges.items()}),separators=(',',':'))+'\n')
print('Verified',len(cases),'native low rail-pressure cases and12 timing headings')
