#!/usr/bin/env python3
"""Verify the complete cylinder-transition injection-count Enter handler.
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
pure={0x50a990,0x50905c,0x4fbfe4,0x5052f0,0x5052a4,0xad711c}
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
 if target==0x8c1a5c:
  u.reg_write(UC_X86_REG_EAX,requested);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target==0x8c1a78:
  shown.append(u.reg_read(UC_X86_REG_EDX));u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target in pure:return
 assert target==0x550b1c,(hex(addr),hex(target))
 esp=u.reg_read(UC_X86_REG_ESP);flags=u.reg_read(UC_X86_REG_EDX)
 writes.append(dict(record=flags&255,index=u.reg_read(UC_X86_REG_ECX),width=2 if flags&512 else 1,signed=bool(flags&1024),value=r(esp)))
 u.reg_write(UC_X86_REG_ESP,esp+4);u.reg_write(UC_X86_REG_EAX,1);u.reg_write(UC_X86_REG_EIP,addr+size)
u.hook_add(UC_HOOK_CODE,hook)
form=obj+0x10000;widget=obj+0x11000;key=obj+0x12000;pointer=obj+0x13000
w(form+0xc28,widget);u.mem_write(key,b'\r\x00');w(0xc2ee28,pointer);w(pointer,obj)
cases=[];shown=[]
for flag1 in [9344,1152,1168]:
 for flag2 in [137,129]:
  for initial in [0,1,65535]:
   for requested in range(16):
    baseline=[initial,4321,7,1234]
    for i,n in enumerate(baseline):w(obj+0x26dc+4*i,n)
    w(obj+0x235c,flag1);w(obj+0x2360,flag2);w(obj+0x1418,128)
    writes.clear();shown.clear();stopped=False;w(sp,stop);u.reg_write(UC_X86_REG_ESP,sp);u.reg_write(UC_X86_REG_EAX,form);u.reg_write(UC_X86_REG_EDX,widget);u.reg_write(UC_X86_REG_ECX,key)
    u.emu_start(0x47be10,stop+1,count=100000);assert stopped
    primary=[v for v in writes if v['record']==226]
    assert primary==[dict(record=226,index=0,width=2,signed=False,value=0),dict(record=226,index=2,width=2,signed=False,value=requested)],primary
    values=[r(obj+0x26dc+4*i)for i in range(4)];assert values==[0,4321,requested,1234] and shown==[requested]
    cases.append([flag1,flag2,initial,requested,values])
from extract_dfm import extract
def walk(n):
 yield n
 for c in n.get('children',[]):yield from walk(c)
f=next(f for f in extract(a.exe)['forms']if f['class']=='TFormConfig');widget=next(n['properties']for n in walk(f)if n['name']=='EditIstantaneoValue')
assert widget['Precision']==1 and widget['MaxValue']==15 and widget['OnKeyPress']=='EditIstantaneoValueKeyPress'
lang=json.JSONDecoder().raw_decode(b[b.index(b'{\r\n    "LBL"'):].decode('utf8',errors='replace'))[0]['LBL'];assert lang[775]['id']=='LABELNUMEROINIETTATETRACILINDRI'
report=dict(exe_sha256=sha,scope='Complete synthetic Enter handler47be10, numeric widget getter/display intercepted. Native indexed setters/getter and exact write descriptors execute; all transport intercepted, no actual GUI/OS/ECU. Six ordinary profiles, all UI inputs, three initial control words. Firmware behaviour not validated.',record=226,count=4,width=2,index=2,reset_index=0,minimum=0,maximum=15,translation={k:lang[775][k]for k in ['id','eng','ita']},case_columns=['flag1','flag2','initial_control','requested','stored_vector'],cases=cases,routines={name:dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(code(start,end)).hexdigest())for name,(start,end)in {'enter':(0x47be10,0x47be94),'indexed_setter':(0x50afb8,0x50afe1),'indexed_getter':(0x5095e9,0x509609)}.items()})
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print('Verified',len(cases),'complete native cylinder transition edits')
