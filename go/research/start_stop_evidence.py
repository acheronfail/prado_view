#!/usr/bin/env python3
"""Verify native Start & Stop flag and capability predicates.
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
md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True;cache={};writes=[];stopped=False
pure={0x4fbfe4,0x5052f0,0x5052a4,0x4f65c0,0x4f6454,0xad711c,0x507eac,0x500f08,0x507b4c,0x500cb0,0x507978}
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

cases=[]
for flag1 in [9344,1152,1168]:
 w(obj+0x235c,flag1)
 for flag2 in [137,129]:
  w(obj+0x2360,flag2)
  for flag3 in [0,1,2,4095,4096,4097,65534,65535]:
   for flag4 in [0,65535]:
    for enabled in [False,True]:
     w(obj+0x2364,flag3);w(obj+0x2368,flag4);w(obj+0x1418,128)
     writes.clear();stopped=False;w(sp,stop);u.reg_write(UC_X86_REG_ESP,sp);u.reg_write(UC_X86_REG_EAX,obj);u.reg_write(UC_X86_REG_EDX,12);u.reg_write(UC_X86_REG_ECX,int(enabled))
     u.emu_start(0x500f08,stop+1,count=100000);assert stopped
     after=list(struct.unpack('<2I',u.mem_read(obj+0x2364,8)))
     assert after==[flag3|4096 if enabled else flag3&~4096,flag4]
     assert [v for v in writes if v['record']==192]==[dict(record=192,width=2,value=after)]
     assert all(v['record'] in [192,53] for v in writes)
     stopped=False;w(sp,stop);u.reg_write(UC_X86_REG_ESP,sp);u.reg_write(UC_X86_REG_EAX,obj);u.reg_write(UC_X86_REG_EDX,12)
     u.emu_start(0x500cb0,stop+1,count=100000);assert stopped and bool(u.reg_read(UC_X86_REG_EAX))==enabled
     cases.append([flag1,flag2,flag3,flag4,enabled,after,writes.copy()])
capabilities=[]
for available in [False,True]:
 for value in range(256):
  u.mem_write(obj+0x2440,bytes([available]));w(obj+0x23e4,value);w(sp,stop);w(sp+4,obj);stopped=False;u.reg_write(UC_X86_REG_ESP,sp)
  u.emu_start(0x507978,stop+1,count=100000);assert stopped
  actual=bool(u.reg_read(UC_X86_REG_EAX));assert actual==(available and bool(value&64));capabilities.append([available,value,actual])
def code(start,end):
 for _,v,n,r in sections:
  if 0x400000+v<=start<end<=0x400000+v+n:return b[r+start-0x400000-v:r+end-0x400000-v]
 raise ValueError(hex(start))
assert code(0x479b20,0x479b2a)==bytes.fromhex('ba0c000000e8de730800')
assert code(0x44f3d6,0x44f3db)==bytes.fromhex('e89d850b00')
control=next(n['properties']for n in walk(form)if n['name']=='CheckStartAndStop')
assert control['OnClick']=='CheckStartAndStopClick'
report=dict(exe_sha256=sha,scope='Native flag setter/getter enum12 on six ordinary profiles and capability507978. Synthetic state and intercepted transport; actual GUI handler statically linked. No UI, OS, serial or vehicle effects.',record=192,flag3_mask=4096,capability=dict(record=194,byte=7,mask=64),case_columns=['flag1','flag2','flag3','flag4','enabled','stored_words','writes'],cases=cases,capabilities=capabilities,routines={name:dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(code(start,end)).hexdigest()) for name,(start,end)in {'handler':(0x479ae8,0x479bab),'capability':(0x507978,0x50799a)}.items()})
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print('Verified',len(cases),'flag transitions and',len(capabilities),'capability predicates')
