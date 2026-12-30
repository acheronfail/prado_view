#!/usr/bin/env python3
"""Verify native full-tank checkbox, flag5 getter/setter and capability visibility.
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
pure={0x4fbfe4,0x5052f0,0x5052a4,0x4f65c0,0x4f6454,0xad711c,0x507eac,0x500f08,0x507b4c,0x500cb0,0x507978,0x5015cc,0x5014fc}
def w(addr,v):u.mem_write(addr,struct.pack('<I',v&0xffffffff))
def hook(u,addr,size,_):
 global stopped
 if addr==stop:stopped=True;u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic!='call':return
 if addr==0x48aa07:
  u.reg_write(UC_X86_REG_EAX,int(enabled));u.reg_write(UC_X86_REG_EIP,addr+size);return
 if addr==0x43b25e:
  assert bool(u.reg_read(UC_X86_REG_EDX))==enabled;u.reg_write(UC_X86_REG_EIP,addr+size);return
 if addr==0x4379b7:
  visibility.append(bool(u.reg_read(UC_X86_REG_EDX)));u.reg_write(UC_X86_REG_EIP,addr+size);return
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


control=next(n['properties']for n in walk(form)if n['name']=='CheckRiconoscimentoPieno')
assert control['OnClick']=='CheckRiconoscimentoPienoClick'
w(0xc300b4,250) # native-model schema binds Flag5/6 to vector250, cache236c/2370.
form=obj+0x10000;widget=obj+0x12000;w(form+0x10f8,widget)
w(0xc2ee28,obj+0x13000);w(obj+0x13000,obj)
def run(entry,eax=0,edx=0,ecx=0,ebx=0,end=stop):
 global stopped
 stopped=False;w(sp,stop)
 for reg,value in [(UC_X86_REG_ESP,sp),(UC_X86_REG_EAX,eax),(UC_X86_REG_EDX,edx),(UC_X86_REG_ECX,ecx),(UC_X86_REG_EBX,ebx)]:u.reg_write(reg,value)
 u.emu_start(entry,end,count=100000);assert u.reg_read(UC_X86_REG_EIP)==end
cases=[]
for flag5 in [0,1,4095,4096,4097,0xaaaa,0x5555,65535]:
 for flag6 in [0,0xabcd,65535]:
  for enabled in [False,True]:
   w(obj+0x236c,flag5);w(obj+0x2370,flag6);w(obj+0x1418,128);writes.clear()
   run(0x48a9fc,eax=form)
   want=[flag5|4096 if enabled else flag5&~4096,flag6]
   assert list(struct.unpack('<2I',u.mem_read(obj+0x236c,8)))==want
   assert [v for v in writes if v['record']==250]==[dict(record=250,width=2,value=want)]
   assert all(v['record']in[250,53]for v in writes)
   run(0x5014fc,eax=obj,edx=6);assert bool(u.reg_read(UC_X86_REG_EAX))==enabled
   run(0x43b242,ebx=form,end=0x43b264)
   cases.append([flag5,flag6,enabled,*want,writes.copy()])
visibility=[];caps=[]
for value in range(256):
 u.mem_write(0xc305ef,bytes([value]));run(0x4379a4,ebx=form,end=0x4379bc)
 assert visibility[-1]==bool(value&16);caps.append([value,visibility[-1]])
def code(start,end):
 for _,v,n,r0 in sections:
  if 0x400000+v<=start<end<=0x400000+v+n:return b[r0+start-0x400000-v:r0+end-0x400000-v]
 raise ValueError(hex(start))
report=dict(exe_sha256=sha,scope='Complete checkbox48a9fc and native5015cc/5014fc enum6, synthetic checkbox state and intercepted transport; display43b242 and visibility4379a4 branches execute. Cache236c/2370 maps Flag5/6 to native-schema vector250; dynamic global record ID is set to that measured version0 binding. No application/OS/serial operation.',record=250,flag5_mask=4096,capability=dict(record=194,byte=15,mask=16),columns=['flag5','flag6','enabled','stored_flag5','stored_flag6','writes'],cases=cases,capabilities=caps,routines={name:dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(code(start,end)).hexdigest())for name,(start,end)in {'checkbox':(0x48a9fc,0x48aa23),'setter':(0x5015cc,0x5017be),'getter':(0x5014fc,0x5015ca),'display':(0x43b242,0x43b264),'visibility':(0x4379a4,0x4379bc),'capability_cache_copy':(0x510934,0x51094d)}.items()})
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print('Verified',len(cases),'full-tank transitions and',len(caps),'capability visibility cases')
