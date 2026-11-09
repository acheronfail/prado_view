#!/usr/bin/env python3
"""Verify petrol idle/high-RPM mode write branches, codecs and classification.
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
pure={0x4fbfe4,0x5052f0,0x5052a4,0x4f65c0,0x4f6454,0xad711c,0x507eac,0x500f08,0x507b4c,0x500cb0,0x507978,0x500058,0x4ffd10,0x50a990,0x50905c,0x509760,0x507108}
def w(addr,v):u.mem_write(addr,struct.pack('<I',v&0xffffffff))
def hook(u,addr,size,_):
 global stopped
 if addr in [stop,boundary]:stopped=True;u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic!='call':return
 if addr in [0x45c6d3,0x45c706,0x45c718,0x45c756,0x45c78a,0x45c79c]:
  assert u.reg_read(UC_X86_REG_EDX)&255==1;selected.append(u.reg_read(UC_X86_REG_EAX));u.reg_write(UC_X86_REG_EIP,addr+size);return
 assert ins.operands[0].type==CS_OP_IMM,(hex(addr),ins.op_str)
 target=ins.operands[0].imm
 if target==0x8c1a5c:u.reg_write(UC_X86_REG_EAX,display_values[u.reg_read(UC_X86_REG_EAX)]);u.reg_write(UC_X86_REG_EIP,addr+size);return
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
form_addr=obj+0x10000;widget=obj+0x11000
def r(addr):return struct.unpack('<I',u.mem_read(addr,4))[0]
def run(entry,args=b'',eax=0,edx=0,ecx=0,end=stop,edi=0,esi=0):
 global stopped,boundary
 boundary=end;stopped=False;writes.clear();selected.clear();w(sp,stop);u.mem_write(sp+4,args)
 for reg,value in [(UC_X86_REG_ESP,sp),(UC_X86_REG_EAX,eax),(UC_X86_REG_EDX,edx),(UC_X86_REG_ECX,ecx),(UC_X86_REG_EDI,edi),(UC_X86_REG_ESI,esi)]:u.reg_write(reg,value)
 u.emu_start(entry,stop+1,count=100000);assert stopped

# Execute actual handler write branches through the native flag and numeric
# setters, stopping at the first refresh instruction. UI and exception-frame
# setup calls are intercepted. This does not execute the complete handlers.
cases=[]
for f1 in [9344,1152,1168,9856,1664,1680]:
 for f2 in [1,9,129,137,257,265,385,393]:
  for fuel in [0,0x800,0x1000,0x1800]:
   for entry in [0x474c38,0x474d98]:
    for mode in range(3):
     first=f1|fuel;w(obj+0x235c,first);w(obj+0x2360,f2);w(obj+0x1418,128);w(widget+12,mode)
     for i,n in enumerate([111,222,333,444,555,666,777]):w(obj+0x26b4+4*i,n)
     run(entry,eax=form_addr,edx=widget,end=0x474d34 if entry==0x474c38 else 0x474f48)
     values=[r(obj+0x26b4+4*i)for i in range(7)]
     if entry==0x474c38:
      flags=f2|256 if mode==2 else f2&~256
      expected=[111,222,333,444,0 if mode==0 else 1100,666,777]
      primary=[dict(record=3,width=2,value=[first,flags]),dict(record=161,width=2,value=expected[4],index=0)]
     else:
      flags=f2|128 if mode==2 else f2&~128
      expected=[111,781 if mode==2 else 0,333,11719 if mode==0 else 5859,555,8500 if mode==0 else 4500,9000]
      primary=[dict(record=3,width=2,value=[first,flags]),dict(record=161,width=2,value=expected[5],index=1),dict(record=160,width=2,value=expected[1],index=1),dict(record=160,width=2,value=expected[3],index=3),dict(record=100,width=2,value=9000)]
     assert values==expected and r(obj+0x235c)==first and r(obj+0x2360)==flags
     assert [v for v in writes if v['record']!=53]==primary
     assert [v for v in writes if v['record']==53]==[dict(record=53,width=1,value=0,index=0)]
     cases.append([first,f2,'idle'if entry==0x474c38 else 'high',mode,flags,values])

# Native refresh classification, including noncanonical combinations. Widget
# integer display getters and radio setters are modelled; native bool getters
# and the capability predicate execute. No mode is inferred just from defaults.
widgets={off:widget+0x100+off for off in [0x574,0x584,0x57c,0x580,0x588,0x58c,0x590,0x5a8,0x5a4]}
for off,pointer in widgets.items():w(form_addr+off,pointer)
classification=[]
for f2 in [1,9,129,137,257,265,385,393]:
 for idle in [0,1,1100,2000]:
  for rpm in [100,4500,8499,8500,9000]:
   for timing in [0,15,29,30,31]:
    w(obj+0x2360,f2);display_values={widgets[0x580]:idle,widgets[0x5a8]:rpm,widgets[0x5a4]:timing}
    run(0x45c6a8,edi=form_addr,esi=0xc2ee28,end=0x45c7a2)
    low=2 if f2&256 and idle else 0 if not(f2&256)and not idle else 1
    high=2 if f2&128 else 0 if rpm>=8500 and timing>=30 else 1
    assert selected==[widgets[[0x574,0x57c,0x584][low]],widgets[[0x588,0x590,0x58c][high]]]
    classification.append([f2,idle,rpm,timing,low,high])

# Engineering conversion and getters at every DFM step for the four timing
# indices, plus RPM boundaries. Transport operations remain intercepted.
getters={}
for record,index in [(160,i)for i in range(4)]+[(161,0),(161,1),(100,None)]:
 address=tramp+64*len(getters)
 program=(b'\x68'+struct.pack('<I',index)if index is not None else b'')+b'\x68'+struct.pack('<I',record)+b'\x68'+struct.pack('<I',obj)
 target=0x50905c if index is not None else 0x507eac
 program+=b'\xe8'+struct.pack('<i',target-(address+len(program)+5))+bytes([0x83,0xc4,12 if index is not None else 8])+b'\xdd\x1d'+struct.pack('<I',tramp+1024)+b'\xc3'
 u.mem_write(address,program);getters[record,index]=address
timings=[];rpm_cases=[]
for index in range(4):
 for step in range(3001):
  for i,n in enumerate([111,222,333,444]):w(obj+0x26b4+4*i,n)
  run(0x50a990,struct.pack('<IIId',obj,160,index,step/100));raw=r(obj+0x26b4+4*index)
  assert [r(obj+0x26b4+4*i)for i in range(4)if i!=index]==[n for i,n in enumerate([111,222,333,444])if i!=index]
  assert [v for v in writes if v['record']==160]==[dict(record=160,width=2,value=raw,index=index)]
  run(getters[160,index]);actual=struct.unpack('<d',u.mem_read(tramp+1024,8))[0];assert abs(actual-raw*.00256)<1e-12
  timings.append([index,step,raw,actual])
for record,index,offset in [(161,0,0x26c4),(161,1,0x26c8),(100,None,0x26cc)]:
 for requested in [0,1,100,1099,1100,2000,4500,8499,8500,9000,65535]:
  args=struct.pack('<IIId',obj,record,index,requested)if index is not None else struct.pack('<IId',obj,record,requested)
  run(0x50a990 if index is not None else 0x509760,args);assert r(obj+offset)==requested
  run(getters[record,index]);actual=struct.unpack('<d',u.mem_read(tramp+1024,8))[0];assert actual==requested
  rpm_cases.append([record,index,requested,actual])

def code(start,end):
 for _,v,n,r0 in sections:
  if 0x400000+v<=start<end<=0x400000+v+n:return b[r0+start-0x400000-v:r0+end-0x400000-v]
 raise ValueError(hex(start))
controls={}
for name in ['RadioGas','RadioRientro','RadioBenzina','RadioGasAltiGiri','RadioBenzinaAltiGiri','RadioContributoAltiGiri','EditGiriMinimoPerBenzina','EditGiriPerBenzina','EditGiriSupBenzina']+['EditTempoBenzina'+str(i)for i in range(4)]:
 props=next(n['properties']for n in walk(form)if n['name']==name)
 controls[name]={k:props[k]for k in ['Tag','MinValue','MaxValue','Precision','UnitLabel.Caption','OnClick','OnKeyPress']if k in props}
assert [controls[n].get('Tag',0)for n in ['RadioGas','RadioRientro','RadioBenzina']]==[0,1,2]
assert [controls[n].get('Tag',0)for n in ['RadioGasAltiGiri','RadioBenzinaAltiGiri','RadioContributoAltiGiri']]==[0,1,2]
def fingerprint(value):return hashlib.sha256(json.dumps(value,separators=(',',':')).encode()).hexdigest()
report=dict(exe_sha256=sha,scope='Synthetic native mode write branches only, stopping before widget refresh; complete native refresh mode-classification slice with modelled widget values; native engineering setters/getters. No actual application, OS, serial or firmware operation. These flag contexts are research inputs, not production compatibility approval.',flag2_masks=dict(high_contribution=128,idle_petrol=256),mode_names=dict(idle=['gas','return','petrol'],high=['gas','petrol','contribution']),mode_case_columns=['flag1','flag2','family','tag','result_flag2','result_160_0_1_2_3_161_0_1_100'],mode_cases=cases,classification_columns=['flag2','idle_rpm','high_rpm_integer_display','high_time_integer_display','idle_tag','high_tag'],classification_cases=classification,timing_columns=['index','requested_hundredths_ms','raw_word','actual_ms'],timing_cases=timings,rpm_columns=['record','index','requested_rpm','actual_rpm'],rpm_cases=rpm_cases,controls=controls,routines={name:dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(code(start,end)).hexdigest())for name,(start,end)in {'idle_write_branch':(0x474c38,0x474d34),'high_write_branch':(0x474d98,0x474f48),'classification':(0x45c6a8,0x45c7a2),'rpm_enter':(0x45c328,0x45c38c),'time_enter':(0x45c38c,0x45c3e6)}.items()})
# Keep compact public evidence. The retained timing table covers one index;
# every other index must have the identical requested/raw/actual mapping.
table=[row[1:]for row in timings if row[0]==0]
assert all([row[1:]for row in timings if row[0]==index]==table for index in range(4))
report['mode_case_count']=len(cases);report['mode_cases_sha256']=fingerprint(cases)
report['mode_cases']=[row for row in cases if row[0]==9344 and row[1]==137]
report['classification_case_count']=len(classification);report['classification_cases_sha256']=fingerprint(classification)
report['timing_case_count']=len(timings);report['timing_columns']=report['timing_columns'][1:]
report['timing_cases']=table;report['timing_index_fingerprints']=[dict(index=index,cases_sha256=fingerprint([row[1:]for row in timings if row[0]==index]))for index in range(4)]
report['codec_profile']=dict(flag1=r(obj+0x235c),flag2=r(obj+0x2360),timebase=r(obj+0x2358))
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n')
print('Verified',len(cases),'mode write branches,',len(classification),'classification cases,',len(timings),'timing conversions and',len(rpm_cases),'RPM conversions')



