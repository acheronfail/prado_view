#!/usr/bin/env python3
"""Run only native temperature setters/getters with serial writes intercepted.
Independently recovered sensor curves; --all-sensors covers all21 ordinary
ECU0x38 combinations. No entrypoint, GUI, imports or OS calls execute.
Requires unicorn 2.1.4 and capstone 5.0.9. Output contains no vehicle calibration.
"""
import argparse,hashlib,json,struct
from pathlib import Path
from unicorn import Uc,UC_ARCH_X86,UC_MODE_32,UC_HOOK_CODE
from unicorn.x86_const import *
from capstone import Cs,CS_ARCH_X86,CS_MODE_32,CS_OP_IMM
from extract_dfm import extract
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--output',type=Path,required=True);p.add_argument('--all-sensors',action='store_true');a=p.parse_args()
b=a.exe.read_bytes();sha=hashlib.sha256(b).hexdigest();assert sha=='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
pe=struct.unpack_from('<I',b,60)[0];opt=struct.unpack_from('<H',b,pe+20)[0]
sections=[struct.unpack_from('<4I',b,pe+24+opt+i*40+8)for i in range(struct.unpack_from('<H',b,pe+6)[0])]
def code(start,end):
 for _,va,size,raw in sections:
  if 0x400000+va<=start<end<=0x400000+va+size:return b[raw+start-0x400000-va:raw+end-0x400000-va]
 raise ValueError(hex(start))
def walk(n):
 yield n
 for c in n['children']:yield from walk(c)
form=next(f for f in extract(a.exe)['forms']if f['class']=='TFormConfig')
controls={n['name']:{k:v for k,v in n['properties'].items()if k in ['OnClick','OnKeyPress','Precision','MinValue','MaxValue']}for n in walk(form)if n['name']in ['CheckTempGasBassa','EditTempGasBassa','EditHighTemp']}
assert controls['EditTempGasBassa']['MinValue']==-20 and controls['EditTempGasBassa']['MaxValue']==15
assert controls['EditHighTemp']['MinValue']==110 and controls['EditHighTemp']['MaxValue']==140
assert struct.unpack('<f',code(0x450078,0x45007c))[0]==-40
assert code(0x479e58,0x479e61)==bytes.fromhex('68000044c06a00ba02') # unchecked: -40.0 double
assert code(0x479e73,0x479e7c)==bytes.fromhex('6a006a00ba02000000') # checked: 0.0 double
curve_doc=json.loads((Path(__file__).resolve().parents[1]/'internal/temperature/sensor_curves.json').read_text());assert curve_doc['exe_sha256']==sha
md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True;cache={}
obj=0x3000000;sp=0x4080000;stop=0x300f000;trampoline=0x300e000
pure={0x4fbfe4,0x5052f0,0x5052a4,0x4f6364,0x4f65c0,0x4f61f8,0x4f6454,0xad711c,0x5058c8,0x50594c}
def run(index,celsius,selector=0):
 u=Uc(UC_ARCH_X86,UC_MODE_32)
 for start,size in [(0x400000,0x1200000),(obj,0x100000),(0x4000000,0x100000)]:u.mem_map(start,size)
 for _,va,size,raw in sections:u.mem_write(0x400000+va,b[raw:raw+size])
 def w(addr,v):u.mem_write(addr,struct.pack('<I',v&0xffffffff))
 for array,count,base,step in [(0xb8f240,0xc3060c,0xc30610,0xc30614),(0xb8f308,0xc30620,0xc30624,0xc30628)]:
  names=({0:'default',1:'reducer1',2:'reducer2_38',3:'reducer3',4:'reducer4',5:'reducer5',6:'reducer6'} if array==0xb8f240 else {0:'default',1:'gas1',2:'gas2'})
  sensor=(selector&31)if array==0xb8f240 else(selector>>5)
  curve=curve_doc['curves'][names[sensor]]
  w(count,len(curve['adc']));w(base,curve['base_c']);w(step,curve['step_c'])
  for i,v in enumerate(curve['adc']):w(array+i*4,v)
 for i in range(256):w(0xc2fccc+i*4,i)
 w(obj+0x1418,0x80);u.mem_write(obj+0x3d2,b'\1')
 w(obj+0x20e8,selector);w(obj+0x2358,2560);w(obj+0x235c,0x2480);w(obj+0x2360,0x89)
 u.mem_write(obj+0x20d4,bytes.fromhex('0038340b'))
 u.reg_write(UC_X86_REG_FPCW,0x1272);u.reg_write(UC_X86_REG_ESP,sp);w(sp,stop);u.mem_write(sp+4,struct.pack('<d',celsius));u.reg_write(UC_X86_REG_EAX,obj);u.reg_write(UC_X86_REG_EDX,index)
 writes=[];stopped=False
 def hook(u,addr,size,_):
  nonlocal stopped
  if addr==stop:stopped=True;u.emu_stop();return
  ins=cache.get(addr)
  if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
  if ins.mnemonic!='call':return
  assert ins.operands[0].type==CS_OP_IMM,hex(addr)
  target=ins.operands[0].imm
  if target in pure:return
  assert target==0x550b1c,hex(target)
  esp=u.reg_read(UC_X86_REG_ESP);record=u.reg_read(UC_X86_REG_EDX)
  writes.append({'record':record,'index':u.reg_read(UC_X86_REG_ECX),'value':struct.unpack('<I',u.mem_read(esp,4))[0]})
  u.reg_write(UC_X86_REG_ESP,esp+4);u.reg_write(UC_X86_REG_EAX,1);u.reg_write(UC_X86_REG_EIP,addr+size)
 handle=u.hook_add(UC_HOOK_CODE,hook);u.emu_start(0x50594c,stop+1,count=100000)
 assert stopped and len(writes)==2 and writes[0]['record']==81 and writes[0]['index']==index
 assert writes[1]=={'record':53,'index':0,'value':0}
 raw=struct.unpack('<I',u.mem_read(obj+0x1614+index*4,4))[0];assert raw==writes[0]['value']
 # Getter + native truncation returns the exact integer displayed by AEB.
 program=b'\xb8'+struct.pack('<I',obj)+b'\xba'+struct.pack('<I',index)
 for target in [0x5058c8,0xad711c]:program+=b'\xe8'+struct.pack('<i',target-(trampoline+len(program)+5))
 program+=b'\xe9'+struct.pack('<i',stop-(trampoline+len(program)+5));u.mem_write(trampoline,program)
 stopped=False;u.reg_write(UC_X86_REG_ESP,sp);u.emu_start(trampoline,stop+1,count=100000);assert stopped
 actual=u.reg_read(UC_X86_REG_EAX);actual=actual if actual<0x80000000 else actual-0x100000000
 u.hook_del(handle)
 return dict(index=index,requested_c=celsius,raw=raw,actual_c=actual,**({'selector':selector}if a.all_sensors else{}))
