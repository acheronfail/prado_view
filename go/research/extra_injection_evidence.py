#!/usr/bin/env python3
"""Verify extra-injection flags, sensitivity timing and recognition threshold.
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
pure={0x4fbfe4,0x5052f0,0x5052a4,0x4f65c0,0x4f6454,0xad711c,0x507eac,0x500f08,0x507b4c,0x500cb0,0x507978,0x500058,0x4ffd10,0x50a990,0x50905c,0x509760,0x507108}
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
 writes.append({'record':flags&255,'width':2 if flags&512 else 1,'value':value,**({'index':u.reg_read(UC_X86_REG_ECX)}if target==0x550b1c else {})})
 if target==0x550b1c:u.reg_write(UC_X86_REG_ESP,esp+4)
 u.reg_write(UC_X86_REG_EAX,1);u.reg_write(UC_X86_REG_EIP,addr+size)
u.hook_add(UC_HOOK_CODE,hook)
u.reg_write(UC_X86_REG_FPCW,0x1272)
u.mem_write(obj+0x3d2,b'\1');u.mem_write(obj+0x20d4,bytes.fromhex('0038340b'));w(obj+0x2358,2560);w(obj+0x235c,0x2480);w(obj+0x2360,0x89)
for i in range(256):w(0xc2fccc+4*i,i)


w(0xc30608,obj)
def run(entry,args=b'',eax=0,edx=0,ecx=0):
 global stopped
 stopped=False;writes.clear();w(sp,stop);u.mem_write(sp+4,args);u.reg_write(UC_X86_REG_ESP,sp);u.reg_write(UC_X86_REG_EAX,eax);u.reg_write(UC_X86_REG_EDX,edx);u.reg_write(UC_X86_REG_ECX,ecx);u.emu_start(entry,stop+1,count=100000);assert stopped
flag_cases=[];cut_cases=[];time_profiles=[];timings=None;recognition=None
contexts=[(flag|extra,diagnosis)for flag in [9344,1152,1168]for diagnosis in [137,129]for extra in [0,512]]
for f1,f2 in contexts:
 for fuel in [0,0x800,0x1000,0x1800]:
  for enabled in [False,True]:
   before=f1|fuel;w(obj+0x235c,before);w(obj+0x2360,f2);w(obj+0x1418,128)
   run(0x500058,eax=obj,edx=2,ecx=int(not enabled))
   after=list(struct.unpack('<2I',u.mem_read(obj+0x235c,8)));assert after==[before&~512 if enabled else before|512,f2]
   assert [v for v in writes if v['record']==3]==[dict(record=3,width=2,value=after)]
   run(0x4ffd10,eax=obj,edx=2);assert bool(u.reg_read(UC_X86_REG_EAX))==(not enabled)
   flag_cases.append([before,f2,enabled,after])
 for f3 in [0,1,2,3,0x1000,0x2000,65534,65535]:
  for f4 in [0,65535]:
   for cut in [False,True]:
    w(obj+0x235c,f1);w(obj+0x2360,f2);w(obj+0x2364,f3);w(obj+0x2368,f4);w(obj+0x1418,128)
    run(0x500f08,eax=obj,edx=0,ecx=int(cut));after=list(struct.unpack('<2I',u.mem_read(obj+0x2364,8)));assert after==[f3|1 if cut else f3&~1,f4]
    assert [v for v in writes if v['record']==192]==[dict(record=192,width=2,value=after)]
    assert list(struct.unpack('<2I',u.mem_read(obj+0x235c,8)))==[f1,f2]
    cut_cases.append([f1,f2,f3,f4,cut,after])
# Separate getter programs avoid stale Unicorn translation when changing code.
get155=tramp;get156=tramp+256
for address,record,index in [(get155,155,1),(get156,156,None)]:
 program=(b'\x68'+struct.pack('<I',index)if index is not None else b'')+b'\x68'+struct.pack('<I',record)+b'\x68'+struct.pack('<I',obj)
 target=0x50905c if index is not None else 0x507eac
 program+=b'\xe8'+struct.pack('<i',target-(address+len(program)+5))+bytes([0x83,0xc4,12 if index is not None else 8])
 program+=b'\xdd\x1d'+struct.pack('<I',tramp+1024)+b'\xc3';u.mem_write(address,program)
for f1,f2 in contexts:
 w(obj+0x235c,f1);w(obj+0x2360,f2);current_timings=[];current_recognition=[]
 for position in range(19):
  for i,n in enumerate([111,222,333]):w(obj+0x266c+4*i,n)
  w(obj+0x2678,444);w(obj+0x1418,128)
  run(0x50a990,struct.pack('<IIId',obj,155,1,position*.2))
  after=list(struct.unpack('<3I',u.mem_read(obj+0x266c,12)))
  assert after[0]==111 and after[2]==333 and struct.unpack('<I',u.mem_read(obj+0x2678,4))[0]==444
  assert [v for v in writes if v['record']==155]==[dict(record=155,width=2,value=after[1],index=1)]
  assert all(v['record']in [155,53]for v in writes)
  run(get155);actual=struct.unpack('<d',u.mem_read(tramp+1024,8))[0];assert abs(actual-after[1]*2560/1000000)<1e-12
  current_timings.append([position,after[1],actual])
 for step in range(1001):
  w(obj+0x2678,444);w(obj+0x1418,128)
  run(0x509760,struct.pack('<IId',obj,156,step/50))
  raw=struct.unpack('<I',u.mem_read(obj+0x2678,4))[0]
  assert [v for v in writes if v['record']==156]==[dict(record=156,width=2,value=raw)]
  assert all(v['record']in [156,53]for v in writes)
  run(get156);actual=struct.unpack('<d',u.mem_read(tramp+1024,8))[0];assert abs(actual-raw*2560/1000000)<1e-12
  current_recognition.append([step*20,raw,actual])
 if timings is None:timings=current_timings;recognition=current_recognition
 assert timings==current_timings and recognition==current_recognition
 time_profiles.append(dict(flag1=f1,flag2=f2,timing_cases=19,recognition_cases=1001,cases_sha256=hashlib.sha256(json.dumps([current_timings,current_recognition],separators=(',',':')).encode()).hexdigest()))
def code(start,end):
 for _,v,n,r in sections:
  if 0x400000+v<=start<end<=0x400000+v+n:return b[r+start-0x400000-v:r+end-0x400000-v]
 raise ValueError(hex(start))
assert code(0x43488b,0x43489b)==bytes.fromhex('8b90100e0000c782040300009c000000')
assert struct.unpack('<d',code(0x474628,0x474630))[0]==.2
control=next(n['properties']for n in walk(form)if n['name']=='TrackBarExtraInj');assert control['Max']==18 and control['PageSize']==1
control=next(n['properties']for n in walk(form)if n['name']=='EditRiconoscimentoExtrainiettate');assert control['MaxValue']==20 and control['Precision']==.02 and control['UnitLabel.Caption']=='ms'
report=dict(exe_sha256=sha,scope='Isolated native flag setters/getter and complete engineering timing setters/getters under12 MAP/diagnosis/sensitivity profiles. Every transport call intercepted. UI binding and slider step statically checked. No UI/OS/serial/firmware operation; visibility and full owner workflow remain separate.',sensitivity=dict(record=3,flag1_mask=512,inverted=True,cases=flag_cases),cut=dict(record=192,flag3_mask=1,cases=cut_cases),timebase=2560,timing=dict(record=155,count=3,index=1,position_bounds=[0,18],milliseconds_per_position=.2,case_columns=['position','raw_word','actual_ms'],cases=timings),recognition=dict(record=156,bounds_ms=[0,20],step_ms=.02,case_columns=['requested_microseconds','raw_word','actual_ms'],cases=recognition),profiles=time_profiles,routines={name:dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(code(start,end)).hexdigest())for name,(start,end)in {'sensitivity_toggle':(0x47469c,0x4746f2),'cut_toggle':(0x479cc0,0x479d60),'slider_minus':(0x4744c8,0x474574),'slider_plus':(0x47457c,0x474628),'recognition_binding':(0x43488b,0x43489b)}.items()})
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print('Verified',len(flag_cases),'sensitivity and',len(cut_cases),'cut transitions;',len(contexts)*1020,'timing conversions with preserved sibling words')
