#!/usr/bin/env python3
"""Verify gas-level sensor presets, scale conversion and Confirm guards.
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
for start,size in [(0,0x1000),(0x400000,0x1200000),(0x3000000,0x100000),(0x4000000,0x100000)]:u.mem_map(start,size)
for _,v,n,r in sections:u.mem_write(0x400000+v,b[r:r+n])
obj=0x3000000;sp=0x4080000;stop=0x300f000;tramp=0x300e000
md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True;cache={};writes=[];stopped=False;boundary=stop;selected=[];display_values={}
pure={0x5038dc,0x503984,0x503958,0x50760c,0x5070d8,0x50790c,0x453868,0x507810,0x4fbfe4,0x5052f0,0x5052a4,0x4f65c0,0x4f6454,0xad711c,0x507eac,0x500f08,0x507b4c,0x500cb0,0x507978,0x500058,0x4ffd10,0x50a990,0x50905c,0x509760,0x507108}
def w(addr,v):u.mem_write(addr,struct.pack('<I',v&0xffffffff))
def hook(u,addr,size,_):
 global stopped
 if addr in [stop,boundary]:stopped=True;u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic!='call':return
 if addr in [0x45c6d3,0x45c706,0x45c718,0x45c756,0x45c78a,0x45c79c]:
  assert u.reg_read(UC_X86_REG_EDX)&255==1;selected.append(u.reg_read(UC_X86_REG_EAX));u.reg_write(UC_X86_REG_EIP,addr+size);return
 if addr in [0x479a4d,0x479a6e,0x479c84,0x479c4f]:u.reg_write(UC_X86_REG_EAX,int(enabled));u.reg_write(UC_X86_REG_EIP,addr+size);return
 if addr==0x479c64:
  assert u.reg_read(UC_X86_REG_EDX)==int(not enabled);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if addr in [0x4538ab,0x4538c9,0x4538e7,0x453905,0x453923,0x453941]:u.reg_write(UC_X86_REG_EIP,addr+size);return
 assert ins.operands[0].type==CS_OP_IMM,(hex(addr),ins.op_str)
 target=ins.operands[0].imm
 if target==0x4046e8:
  # Resource lookup returns null text; caller owns both pushed stack slots.
  u.reg_write(UC_X86_REG_EAX,0);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target==0x732244:u.reg_write(UC_X86_REG_EAX,0);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target==0xae1edd:u.reg_write(UC_X86_REG_EAX,reply);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target==0xae1438:u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target==0x4fd5ac:finalisations.append(True);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target==0x8c1a5c:u.reg_write(UC_X86_REG_EAX,display_values[u.reg_read(UC_X86_REG_EAX)]);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target==0x56eaa4:u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target in [0x732148,0x8c2714]:visibility[u.reg_read(UC_X86_REG_EAX)]=bool(u.reg_read(UC_X86_REG_EDX)&255);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target in [0xadc010,0x8dacf4]:u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target in pure or target==0x507e88:return
 assert target in [0x550a1c,0x550b1c,0x550a9c],(hex(addr),hex(target))
 esp=u.reg_read(UC_X86_REG_ESP);flags=u.reg_read(UC_X86_REG_EDX)
 value=(list(struct.unpack('<2I',u.mem_read(u.reg_read(UC_X86_REG_ECX),8))) if target==0x550a9c else u.reg_read(UC_X86_REG_ECX)if target==0x550a1c else struct.unpack('<I',u.mem_read(esp,4))[0])
 writes.append({'record':flags&255,'width':2 if flags&512 else 1,'value':value,**({'index':u.reg_read(UC_X86_REG_ECX)}if target==0x550b1c else {})})
 if target==0x550b1c:u.reg_write(UC_X86_REG_ESP,esp+4)
 u.reg_write(UC_X86_REG_EAX,1);u.reg_write(UC_X86_REG_EIP,addr+size)
u.hook_add(UC_HOOK_CODE,hook)
u.reg_write(UC_X86_REG_FPCW,0x1272)
u.mem_write(obj+0x3d2,b'\1');u.mem_write(obj+0x20d4,bytes.fromhex('0038340b'));w(obj+0x2358,2560);w(obj+0x235c,0x2480);w(obj+0x2360,0x89)
for i in range(256):w(0xc2fccc+4*i,i)


w(0xc30608,obj);w(0xc2ee28,obj+0x13000);w(obj+0x13000,obj)
form_addr=obj+0x10000;widget=obj+0x11000;visibility={}
for off in [0xb74,0xb78,0xb7c,0xb80,0x8bc,0x8c0,0xbf4,0x1134,0x1124,0x1130,0x1128,0x112c,0xbd4,0xdbc,0x1074,0x1078,0x1088,0x1080,0x1084,0x107c]:w(form_addr+off,widget+off)
def r(addr):return struct.unpack('<I',u.mem_read(addr,4))[0]
def run(entry,args=b'',eax=0,edx=0,ecx=0,end=stop,ebx=0):
 global stopped,boundary
 boundary=end;stopped=False;writes.clear();w(sp,stop);u.mem_write(sp+4,args)
 for reg,value in [(UC_X86_REG_ESP,sp),(UC_X86_REG_EAX,eax),(UC_X86_REG_EDX,edx),(UC_X86_REG_ECX,ecx),(UC_X86_REG_EBX,ebx)]:u.reg_write(reg,value)
 u.emu_start(entry,stop+1,count=100000);assert stopped
reply=6;finalisations=[]
selectors=list(struct.unpack('<19I',u.mem_read(0xb8f538,76)));presets=[]
for index,raw in enumerate(selectors):
 for same_selection in [False,True]:
  w(obj+0x5ac,raw if same_selection else 0);w(obj+0x1418,128)
  for i,n in enumerate([11,22,33,44]):w(obj+0x5b8+i*4,n)
  run(0x5038dc,eax=obj,edx=index)
  assert r(obj+0x5ac)==raw
  expected=list(struct.unpack('<4I',u.mem_read(0xb8f588+index*16,16)))if index<14 else[11,22,33,44]
  stored=[255-n if raw&128 else n for n in expected]if index<14 else expected
  assert [r(obj+0x5b8+i*4)for i in range(4)]==stored
  actual=[v for v in writes if v['record']!=53]
  assert actual==[dict(record=36,width=1,value=raw)]+([dict(record=37,width=1,value=n,index=i)for i,n in enumerate(stored)]if index<14 else[])
 presets.append(dict(index=index,raw=raw,stored=stored,resets_thresholds=index<14,custom_visible=index==5 or index>=14))
conversions=[]
for inverted in [False,True]:
 w(obj+0x5ac,128 if inverted else 0)
 for index in range(4):
  cases=[]
  for requested in range(256):
   for i,n in enumerate([11,22,33,44]):w(obj+0x5b8+i*4,n)
   w(obj+0x1418,128);run(0x503984,eax=obj,edx=index,ecx=requested)
   raw=255-requested if inverted else requested
   assert [v for v in writes if v['record']!=53]==[dict(record=37,width=1,value=raw,index=index)]
   assert [r(obj+0x5b8+i*4)for i in range(4)]==[raw if i==index else n for i,n in enumerate([11,22,33,44])]
   run(0x503958,eax=obj,edx=index);actual=u.reg_read(UC_X86_REG_EAX);assert actual==requested;cases.append([requested,raw,actual])
  conversions.append(dict(inverted=inverted,index=index,cases=cases))
guards=[]
for inverted in [False,True]:
 for values in [[10,20,30,40],[40,30,20,10],[10,10,30,40],[0,1,254,255],[255,254,1,0],[0,255,1,254]]:
  w(obj+0x5ac,128 if inverted else 0);finalisations.clear()
  for i,n in enumerate(values):display_values[widget+[0xb74,0xb78,0xb7c,0xb80][i]]=n
  run(0x450d54,eax=form_addr)
  accepted=all((left>right if inverted else left<right)for left,right in zip(values,values[1:]))
  assert bool(finalisations)==accepted and len([v for v in writes if v['record']==37])==(4 if accepted else 0)
  guards.append([inverted,values,accepted])
def code(start,end):
 for _,v,n,r0 in sections:
  if 0x400000+v<=start<end<=0x400000+v+n:return b[r0+start-0x400000-v:r0+end-0x400000-v]
 raise ValueError(hex(start))
report=dict(exe_sha256=sha,scope='Native selector setter5038dc, all indexed threshold setters/getters and complete Confirm handler450d54. Synthetic objects and UI values, resource/dialog calls modelled, finalisation recorded at boundary4fd5ac. Every transport intercepted; no actual ECU/OS/application entrypoint. Selector availability/names and optional FIND/MIN/MAX workflows remain unresolved.',same_selection_cases=19,selector_table=hex(0xb8f538),preset_table=hex(0xb8f588),selectors=presets,threshold_conversions=conversions,guard_columns=['inverted','displayed_thresholds','accepted'],guards=guards,threshold_labels=['Reserve','1/4','2/4','3/4'],units='sensor counts; no percentage/voltage/resistance conversion established',routines={name:dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(code(start,end)).hexdigest())for name,(start,end)in {'selector_setter':(0x5038dc,0x503955),'threshold_setter':(0x503984,0x5039f7),'threshold_getter':(0x503958,0x503984),'confirm':(0x450d54,0x450f90),'custom_visibility':(0x450c60,0x450c99)}.items()})
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print('Verified',len(presets),'selector presets,2048 threshold conversions and',len(guards),'Confirm guards')
