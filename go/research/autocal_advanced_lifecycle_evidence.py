#!/usr/bin/env python3
"""Trace legacy advanced action callbacks, their refresh effects and wire bodies.
Hash-checked synthetic native objects. UI, OS, imports and all transport are
intercepted. This does not execute the newer component acquisition workflow or
establish a complete advanced lifecycle, firmware support or physical replies.
"""
import argparse,hashlib,json,struct
from pathlib import Path
from unicorn import Uc,UC_ARCH_X86,UC_MODE_32,UC_HOOK_CODE
from unicorn.x86_const import *
from capstone import Cs,CS_ARCH_X86,CS_MODE_32,CS_OP_IMM
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('dll',type=Path);p.add_argument('--output',type=Path,required=True);a=p.parse_args();b=a.exe.read_bytes();sha=hashlib.sha256(b).hexdigest();assert sha=='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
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
w(obj+0xc68,obj+0x22000);w(obj+0x22000,obj+0xb000);w(obj+0x10b4,obj+0x23000)
phase='buttons';success=True;access=True;read_status=0;boundary=stop
controls={0x54e3e4:1,0x54e3f0:2,0x54e3fc:3}
def hook(u,addr,size,_):
 global stopped
 if addr==boundary:stopped=True;u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic!='call':return
 esp=u.reg_read(UC_X86_REG_ESP)
 if phase=='buttons':
  if ins.operands[0].type!=CS_OP_IMM:
   if addr==0x47f9f4:events.append(dict(kind='ui_refresh'))
   else:
    assert addr in [0x47f995,0x47fa04,0x47faad,0x47fb34,0x47fbd9,0x47fc49],hex(addr)
    u.reg_write(UC_X86_REG_ESP,esp+4);u.reg_write(UC_X86_REG_EAX,obj+0x30000)
  else:
   target=ins.operands[0].imm
   if target in controls:events.append(dict(kind='command_helper',subcommand=controls[target]));u.reg_write(UC_X86_REG_EAX,int(success))
   elif target==0x54e120:events.append(dict(kind='refresh_helper'))
   elif target==0xae11b4:w(r(esp),obj+0x31000);u.reg_write(UC_X86_REG_EAX,r(esp))
   elif target==0xae1edd:events.append(dict(kind='message'))
   elif target in [0x4313e4,0x4312e8]:events.append(dict(kind='ui_control',helper=hex(target),tag=r(esp+4),value=r(esp+8)))
   elif target==0x4d7c8c:events.append(dict(kind='graph_refresh'))
   else:assert target in [0xadc010,0xae1438],(hex(addr),hex(target))
 else:
  if addr==0x502353:u.reg_write(UC_X86_REG_EAX,int(access))
  elif addr in [0x502391,0x5023d4]:u.reg_write(UC_X86_REG_EAX,read_status)
  else:
   assert ins.operands[0].type==CS_OP_IMM,(hex(addr),ins.op_str);target=ins.operands[0].imm
   if target in [0x502340,0x54e1f8]:return
   if target==0xb48ec8:events.append(dict(kind='delay',milliseconds=r(esp)));u.reg_write(UC_X86_REG_ESP,esp+4)
   else:
    assert target in [0x5508ec,0x55086c,0x550a9c],(hex(addr),hex(target));flags=u.reg_read(UC_X86_REG_EDX);row=r(esp)if target==0x5508ec else-1
    event=dict(kind='write'if target==0x550a9c else'read',helper=hex(target),record=flags&255,descriptor=flags,row=row,destination=u.reg_read(UC_X86_REG_ECX)-ecu)
    if target==0x550a9c:event['values']=[r(u.reg_read(UC_X86_REG_ECX)+4*i)for i in range((flags>>12)&255)]
    events.append(event)
    if target==0x5508ec:u.reg_write(UC_X86_REG_ESP,esp+4)
 u.reg_write(UC_X86_REG_EIP,addr+size)
u.hook_add(UC_HOOK_CODE,hook)
def run(entry,args=[]):
 global stopped
 stopped=False;events.clear();w(sp,stop)
 for i,n in enumerate(args):w(sp+4+4*i,n)
 u.reg_write(UC_X86_REG_ESP,sp);u.reg_write(UC_X86_REG_EAX,obj);u.emu_start(entry,stop+1,count=100000);assert stopped
buttons=[]
for name,entry,subcommand in [('reset',0x47fb9c,1),('restart',0x47f958,2),('force_finish',0x47fa6c,3)]:
 for success in [False,True]:
  run(entry);assert events[0]==dict(kind='command_helper',subcommand=subcommand)
  assert [e for e in events if e['kind']=='refresh_helper']==([dict(kind='refresh_helper')]if success else[])
  assert len([e for e in events if e['kind']=='message'])==1
  if name=='force_finish':assert [e for e in events if e['kind']=='ui_control']==([dict(kind='ui_control',helper='0x4313e4',tag=10,value=0),dict(kind='ui_control',helper='0x4312e8',tag=3,value=1)]if success else[])
  buttons.append(dict(action=name,entry=hex(entry),success=success,events=list(events)))
