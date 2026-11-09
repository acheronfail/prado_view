#!/usr/bin/env python3
"""Execute only AEB's low-pressure arithmetic and setters in an isolated emulator.
No EXE entrypoint, imports, UI or serial routines execute. Transport calls are
intercepted; all other CALL targets must belong to the explicit pure whitelist.
Synthetic cases only. Requires unicorn 2.1.4 and capstone 5.0.9.
"""
import argparse, hashlib, json, struct
from pathlib import Path
from unicorn import Uc, UC_ARCH_X86, UC_MODE_32, UC_HOOK_CODE
from unicorn.x86_const import UC_X86_REG_EBP, UC_X86_REG_ESP, UC_X86_REG_EIP, UC_X86_REG_EAX, UC_X86_REG_EDX, UC_X86_REG_ECX, UC_X86_REG_FPCW
from capstone import Cs, CS_ARCH_X86, CS_MODE_32, CS_OP_IMM
from extract_dfm import extract
p=argparse.ArgumentParser(description=__doc__)
p.add_argument('exe',type=Path);p.add_argument('--output',type=Path,required=True);a=p.parse_args()
b=a.exe.read_bytes();digest=hashlib.sha256(b).hexdigest()
assert digest=='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
pe=struct.unpack_from('<I',b,60)[0];opt=struct.unpack_from('<H',b,pe+20)[0]
sections=[struct.unpack_from('<4I',b,pe+24+opt+i*40+8)for i in range(struct.unpack_from('<H',b,pe+6)[0])]
def code(start,end):
 for _,va,size,raw in sections:
  if 0x400000+va<=start<end<=0x400000+va+size:return b[raw+start-0x400000-va:raw+end-0x400000-va]
 raise ValueError(hex(start))
assert struct.unpack('<3d',code(0x47b744,0x47b75c))==(.95,1.176470588235294,1.1)
assert code(0x4fbab2,0x4fbac6)==bytes.fromhex('c781702700009a999999c781742700009999d93f')
assert code(0x4fba8c,0x4fba8e)==bytes.fromhex('33c9')
assert code(0x4fbaa0,0x4fbab0)==bytes.fromhex('898a78270000c7827c27000000000040')
def walk(n):
 yield n
 for c in n['children']:yield from walk(c)
form=next(f for f in extract(a.exe)['forms']if f['class']=='TFormConfig')
control=next(c['properties']for c in walk(form)if c['name']=='EditBassaPressione')
assert abs(control['Precision']-.005)<1e-12
obj=0x3000000;bp=0x4080000
md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True
cache={}
def run(low,working):
 u=Uc(UC_ARCH_X86,UC_MODE_32)
 for start,size in [(0x400000,0x1200000),(obj,0x100000),(0x4000000,0x100000)]:u.mem_map(start,size)
 for _,va,size,raw in sections:u.mem_write(0x400000+va,b[raw:raw+size])
 def w(addr,val):u.mem_write(addr,struct.pack('<I',val&0xffffffff))
 def r(addr):return struct.unpack('<I',u.mem_read(addr,4))[0]
 w(0xc2ee28,obj+0x8000);w(obj+0x8000,obj)
 for i in range(256):w(0xc2fccc+i*4,i)
 u.mem_write(obj+0x3d2,b'\1');w(obj+0x1418,0x80)
 u.mem_write(bp-0x30,struct.pack('<d',working));u.mem_write(bp-0x38,struct.pack('<d',low))
 u.reg_write(UC_X86_REG_EBP,bp);u.reg_write(UC_X86_REG_ESP,bp-0x4000);u.reg_write(UC_X86_REG_FPCW,0x1272)
 writes=[];stopped=False
 pure={0x584b64,0x506394,0x50622c,0xad711c,0x4fbfe4,0x5052f0,0x5052a4}
 def hook(u,addr,size,_):
  nonlocal stopped
  if addr==0x47b70c:stopped=True;u.emu_stop();return
  ins=cache.get(addr)
  if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
  if ins.mnemonic!='call':return
  assert ins.operands[0].type==CS_OP_IMM,hex(addr)
  target=ins.operands[0].imm
  if target in pure:return
  assert target==0x550b1c,hex(target)
  sp=u.reg_read(UC_X86_REG_ESP);flags=u.reg_read(UC_X86_REG_EDX)
  writes.append({'record':flags&255,'width':2 if flags&0x200 else 1,'signed':bool(flags&0x400),'index':u.reg_read(UC_X86_REG_ECX),'value':struct.unpack('<i',u.mem_read(sp,4))[0]})
  u.reg_write(UC_X86_REG_ESP,sp+4);u.reg_write(UC_X86_REG_EAX,1);u.reg_write(UC_X86_REG_EIP,addr+size)
 u.hook_add(UC_HOOK_CODE,hook);u.emu_start(0x47b5cf,0x47b70d,count=100000)
 assert stopped and len(writes)==31 and r(obj+0x1418)==0
 axis=list(struct.unpack('<15I',u.mem_read(obj+0x1708,60)));coeff=list(struct.unpack('<15i',u.mem_read(obj+0x1744,60)))
 for i in range(15):
  assert next(w for w in writes if w['record']==123 and w['index']==i)=={'record':123,'width':2,'signed':False,'index':i,'value':axis[i]}
  assert next(w for w in writes if w['record']==124 and w['index']==i)=={'record':124,'width':2,'signed':True,'index':i,'value':coeff[i]}
 return {'low_bar':low,'working_bar':working,'axis_mbar':axis,'corrections_raw':coeff}
cases=[run(low,working)for working,lows in [(.95,[.4,.5,.505,.54,.6,.8,.945]),(1.2,[.4,.605,.995,1.195]),(1.6,[.4,.795,1.2,1.595]),(2.2,[.4,1.995,2.0])]for low in lows]
ranges={'low_pressure_handler_math':(0x47b5cf,0x47b70c),'pressure_setter':(0x506394,0x50640b),'correction_setter':(0x50622c,0x50633b)}
a.output.write_text(json.dumps({'exe_sha256':digest,'low_pressure_control':control,'ordinary_bounds_bar':[.4,2.0],'bounds_default_native_at':['0x4fba8c','0x4fbaa0','0x4fbab2'],'scope':'Synthetic isolated arithmetic/setter execution; serial calls intercepted. Ordinary signed-word pressure correction mode only. x87 control word 0x1272 (53-bit). Not vehicle validation.','routines':{n:{'start':hex(s),'end':hex(e),'sha256':hashlib.sha256(code(s,e)).hexdigest()}for n,(s,e)in ranges.items()},'cases':cases},indent=2)+'\n')
print(f'Verified {len(cases)} native pressure curves and indexed writes; no serial I/O')
