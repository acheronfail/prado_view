#!/usr/bin/env python3
"""Verify advanced calibration record233 defaults, file exclusion and UI bindings.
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
phase='configuration';mode=0;section=1;status=0;payload=list(range(20,30));boundary=0x54869e
form=obj+0x20000;displayed=[];widgets={0xce0:'LL',0xd04:'LH',0xce4:'ML',0xd08:'MH',0xce8:'HL',0xd0c:'HH'}
for offset in widgets:w(form+offset,form+offset+0x1000)
def hook(u,addr,size,_):
 global stopped
 if addr==boundary:stopped=True;u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic!='call':return
 esp=u.reg_read(UC_X86_REG_ESP)
 if phase=='display':
  assert ins.operands[0].type==CS_OP_IMM;target=ins.operands[0].imm
  if target in [0x50905c,0xad711c]:return
  assert target==0x8c1a78,(hex(addr),hex(target));pointer=u.reg_read(UC_X86_REG_EAX);offset=pointer-form-0x1000;assert offset in widgets;displayed.append([widgets[offset],u.reg_read(UC_X86_REG_EDX)])
 else:
  if addr in [0x548486,0x54858a]:u.reg_write(UC_X86_REG_EAX,status)
  else:
   assert ins.operands[0].type==CS_OP_IMM,(hex(addr),ins.op_str);target=ins.operands[0].imm;assert target in [0x55086c,0x550a9c,0x54dce4],(hex(addr),hex(target))
   flags=u.reg_read(UC_X86_REG_EDX)if target!=0x54dce4 else u.reg_read(UC_X86_REG_ECX);assert flags==0xa1e9
   pointer=u.reg_read(UC_X86_REG_ECX)if target!=0x54dce4 else r(esp)
   event=dict(kind={0x55086c:'read',0x550a9c:'write',0x54dce4:'callback'}[target],record=233,descriptor=flags,values=[r(pointer+4*i)for i in range(10)])
   events.append(event)
   if target==0x55086c and status==0:
    for i,n in enumerate(payload):w(pointer+4*i,n)
   if target==0x54dce4:u.reg_write(UC_X86_REG_ESP,esp+4)
 u.reg_write(UC_X86_REG_EIP,addr+size)
u.hook_add(UC_HOOK_CODE,hook)
def run(entry):
 global stopped
 stopped=False;events.clear();displayed.clear();u.reg_write(UC_X86_REG_EBP,sp);u.reg_write(UC_X86_REG_ESP,sp-0x4000);u.reg_write(UC_X86_REG_EBX,form);u.reg_write(UC_X86_REG_EDI,0xc2ee28);u.emu_start(entry,boundary+1,count=100000);assert stopped
# This entire parameter section has no INI getter/writer calls in file modes.
defaults=[8,5,5,3,3,2,0,0,0,0];before=[201+i for i in range(10)];cases=[]
for section in [0,1]:
 for mode in [0,1,2,4,8,64,128]:
  for status in [0,4]:
   for i,n in enumerate(before):w(ecu+0x27d0+4*i,n)
   w(sp+8,ecu);w(sp+12,mode);w(sp+24,section);boundary=0x54869e;run(0x5483a9)
   after=[r(ecu+0x27d0+4*i)for i in range(10)];expected=defaults if section and mode in [1,64]else payload if section and mode==2 and status==0 else before
   assert after==expected
   expected_kinds=[{2:'read',8:'write',128:'callback'}[mode]]if section and mode in [2,8,128]else[];assert [e['kind']for e in events]==expected_kinds
   cases.append(dict(section=section,mode=mode,status=status,before=before,after=after,events=list(events)))
phase='display';headers=[]
for value in range(256):
 raw=[(value+i*37)&255 for i in range(6)]+[165,0,255,73]
 for i,n in enumerate(raw):w(ecu+0x27d0+4*i,n)
 boundary=0x47c5be;run(0x47c4da);assert displayed==[[region,raw[i]]for i,region in enumerate(widgets.values())]
 headers.append(dict(raw=raw,display=list(displayed)))
from extract_dfm import extract
def walk(n):
 yield n
 for c in n.get('children',[]):yield from walk(c)
f=next(f for f in extract(a.exe)['forms']if f['class']=='TFormConfig');controls={n['name']:n['properties']for n in walk(f)if n['name']in ['Edit'+v for v in widgets.values()]}
assert len(controls)==6
for widget in controls.values():assert widget['MinValue']==1 and widget['MaxValue']==15 and widget['Precision']==1 and widget['OnKeyPress']=='EditStandardAKeyPress'
report=dict(exe_sha256=sha,scope='Complete bounded233 core parameter section in modes0/1/2/4/8/64/128; helper reads/writes/callbacks intercepted. Read success and unavailable status simulated. Native indexed getters and display bindings executed for all byte values; widget display calls intercepted. No INI getter/writer is permitted by the harness. This establishes core file exclusion, not firmware persistence, complete component callbacks or physical acquisition semantics.',record=233,count=10,defaults=defaults,editor_range=[1,15],regions=list(widgets.values()),configuration=cases,display=headers,routines={name:dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(code(start,end)).hexdigest())for name,(start,end)in {'configuration_section':(0x5483a9,0x54869e),'display':(0x47c4da,0x47c5be),'indexed_getter':(0x509688,0x5096a8),'indexed_setter':(0x50b0d4,0x50b0f8)}.items()})
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print('Verified',len(cases),'core233 cases and',len(headers)*6,'native region values; no file serialization')
