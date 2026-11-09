#!/usr/bin/env python3
"""Verify native pressure calibration numeric conversion and indexed writes.
Synthetic widget/core state; all transport, display and finalisation intercepted.
No original application, GUI, import, OS or serial entrypoint executes.
"""
import argparse,hashlib,json,struct
from pathlib import Path
from extract_dfm import extract
from unicorn import Uc,UC_ARCH_X86,UC_MODE_32,UC_HOOK_CODE
from unicorn.x86_const import *
from capstone import Cs,CS_ARCH_X86,CS_MODE_32,CS_OP_IMM
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--output',type=Path,required=True);a=p.parse_args();b=a.exe.read_bytes();sha=hashlib.sha256(b).hexdigest();assert sha=='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
pe=struct.unpack_from('<I',b,60)[0];opt=struct.unpack_from('<H',b,pe+20)[0];sections=[struct.unpack_from('<4I',b,pe+24+opt+i*40+8)for i in range(struct.unpack_from('<H',b,pe+6)[0])]
def code(start,end):
 for _,v,n,r in sections:
  if 0x400000+v<=start<end<=0x400000+v+n:return b[r+start-0x400000-v:r+end-0x400000-v]
 raise ValueError(hex(start))
def walk(n):
 yield n
 for c in n.get('children',[]):yield from walk(c)
form=next(f for f in extract(a.exe)['forms']if f['class']=='TFormConfig');controls={n['name']:n['properties']for n in walk(form)}
widgets=[('EditOffset',2,-2000,2000,'mbar'),('EditPendenza',3,0,2000,'mbar/V'),('EditOffsetDiff',4,-2000,2000,'mbar'),('EditPendenzaDiff',5,0,3000,'mbar/V')]
for name,tag,low,high,unit in widgets:
 props=controls[name];assert props['Tag']==tag and props['Precision']==1 and props['MaxValue']==high and props.get('MinValue',0)==low and props['UnitLabel.Caption']==unit and props['OnKeyPress']=='EditOffsetKeyPress'
u=Uc(UC_ARCH_X86,UC_MODE_32)
for start,size in [(0,4096),(0x400000,0x1200000),(0x3000000,0x100000),(0x4000000,0x100000)]:u.mem_map(start,size)
for _,v,n,r0 in sections:u.mem_write(0x400000+v,b[r0:r0+n])
obj=0x3000000;widget=obj+0x10000;key=obj+0x11000;sp=0x4080000;stop=obj+0x12000
w=lambda addr,n:u.mem_write(addr,struct.pack('<I',n&0xffffffff));r=lambda addr:struct.unpack('<I',u.mem_read(addr,4))[0]
w(0xc2ee28,obj+0x13000);w(obj+0x13000,obj);w(0xc30608,obj);w(0xc2feac,120);u.mem_write(obj+0x3d2,b'\1');w(obj+0x1418,128);w(obj+0x235c,9344);w(obj+0x2360,137)
for i in range(256):w(0xc2fccc+4*i,i)
u.mem_write(widget+0x2e0,struct.pack('<d',1));u.reg_write(UC_X86_REG_FPCW,0x1272)
md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True;cache={};boundary=stop;writes=[];finals=[];shown=[]
pure={0x8c1a5c,0x8c1e1c,0xad6eac,0xad70e4,0xad6dbc,0xad711c,0x503860,0x503844,0x4fbfe4,0x5052f0,0x5052a4}
def hook(u,addr,size,_):
 if addr==boundary:u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic!='call':return
 assert ins.operands[0].type==CS_OP_IMM,(hex(addr),ins.op_str)
 target=ins.operands[0].imm
 if target in pure:return
 if target==0xadc010:pass
 elif target==0x8c1a78:shown.append(u.reg_read(UC_X86_REG_EDX))
 elif target==0x4fd5ac:finals.append(True)
 elif target==0x550b1c:
  esp=u.reg_read(UC_X86_REG_ESP);writes.append(dict(record=u.reg_read(UC_X86_REG_EDX)&255,index=u.reg_read(UC_X86_REG_ECX),value=r(esp)));u.reg_write(UC_X86_REG_ESP,esp+4);u.reg_write(UC_X86_REG_EAX,1)
 else:raise AssertionError((hex(addr),hex(target)))
 u.reg_write(UC_X86_REG_EIP,addr+size)
u.hook_add(UC_HOOK_CODE,hook)
def run(entry,eax=widget,edx=0,ecx=0,args=b'',end=stop):
 global boundary
 boundary=end;w(sp,stop);u.mem_write(sp+4,args)
 for reg,n in [(UC_X86_REG_ESP,sp),(UC_X86_REG_EAX,eax),(UC_X86_REG_EDX,edx),(UC_X86_REG_ECX,ecx)]:u.reg_write(reg,n)
 u.emu_start(entry,0xffffffff,count=100000);assert u.reg_read(UC_X86_REG_EIP)==boundary
profiles=[];handler=[]
for name,tag,low,high,unit in widgets:
 raw=[]
 for value in range(low,high+1):
  run(0x8c1c70,args=struct.pack('<d',value),end=0x8c1d26)
  assert struct.unpack('<d',u.mem_read(widget+0x2f8,8))[0]==value
  run(0x8c1a5c);stored=u.reg_read(UC_X86_REG_EAX);stored=stored-0x100000000 if stored>=0x80000000 else stored
  assert stored==(value+1 if value<0 else value),(name,value,stored)
  raw.append(stored)
 profiles.append(dict(name=name,tag=tag,min=low,max=high,unit=unit,stored=raw))
 for value in sorted({low,low+1,-108,-1,0,1,high-1,high}&set(range(low,high+1))):
  for keycode in [13,27]:
   for i,n in enumerate([101,501,123,567,-108,542]):w(obj+0x1e6c+4*i,n)
   w(obj+0x1418,128);w(widget+0xc,tag);u.mem_write(widget+0x2f8,struct.pack('<d',value));u.mem_write(key,struct.pack('<H',keycode));writes.clear();finals.clear();shown.clear();run(0x454cb4,edx=widget,ecx=key)
   expected=value+1 if value<0 else value
   if keycode==27:assert not writes and not finals
   else:
    assert writes==[dict(record=120,index=tag,value=expected&0xffffffff),dict(record=53,index=0,value=0)] and shown==[expected&0xffffffff]and len(finals)==1,(tag,value,writes,shown,finals)
    assert [r(obj+0x1e6c+4*i)for i in range(6)]==[(expected if i==tag else n)&0xffffffff for i,n in enumerate([101,501,123,567,-108,542])]
    assert r(obj+0x235c)==9344 and r(obj+0x2360)==137
   handler.append(dict(tag=tag,requested=value,key=keycode,writes=list(writes)))
report=dict(exe_sha256=sha,scope=__doc__,bounds_source='Installed DFM; absent MinValue uses zero. Numeric setter through stored double and actual integer getter; full indexed handler with display/finalisation intercepted.',profiles=profiles,handler=handler,routines={n:dict(start=hex(x),end=hex(y),sha256=hashlib.sha256(code(x,y)).hexdigest())for n,x,y in [('handler',0x454cb4,0x454d0a),('integer_getter',0x8c1a5c,0x8c1a72),('quantization',0x8c1c70,0x8c1d26),('calibration_setter',0x503860,0x5038c0)]})
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print('Verified',sum(len(x['stored'])for x in profiles),'numeric conversions and',len(handler),'complete handler cases')
