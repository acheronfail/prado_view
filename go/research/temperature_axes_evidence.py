#!/usr/bin/env python3
"""Verify native temperature-axis setters and both grid neighbour guards.
Synthetic ordinary ECU0x38 profiles only. No entrypoint, UI, import, OS or serial
code executes. Every transport call is intercepted and grid execution stops
before refresh/selection UI. Requires Unicorn2.1.4 and Capstone5.0.9.
"""
import argparse,hashlib,json,struct
from pathlib import Path
from unicorn import Uc,UC_ARCH_X86,UC_MODE_32,UC_HOOK_CODE
from unicorn.x86_const import *
from capstone import Cs,CS_ARCH_X86,CS_MODE_32,CS_OP_IMM
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--output',type=Path,required=True);a=p.parse_args()
b=a.exe.read_bytes();sha=hashlib.sha256(b).hexdigest();assert sha=='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
pe=struct.unpack_from('<I',b,60)[0];opt=struct.unpack_from('<H',b,pe+20)[0]
sections=[struct.unpack_from('<4I',b,pe+24+opt+i*40+8)for i in range(struct.unpack_from('<H',b,pe+6)[0])]
def code(start,end):
 for _,v,n,r in sections:
  if 0x400000+v<=start<end<=0x400000+v+n:return b[r+start-0x400000-v:r+end-0x400000-v]
 raise ValueError(hex(start))
u=Uc(UC_ARCH_X86,UC_MODE_32)
for start,size in [(0x400000,0x1200000),(0x3000000,0x100000),(0x4000000,0x100000)]:u.mem_map(start,size)
for _,v,n,r in sections:u.mem_write(0x400000+v,b[r:r+n])
obj=0x3000000;sp=0x4080000;stop=0x300f000;md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True;cache={};writes=[];stopped=False
pure={0xad711c,0x4fbfe4,0x5052f0,0x5052a4,0x4f61f8,0x4f6454,0x4f6364,0x4f65c0,0x505ff8,0x5060ec,0x50603c,0x506130}
def w(addr,n):u.mem_write(addr,struct.pack('<I',n&0xffffffff))
def r(addr):return struct.unpack('<I',u.mem_read(addr,4))[0]
for i in range(256):w(0xc2fccc+i*4,i)
w(0xc2ee28,obj+0x8000);w(obj+0x8000,obj);u.mem_write(obj+0x3d2,b'\1');u.mem_write(obj+0x20d4,bytes.fromhex('0038340b'));w(obj+0x2358,2560);w(obj+0x235c,0x2480);w(obj+0x2360,0x89)
u.reg_write(UC_X86_REG_FPCW,0x1272)
ends={stop,0x4582cf,0x458b57,0x458300,0x458b88}
def hook(u,addr,size,_):
 global stopped
 if addr in ends:stopped=True;u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic!='call':return
 assert ins.operands[0].type==CS_OP_IMM,(hex(addr),ins.op_str)
 target=ins.operands[0].imm
 if target in pure:return
 assert target==0x550b1c,(hex(addr),hex(target))
 esp=u.reg_read(UC_X86_REG_ESP);flags=u.reg_read(UC_X86_REG_EDX)
 writes.append(dict(record=flags&255,index=u.reg_read(UC_X86_REG_ECX),width=2 if flags&512 else 1,value=r(esp)))
 u.reg_write(UC_X86_REG_ESP,esp+4);u.reg_write(UC_X86_REG_EAX,1);u.reg_write(UC_X86_REG_EIP,addr+size)
u.hook_add(UC_HOOK_CODE,hook)
def run(entry):
 global stopped
 stopped=False;writes.clear();w(obj+0x1418,128);u.emu_start(entry,0xffffffff,count=100000);assert stopped

def call(entry,index,value=0):
 w(sp,stop);u.reg_write(UC_X86_REG_ESP,sp);u.reg_write(UC_X86_REG_EAX,obj);u.reg_write(UC_X86_REG_EDX,index);u.reg_write(UC_X86_REG_ECX,value);run(entry)
 n=u.reg_read(UC_X86_REG_EAX);return n if n<0x80000000 else n-0x100000000