phase='refresh';refresh=[]
for access in [False,True]:
 for read_status in [0,1,4]:
  for i in range(10):w(ecu+0x27d0+4*i,10+i)
  u.mem_write(ecu+0x2c00,b'\xff');u.mem_write(ecu+0xd50,b'\xff');run(0x54e120,[ecu])
  reads=[e for e in events if e['kind']=='read'];writes=[e for e in events if e['kind']=='write'];assert writes==[dict(kind='write',helper='0x550a9c',record=233,descriptor=0xa1e9,row=-1,destination=0x27d0,values=list(range(10,20)))]
  for record in [203,216,234]:assert [e['row']for e in reads if e['record']==record]==list(range(12))
  for record in [204,205]:assert [e['row']for e in reads if e['record']==record]==(list(range(18))if access and read_status in [0,4]else[0]if access and record==204 else[])
  assert [e['record']for e in reads if e['row']==-1]==[217,218]
  assert u.mem_read(ecu+0x2c00,1)==b'\x00'and u.mem_read(ecu+0xd50,1)==b'\x00'
  refresh.append(dict(access=access,read_status=read_status,events=list(events)))
# Independently execute the same native protocol serializer selected by slot90.
db=a.dll.read_bytes();dsha=hashlib.sha256(db).hexdigest();assert dsha=='6bb0792f5b0e97ef6a8ad7dbdaad86b208a59bfa34bcc9234da0b0fe7354f55b'
dp=struct.unpack_from('<I',db,60)[0];do=struct.unpack_from('<H',db,dp+20)[0];ds=[struct.unpack_from('<4I',db,dp+24+do+i*40+8)for i in range(struct.unpack_from('<H',db,dp+6)[0])];du=Uc(UC_ARCH_X86,UC_MODE_32)
for addr,size in [(0x400000,0x500000),(0x3000000,0x100000),(0x4000000,0x100000)]:du.mem_map(addr,size)
for _,v,n,r0 in ds:du.mem_write(0x400000+v,db[r0:r0+n])
def dw(addr,n):du.mem_write(addr,struct.pack('<I',n))
assert struct.unpack('<I',du.mem_read(0x7e2e40+0x90,4))[0]==0x418368
serialized=[]
def dhook(du,addr,size,_):
 if addr==0x41844d:du.emu_stop();return
 ins=next(md.disasm(bytes(du.mem_read(addr,size)),addr))
 if ins.mnemonic!='call':return
 assert ins.operands[0].type==CS_OP_IMM;target=ins.operands[0].imm;assert target in [0x416aa4,0x416e7c,0x416ac8]
 value=du.reg_read(UC_X86_REG_EDX)
 if target==0x416e7c:serialized.extend(struct.pack('<H',value&65535))
 elif target==0x416ac8:serialized.append(value&255)
 du.reg_write(UC_X86_REG_EIP,addr+size)
du.hook_add(UC_HOOK_CODE,dhook);wire=[]
for action,subcommand in [('reset',1),('restart',2),('force_finish',3)]:
 serialized.clear();dw(sp-0x34,36);dw(sp-0x38,obj+0x100);dw(sp-0x30,obj);dw(sp+12,obj+0x200);dw(sp+8,1);dw(obj+0x200,1);du.mem_write(obj+0x100,bytes([subcommand]));du.reg_write(UC_X86_REG_EBP,sp);du.reg_write(UC_X86_REG_ESP,sp-0x400);du.emu_start(0x4183c8,0x41844e,count=1000);assert du.reg_read(UC_X86_REG_EIP)==0x41844d and bytes(serialized)==bytes([1,36,subcommand])
 wire.append(dict(action=action,subcommand=subcommand,body=bytes(serialized).hex(),frame=(bytes(serialized)+bytes([sum(serialized)&255])).hex(),reply_capacity=1))
report=dict(exe_sha256=sha,protocol_dll_sha256=dsha,scope='Bounded native button bodies with helper/UI results modeled; independent complete54e120 and nested502340/54e1f8 helper-call trace, read bodies/side effects simulated; native DLL serializer isolated. No GUI/OS/serial/entrypoint or firmware validation. Read helper calls do not prove actual successful transport or resulting map values.',buttons=buttons,refresh=refresh,wire_cases=wire,routines={name:dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(code(start,end)).hexdigest())for name,(start,end)in {'reset':(0x47fb9c,0x47fcb4),'restart':(0x47f958,0x47fa6c),'force_finish':(0x47fa6c,0x47fb9c),'refresh':(0x54e120,0x54e1f5),'map_refresh':(0x502340,0x5023ec),'row_refresh':(0x54e1f8,0x54e221)}.items()})
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print('Verified6 advanced callbacks,6 refresh cases and3 native command frames; refresh writes233')
