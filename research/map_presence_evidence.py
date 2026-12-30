#!/usr/bin/env python3
"""Trace the native MAP-absent checkbox through both real flag setters.
Hash-checked synthetic state; only the checkbox getter is modelled. All transport
calls are intercepted. Stops before the following GUI-only refresh. No native
entrypoint, window operation, import, OS or serial operation executes.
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
obj=0x3000000;form=obj+0x8000;sp=0x4080000;md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True;cache={};writes=[];stopped=False;absent=False
pure={0x500058,0x503844,0x4fbfe4,0x5052f0,0x5052a4}
def w(addr,n):u.mem_write(addr,struct.pack('<I',n&0xffffffff))
def r(addr):return struct.unpack('<I',u.mem_read(addr,4))[0]
for i in range(256):w(0xc2fccc+4*i,i)
w(0xc2ee28,obj+0x7000);w(obj+0x7000,obj);w(0xc30608,obj);w(form+0x1048,obj+0x9000);w(obj+0x9000,obj+0xa000)
u.mem_write(obj+0x3d2,b'\1');u.mem_write(obj+0x20d4,bytes.fromhex('0038340b'));w(obj+0x2358,2560)
def hook(u,addr,size,_):
 global stopped
 if addr==0x489362:stopped=True;u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic!='call':return
 if ins.operands[0].type!=CS_OP_IMM:
  assert addr==0x4892bd,(hex(addr),ins.op_str)
  u.reg_write(UC_X86_REG_EAX,int(absent));u.reg_write(UC_X86_REG_EIP,addr+size);return
 target=ins.operands[0].imm
 if target in pure:return
 if target==0x550a9c:
  flags=u.reg_read(UC_X86_REG_EDX);count=(flags>>12)&15
  values=list(struct.unpack('<'+'I'*count,u.mem_read(u.reg_read(UC_X86_REG_ECX),4*count)))
  writes.append(dict(record=flags&255,values=values))
 elif target==0x550b1c:
  esp=u.reg_read(UC_X86_REG_ESP);writes.append(dict(record=u.reg_read(UC_X86_REG_EDX)&255,index=u.reg_read(UC_X86_REG_ECX),values=[r(esp)]));u.reg_write(UC_X86_REG_ESP,esp+4)
 else:raise AssertionError((hex(addr),hex(target)))
 u.reg_write(UC_X86_REG_EAX,1);u.reg_write(UC_X86_REG_EIP,addr+size)
u.hook_add(UC_HOOK_CODE,hook)
cases=[]
for flags in [0x2480,0x480,0x490,0x2490,0x3c80,0x1c90]:
 for flag2 in [137,129]:
  for coefficients in [[100,500,100,500,35,826],[100,500,100,500,35,825],[100,500,100,500,34,826],[101,501,102,502,0,0]]:
   for absent in [False,True]:
    w(obj+0x235c,flags);w(obj+0x2360,flag2);w(obj+0x1418,128)
    for i,n in enumerate(coefficients):w(obj+0x1e6c+4*i,n)
    before=bytes(u.mem_read(obj,0x4000));writes.clear();stopped=False
    u.reg_write(UC_X86_REG_ESP,sp);u.reg_write(UC_X86_REG_EAX,form);u.emu_start(0x4892ac,0xffffffff,count=100000);assert stopped
    expected=(flags&~0x2010)|(0 if absent else 0x2000 if coefficients[4:]==[35,826]else 0x10)
    assert r(obj+0x235c)==expected and r(obj+0x2360)==flag2
    assert [r(obj+0x1e6c+4*i)for i in range(6)]==coefficients
    assert all(v['record']in [3,53]for v in writes)
    primary=[v for v in writes if v['record']==3];assert len(primary)==2 and primary[-1]['values']==[expected,flag2]
    after=bytes(u.mem_read(obj,0x4000));changed=[i for i,(x,y)in enumerate(zip(before,after))if x!=y]
    assert all(i in range(0x235c,0x2360)or i in [0x1418,0x37e0] for i in changed),changed
    cases.append(dict(flag1_before=flags,flag2=flag2,map_absent=absent,pressure_coefficients=coefficients,flag1_after=expected,writes=list(writes),changed_offsets=changed))
# The subsequent refresh only touches GUI state. Retain its call targets and
# fingerprint, without executing personalization, imports or VCL callbacks.
refresh=list(md.disasm(code(0x48936c,0x4895a3),0x48936c))
direct=sorted({i.operands[0].imm for i in refresh if i.mnemonic=='call'and i.operands[0].type==CS_OP_IMM})
assert direct==sorted([0xadc010,0x41208c,0x432b30,0x404718,0x732148,0x432a40,0x4328a0,0x7316fc,0xad711c,0x731734,0x7319e8,0x87d3c8,0x731a28,0x87d410,0x731a00,0x731a40]),[hex(v)for v in direct]
a.output.write_text(json.dumps(dict(exe_sha256=sha,scope='Complete native MAP-absent checkbox4892ac through both flag setters. Synthetic ordinary state; getter modelled, all serial intercepted, stop before GUI refresh. No component/core/firmware/vehicle capability inference.',pressure_vector_record=120,map_mode_masks=[0x2000,0x10],factory_pair=[35,826],refresh=dict(start='0x48936c',end='0x4895a3',sha256=hashlib.sha256(code(0x48936c,0x4895a3)).hexdigest(),direct_calls=[hex(v)for v in direct]),cases=cases),indent=2)+'\n')
print('Verified',len(cases),'native MAP checkbox cases; only flags, manufacturer metadata and native bookkeeping byte37e0 change')