curves=json.loads((Path(__file__).resolve().parents[1]/'internal/temperature/sensor_curves.json').read_text());assert curves['exe_sha256']==sha
profiles=[];axis=[0,38,50,67,88,100,113,127,141,255];coeff=[89,92,95,98,101,104,107,110,113]
for reducer in range(7):
 for gas in range(3):
  selector=reducer|(gas<<5);w(obj+0x20e8,selector)
  for array,count,base,step,name in [(0xb8f240,0xc3060c,0xc30610,0xc30614,['default','reducer1','reducer2_38','reducer3','reducer4','reducer5','reducer6'][reducer]),(0xb8f308,0xc30620,0xc30624,0xc30628,['default','gas1','gas2'][gas])]:
   c=curves['curves'][name];w(count,len(c['adc']));w(base,c['base_c']);w(step,c['step_c'])
   for i,v in enumerate(c['adc']):w(array+i*4,v)
  for kind,getter,setter,at,cat,record,guard,over in [('gas_temperature',0x505ff8,0x50603c,0x1638,0x1660,92,0x45820e,0x4580e3),('reducer_temperature',0x5060ec,0x506130,0x1684,0x16ac,42,0x458a96,0x45896b)]:
   samples=[]
   for requested in range(-80,201):
    call(setter,1,requested);raw=r(obj+at+4);assert raw<=255
    assert [v for v in writes if v['record']==record]==[dict(record=record,index=1,width=1,value=raw)]
    display=call(getter,1);samples.append([requested,raw,display])
   for i,n in enumerate(axis):w(obj+at+4*i,n)
   headings=[call(getter,i)for i in range(1,9)]
   assert all(headings[i]>headings[i+1]for i in range(7))
   cases=[]
   for index in range(1,9):
    neighbours=[headings[i-1]for i in [index-1,index+1]if 1<=i<=8]
    requests=sorted({-80,-40,0,40,80,120,160,200,headings[index-1]-1,headings[index-1],headings[index-1]+1,*[n+d for n in neighbours for d in [-1,0,1]]})
    for requested in requests:
     for i,n in enumerate(axis):w(obj+at+4*i,n)
     for i,n in enumerate(coeff):w(obj+cat+4*i,n)
     u.reg_write(UC_X86_REG_ESP,sp);u.reg_write(UC_X86_REG_ESI,requested&0xffffffff);u.reg_write(UC_X86_REG_EDI,0);u.reg_write(UC_X86_REG_EBX,8-index);run(guard)
     primary=[v for v in writes if v['record']==record];accepted=bool(primary);raw=r(obj+at+4*index)
     assert accepted==((index==1 or requested<headings[index-2])and(index==8 or requested>headings[index]))
     if accepted:assert primary==[dict(record=record,index=index,width=1,value=raw)]
     else:assert raw==axis[index]
     assert all(r(obj+at+4*i)==n for i,n in enumerate(axis)if i!=index)
     assert all(r(obj+cat+4*i)==n for i,n in enumerate(coeff))
     cases.append([index,requested,accepted,raw,call(getter,index)])
   u.reg_write(UC_X86_REG_ESP,sp);u.reg_write(UC_X86_REG_EDI,0);u.reg_write(UC_X86_REG_EBX,8);run(over);assert not writes
   profiles.append(dict(selector=selector,kind=kind,axis_raw=axis,headings_hot_to_cold=headings,conversions=samples,grid=cases,over_locked=True))
ranges={'gas_grid':(0x45820e,0x4582cf),'reducer_grid':(0x458a96,0x458b57),'gas_setter':(0x50603c,0x5060ec),'reducer_setter':(0x506130,0x5061e0)}
a.output.write_text(json.dumps(dict(exe_sha256=sha,scope='Synthetic ordinary21 sensor profiles. Complete native integer setters, grid neighbour guards, Over lock, raw siblings and all coefficients preserved. Serial intercepted; stops before UI. No vehicle validation.',routines={n:dict(start=hex(s),end=hex(e),sha256=hashlib.sha256(code(s,e)).hexdigest())for n,(s,e)in ranges.items()},conversion_columns=['requested_c','raw','display_c'],grid_columns=['index','requested_c','accepted','raw','display_c'],profiles=profiles),separators=(',',':'))+'\n')
print('Verified',sum(len(p['conversions'])for p in profiles),'native conversions,',sum(len(p['grid'])for p in profiles),'grid cases and',len(profiles),'Over locks')
