#!/usr/bin/env python3
"""Verify ordinary ECU0x38 startup-diagnosis flag and capability dispatch.
Hash-checked isolated native code, synthetic inputs, intercepted serial writes.
No entrypoint, GUI, import, OS or actual serial operation can execute.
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
u=Uc(UC_ARCH_X86,UC_MODE_32)
for start,size in [(0x400000,0x1200000),(0x3000000,0x100000),(0x4000000,0x100000)]:u.mem_map(start,size)
for _,v,n,r in sections:u.mem_write(0x400000+v,b[r:r+n])
obj=0x3000000;sp=0x4080000;stop=0x300f000;tramp=0x300e000
md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True;cache={};writes=[];stopped=False
pure={0x4fbfe4,0x5052f0,0x5052a4,0x500f08,0x507954}
def w(addr,v):u.mem_write(addr,struct.pack('<I',v&0xffffffff))
def hook(u,addr,size,_):
 global stopped
 if addr==stop:stopped=True;u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic!='call':return
 assert ins.operands[0].type==CS_OP_IMM,(hex(addr),ins.op_str)
 target=ins.operands[0].imm
 if target in pure:return
 assert target in [0x550a1c,0x550b1c,0x550a9c],(hex(addr),hex(target))
 esp=u.reg_read(UC_X86_REG_ESP);flags=u.reg_read(UC_X86_REG_EDX)
 value=(list(struct.unpack('<2I',u.mem_read(u.reg_read(UC_X86_REG_ECX),8))) if target==0x550a9c else u.reg_read(UC_X86_REG_ECX)if target==0x550a1c else struct.unpack('<I',u.mem_read(esp,4))[0])
 writes.append({'record':flags&255,'width':2 if flags&512 else 1,'value':value})
 if target==0x550b1c:u.reg_write(UC_X86_REG_ESP,esp+4)
 u.reg_write(UC_X86_REG_EAX,1);u.reg_write(UC_X86_REG_EIP,addr+size)
u.hook_add(UC_HOOK_CODE,hook)
u.reg_write(UC_X86_REG_FPCW,0x1272)
u.mem_write(obj+0x3d2,b'\1');u.mem_write(obj+0x20d4,bytes.fromhex('0038340b'));w(obj+0x2358,2560);w(obj+0x235c,0x2480);w(obj+0x2360,0x89)
for i in range(256):w(0xc2fccc+4*i,i)
toggles=[]
for flag3,flag4 in [(0,0),(65535,65535),(0xa5a5,0x5a5a),(0x1234,0xabcd)]:
 for enabled in [False,True]:
  w(obj+0x2364,flag3);w(obj+0x2368,flag4);w(obj+0x1418,128)
  writes.clear();stopped=False;w(sp,stop);u.reg_write(UC_X86_REG_ESP,sp);u.reg_write(UC_X86_REG_EAX,obj);u.reg_write(UC_X86_REG_EDX,13);u.reg_write(UC_X86_REG_ECX,int(enabled))
  u.emu_start(0x500f08,stop+1,count=100000);assert stopped
  after3,after4=struct.unpack('<2I',u.mem_read(obj+0x2364,8));assert after3==(flag3|8192 if enabled else flag3&~8192)and after4==flag4
  assert all(v['record']in[192,53]for v in writes)
  assert any(v['record']==192 and v['value']==[after3,after4]for v in writes)
  toggles.append(dict(flag3=flag3,flag4=flag4,enabled=enabled,after3=after3,after4=after4))
capabilities=[]
for available in [False,True]:
 for bit in [False,True]:
  u.mem_write(obj+0x2440,bytes([available]));w(obj+0x23e4,32 if bit else 0);w(sp,stop);w(sp+4,obj);stopped=False;u.reg_write(UC_X86_REG_ESP,sp)
  u.emu_start(0x507954,stop+1,count=100000);assert stopped
  actual=bool(u.reg_read(UC_X86_REG_EAX));assert actual==(available and bit)
  capabilities.append(dict(available=available,bit=bit,offered=actual))
def code(start,end):
 for _,v,n,r in sections:
  if 0x400000+v<=start<end<=0x400000+v+n:return b[r+start-0x400000-v:r+end-0x400000-v]
 raise ValueError(hex(start))
assert code(0x4ab2b7,0x4ab2c1)==bytes.fromhex('ba0d000000e8475c0500')
ranges={'checkbox':(0x4ab29c,0x4ab2c3),'flag_setter':(0x500f08,0x5014fb),'capability':(0x507954,0x507976)}
a.output.write_text(json.dumps({'exe_sha256':sha,'scope':'Isolated native Flag3 enum13 setter and capability predicate. Checkbox statically linked. All serial calls intercepted; no entrypoint, GUI or OS code executes. No vehicle validation.','routines':{n:{'start':hex(start),'end':hex(end),'sha256':hashlib.sha256(code(start,end)).hexdigest()}for n,(start,end)in ranges.items()},'record':192,'mask':8192,'capability':{'record':194,'byte':7,'mask':32},'toggles':toggles,'capabilities':capabilities},indent=2)+'\n')
print('Verified',len(toggles),'startup-diagnosis flag transitions and',len(capabilities),'capability cases')