selectors=[r|(g<<5)for r in range(7)for g in range(3)]if a.all_sensors else[0]
cases=[run(index,t,selector)for selector in selectors for index,values in [(1,range(110,141)),(2,[-40,*range(-20,16)])]for t in values]
ranges={'threshold_setter':(0x50594c,0x505a05),'threshold_getter':(0x5058c8,0x505944),'low_toggle':(0x479e34,0x479ec4),'low_refresh':(0x44f4b5,0x44f557),'low_capability':(0x507834,0x507856),'high_capability':(0x507a2c,0x507a4e),'capability_read':(0x550eec,0x550f3e)}
a.output.write_text(json.dumps({'exe_sha256':sha,'scope':('All21 established ordinary ECU0x38 gas/reducer sensor combinations'if a.all_sensors else'Synthetic default gas/reducer curves')+' and ordinary legacy setter mode. 53-bit x87 control0x1272. Serial writes intercepted. Not vehicle validation.','controls':controls,'routines':{n:{'start':hex(s),'end':hex(e),'sha256':hashlib.sha256(code(s,e)).hexdigest()}for n,(s,e)in ranges.items()},'capabilities':{'record':194,'bytes':30,'low_byte':6,'low_mask':2,'high_byte':8,'high_mask':32},'low_toggle':{'disabled_c':-40,'enabled_initial_c':0,'checked_if':'converted threshold > -40'},'cases':cases},indent=2)+'\n');print(f'Verified {len(cases)} native temperature setter/getter cases and indexed writes')
