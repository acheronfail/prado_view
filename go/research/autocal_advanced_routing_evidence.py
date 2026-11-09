#!/usr/bin/env python3
"""Isolate legacy basic/advanced routing, advanced handler and operation24 helper.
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
pure={0x50905c,0x50a990,0x507abc,0xad711c,0x4fbfe4,0x5052f0,0x5052a4}
def hook(u,addr,size,_):
 global stopped
 if addr==boundary:stopped=True;u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic!='call':return
 esp=u.reg_read(UC_X86_REG_ESP)
 if phase=='router':
  if addr==0x4e2454:u.reg_write(UC_X86_REG_EAX,int(checked))
  else:
   assert ins.operands[0].type==CS_OP_IMM and ins.operands[0].imm in [0x4e2470,0x4e26b0],hex(addr)
   events.append('basic'if ins.operands[0].imm==0x4e2470 else'advanced')
 elif phase=='command':
  if addr==0x54e42c:u.reg_write(UC_X86_REG_EAX,int(access))
  elif addr==0x54e469:
   count=r(r(esp+4));payload=bytes(u.mem_read(u.reg_read(UC_X86_REG_ECX),count));events.append(dict(operation=u.reg_read(UC_X86_REG_EDX),outgoing=payload.hex(),capacity=r(esp)))
   w(r(esp+4),reply_length);u.mem_write(u.reg_read(UC_X86_REG_ECX),bytes([reply]));u.reg_write(UC_X86_REG_ESP,esp+8);u.reg_write(UC_X86_REG_EAX,int(send_ok))
  else:
   assert ins.operands[0].type==CS_OP_IMM
   if ins.operands[0].imm==0x54e408:return
   assert ins.operands[0].imm==0xadc010,(hex(addr),ins.op_str)
 else:
  if addr==0x4e26f2:u.reg_write(UC_X86_REG_EAX,int(access))
  elif addr in [0x4e27b9,0x4e281d]:u.reg_write(UC_X86_REG_ESP,esp+4);u.reg_write(UC_X86_REG_EAX,obj+0x30000)
  elif addr in [0x4e28d8,0x4e28e8,0x4e28f8]:pass
  else:
   assert ins.operands[0].type==CS_OP_IMM,(hex(addr),ins.op_str);target=ins.operands[0].imm
   if target in pure:return
   if target in [0x550a1c,0x550b1c]:
    flags=u.reg_read(UC_X86_REG_EDX);value=u.reg_read(UC_X86_REG_ECX)if target==0x550a1c else r(esp);events.append(dict(kind='write',record=flags&255,index=None if target==0x550a1c else u.reg_read(UC_X86_REG_ECX),width=2 if flags&512 else 1,value=value))
    if target==0x550b1c:u.reg_write(UC_X86_REG_ESP,esp+4)
    u.reg_write(UC_X86_REG_EAX,1)
   elif target==0x54e3e4:events.append(dict(kind='operation24_helper',subcommand=1));u.reg_write(UC_X86_REG_EAX,int(finish_ok))
   elif target==0x4046e8:u.reg_write(UC_X86_REG_EAX,r(esp))
   elif target==0xae11b4:w(r(esp),obj+0x31000);u.reg_write(UC_X86_REG_EAX,r(esp))
   else:assert target in [0x732244,0xae1edd,0xae1438,0x8b98e8,0x8b9a0c],(hex(addr),hex(target))
 u.reg_write(UC_X86_REG_EIP,addr+size)
u.hook_add(UC_HOOK_CODE,hook)
def run(entry,end=stop):
 global boundary,stopped
 boundary=end;stopped=False;events.clear();w(sp,stop);u.reg_write(UC_X86_REG_ESP,sp);u.reg_write(UC_X86_REG_EAX,obj if phase!='command'else ecu);u.reg_write(UC_X86_REG_EBP,sp);u.reg_write(UC_X86_REG_EBX,obj);u.reg_write(UC_X86_REG_EDI,0xc2ee28)
 u.emu_start(entry,end+1,count=100000);assert stopped,(phase,hex(u.reg_read(UC_X86_REG_EIP)))
router=[]
for form_kind in [0,1,2]:
 for checked in [False,True]:
  w(obj+0x65c,form_kind);run(0x4e2440);expected=['advanced'if checked else'basic']if form_kind==1 else[];assert events==expected;router.append([form_kind,checked,list(events)])
phase='handler';handlers=[]
for form_kind in [0,1,2]:
 for access in [False,True]:
  for available,bit in [(False,False),(False,True),(True,False),(True,True)]:
   for blocked in [False,True]:
    for finish_ok in [False,True]:
     for mode in [0,1,2,3,254,255]:
      w(obj+0x65c,form_kind);w(obj+0x5f0,16 if blocked else 0);w(ecu+0x2780,mode);w(ecu+0x2784,123);w(ecu+0x1418,128);u.mem_write(ecu+0x2440,bytes([int(available)]));w(ecu+0x23ec,8 if bit else 0)
      run(0x4e26ca,0x4e2a4d)
      writes=[e for e in events if isinstance(e,dict)and e['kind']=='write'and e['record']==217];commands=[e for e in events if isinstance(e,dict)and e['kind']=='operation24_helper']
      expected=mode;helper=False
      if form_kind==1 and access:
       if mode&1:
        if available and bit:helper=True
        else:expected=mode&254
       elif not blocked:expected=mode|1
      expected_writes=[]if expected==mode else[dict(kind='write',record=217,index=0,width=1,value=expected)]
      assert writes==expected_writes and bool(commands)==helper and r(ecu+0x2780)==expected and r(ecu+0x2784)==123,(form_kind,access,available,bit,blocked,finish_ok,mode,events)
      handlers.append([form_kind,access,available,bit,blocked,finish_ok,mode,expected,helper])
phase='command';commands=[]
for entry,subcommand in [(0x54e3e4,1),(0x54e3f0,2),(0x54e3fc,3)]:
 for access in [False,True]:
  for send_ok in [False,True]:
   for reply_length in [0,1]:
    for reply in range(256):
     run(entry);actual=bool(u.reg_read(UC_X86_REG_EAX));assert actual==(access and reply_length>0 and reply==1)
     assert events==([dict(operation=36,outgoing=f'{subcommand:02x}',capacity=1)]if access else[])
     commands.append([subcommand,access,send_ok,reply_length,reply,actual])
report=dict(exe_sha256=sha,scope=__doc__,router_columns=['form_kind','checked','targets'],router=router,handler_columns=['form_kind','access','capability_available','capability8','start_blocked','finish_helper_ok','mode_before','mode_after','calls_operation24_1'],handlers=handlers,command_columns=['subcommand','access','transport_return','reply_length','reply_byte','native_result'],commands=commands,routines={name:dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(code(start,end)).hexdigest())for name,(start,end)in {'button_router':(0x4e2440,0x4e2470),'advanced_handler':(0x4e26ca,0x4e2a4d),'operation24_helper':(0x54e3e4,0x54e499)}.items()})
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print('Verified',len(router),'routes,',len(handlers),'advanced handler cases and',len(commands),'operation24 replies')
