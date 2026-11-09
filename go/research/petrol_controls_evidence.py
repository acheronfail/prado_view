#!/usr/bin/env python3
"""Verify petrol control capability gates and native widget rounding.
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
md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True;cache={};writes=[];stopped=False;boundary=stop;selected=[];display_values={}
pure={0x8c1a5c,0x8c1e1c,0xad6eac,0xad70e4,0xad6dbc,0x507118,0x507df8,0x507e1c,0x4fbfe4,0x5052f0,0x5052a4,0x4f65c0,0x4f6454,0xad711c,0x507eac,0x500f08,0x507b4c,0x500cb0,0x507978,0x500058,0x4ffd10,0x50a990,0x50905c,0x509760,0x507108}
def w(addr,v):u.mem_write(addr,struct.pack('<I',v&0xffffffff))
def hook(u,addr,size,_):
 global stopped
 if addr in [stop,boundary]:stopped=True;u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic!='call':return
 if addr in [0x45c6d3,0x45c706,0x45c718,0x45c756,0x45c78a,0x45c79c]:
  assert u.reg_read(UC_X86_REG_EDX)&255==1;selected.append(u.reg_read(UC_X86_REG_EAX));u.reg_write(UC_X86_REG_EIP,addr+size);return
 if addr in [0x4754d8,0x47564f]:u.reg_write(UC_X86_REG_EAX,0);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if addr in [0x475510,0x47552b,0x475546,0x475699]:
  visibility[u.reg_read(UC_X86_REG_EAX)]=bool(u.reg_read(UC_X86_REG_EDX)&255);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if addr in [0x47551e,0x475539]:u.reg_write(UC_X86_REG_EAX,int(visibility[u.reg_read(UC_X86_REG_EAX)]));u.reg_write(UC_X86_REG_EIP,addr+size);return
 assert ins.operands[0].type==CS_OP_IMM,(hex(addr),ins.op_str)
 target=ins.operands[0].imm
 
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
form_addr=obj+0x10000;widget=obj+0x14000;visibility={}
for off in [0x574,0x57c,0x584,0x58c,0xa40]:w(form_addr+off,widget+off)
def run(entry,args=b'',eax=0,end=stop):
 global stopped,boundary
 stopped=False;boundary=end;w(sp,stop);u.mem_write(sp+4,args);u.reg_write(UC_X86_REG_ESP,sp);u.reg_write(UC_X86_REG_EAX,eax);u.reg_write(UC_X86_REG_EBX,form_addr);u.reg_write(UC_X86_REG_ESI,0xc2ee28);u.emu_start(entry,stop+1,count=100000);assert stopped
capabilities=[]
for version in [0,1,2,255]:
 for available in [False,True]:
  for bits in [0,1,2,3,255]:
   w(obj+0x20e0,version);u.mem_write(obj+0x2440,bytes([int(available)]));w(obj+0x2408,bits)
   visibility.clear();run(0x4754d0,end=0x47554c)
   idle=version>=2 or available and bool(bits&1)
   assert [visibility[widget+off]for off in [0x574,0x57c,0x584]]==[idle]*3
   run(0x475647,end=0x47569f);contribution=version>=2 or available and bool(bits&2)
   assert visibility[widget+0x58c]==contribution
   capabilities.append([version,available,bits,idle,contribution])
delay=[]
for available in [False,True]:
 for bits in [0,64,255]:
  u.mem_write(obj+0x2440,bytes([int(available)]));w(obj+0x2414,bits)
  run(0x507e88,struct.pack('<I',obj));actual=bool(u.reg_read(UC_X86_REG_EAX));assert actual==(available and bool(bits&64));delay.append([available,bits,actual])
# Execute the numeric setter up to its stored-double assignment, stopping before
# string formatting/real widget operations; then execute its integer getter.
u.mem_write(widget+0x2e0,struct.pack('<d',.01));transitions=[];previous=None;first_gas=None
for raw in range(65536):
 value=raw*.00256
 run(0x8c1c70,struct.pack('<d',value),eax=widget,end=0x8c1d26)
 stored=struct.unpack('<d',u.mem_read(widget+0x2f8,8))[0]
 run(0x8c1a5c,eax=widget);integer=u.reg_read(UC_X86_REG_EAX)
 if integer!=previous:transitions.append([raw,stored,integer]);previous=integer
 if first_gas is None and integer>=30:first_gas=raw
 assert (integer>=30)==(raw>=11522)
assert first_gas==11522
# Non-file-backed delay component. No extended protocol is invented for the
# fitted legacy protocol0; source445 is absent from every serialized schema.
stream=next(f for f in extract(a.exe)['forms']if f['name']=='StreamDati')
delay_component=next(n for n in walk(stream)if n['name']=='TimeDelayOnIdleForSwitchBackToGas')
props=delay_component['properties'];assert props['SerialCode']==445 and props['DataMask']==255 and props['Coeffs']==[1,0,0,10]and props['Precision']==.1 and props['ValueMax']==20
assert 'FileSection'not in props and 'FileKeyName'not in props
schema=json.loads((Path(__file__).resolve().parents[1]/'internal/config/native_model2568d.json').read_text());assert not any(s['record']==445 for f in schema['fields']for s in f['sources'])
import gzip
components=json.load(gzip.open(Path(__file__).resolve().parents[1]/'internal/config/components_model2568d.json.gz','rt'));assert not any(f['source']['record']==445 for p in components['profiles']for f in p['fields'])
def code(start,end):
 for _,v,n,r0 in sections:
  if 0x400000+v<=start<end<=0x400000+v+n:return b[r0+start-0x400000-v:r0+end-0x400000-v]
 raise ValueError(hex(start))
assert code(0x434603,0x434613)==bytes.fromhex('8b90b4050000c7820403000064000000')
assert (0xc2fd20-0xc2fccc)//4==21
report=dict(exe_sha256=sha,scope='Native ordinary-profile radio visibility slices with modelled checkbox/visibility calls; native capability predicates. Numeric double setter through stored value, then native integer getter at every unsigned timing word. No complete GUI, OS or serial operations. Special sequence and partial-petrol flags remain excluded by the supported configuration profile.',capability_columns=['feature_version_21','capabilities_available','capability_byte16','idle_visible','contribution_visible'],capabilities=capabilities,delay_capability_columns=['capabilities_available','capability_byte19','available'],delay_capabilities=delay,delay_component=delay_component,widget_timing_word_count=65536,widget_transition_columns=['first_raw_word','stored_display_double','integer_getter'],widget_transitions=transitions,high_gas_minimum_time_word=first_gas,routines={name:dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(code(start,end)).hexdigest())for name,(start,end)in {'upper_rpm_binding':(0x434603,0x434613),'feature_version_binding':(0x514afb,0x514b1c),'idle_gate':(0x4754d0,0x47554c),'contribution_gate':(0x475647,0x47569f),'widget_integer':(0x8c1a5c,0x8c1a72),'widget_stored_double':(0x8c1c70,0x8c1d26)}.items()})
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print('Verified40 native capability cases,6 delay gates and65536 numeric widget values; gas classification threshold',first_gas)
