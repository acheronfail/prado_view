#!/usr/bin/env python3
"""Verify ordinary AEB correction table scales using isolated native helpers.
No entrypoints, UI, imports or serial routines execute. Synthetic data only.
Requires unicorn2.1.4 and capstone5.0.9.
"""
import argparse,hashlib,json,struct
from pathlib import Path
from unicorn import Uc,UC_ARCH_X86,UC_MODE_32,UC_HOOK_CODE
from unicorn.x86_const import *
from capstone import Cs,CS_ARCH_X86,CS_MODE_32,CS_OP_IMM
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--output',type=Path,required=True);p.add_argument('--all-sensors',action='store_true');a=p.parse_args()
b=a.exe.read_bytes();sha=hashlib.sha256(b).hexdigest();assert sha=='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
pe=struct.unpack_from('<I',b,60)[0];opt=struct.unpack_from('<H',b,pe+20)[0]
sections=[struct.unpack_from('<4I',b,pe+24+opt+i*40+8)for i in range(struct.unpack_from('<H',b,pe+6)[0])]
def offset(va):
 for _,v,n,r in sections:
  if 0x400000+v<=va<0x400000+v+n:return r+va-0x400000-v
 raise ValueError(hex(va))
def code(s,e):return b[offset(s):offset(e)]
# Extract the exact LANG_MAIN JSON used by the native cell header at458545.
resource_rva=struct.unpack_from('<I',b,pe+24+112)[0];base=offset(0x400000+resource_rva);language=None
def walk(at,path):
 global language
 nn,ni=struct.unpack_from('<2H',b,base+at+12)
 for i in range(nn+ni):
  ident,target=struct.unpack_from('<2I',b,base+at+16+i*8)
  if ident&0x80000000:
   pos=base+(ident&0x7fffffff);n=struct.unpack_from('<H',b,pos)[0];ident=b[pos+2:pos+2+n*2].decode('utf-16le')
  if target&0x80000000:walk(target&0x7fffffff,path+[ident])
  elif path==[10,'LANG_MAIN']:
   r,n,_,_=struct.unpack_from('<4I',b,base+target);language=b[offset(0x400000+r):offset(0x400000+r)+n]
walk(0,[]);assert language
label=json.loads(language)['LBL'][293];assert label['id']=='LABELOLTRE' and label['eng']=='Over'
obj=0x3000000;sp=0x4080000;stop=0x300f000;tramp=0x300e000;md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True;cache={}
curves=json.loads((Path(__file__).resolve().parents[1]/'internal/temperature/sensor_curves.json').read_text());assert curves['exe_sha256']==sha;curve=curves['curves']['default']
u=Uc(UC_ARCH_X86,UC_MODE_32)
for start,size in [(0x400000,0x1200000),(obj,0x100000),(0x4000000,0x100000)]:u.mem_map(start,size)
for _,v,n,r in sections:u.mem_write(0x400000+v,b[r:r+n])
def w(addr,v):u.mem_write(addr,struct.pack('<I',v&0xffffffff))
for i in range(256):w(0xc2fccc+i*4,i)
for array,count,base_c,step in [(0xb8f240,0xc3060c,0xc30610,0xc30614),(0xb8f308,0xc30620,0xc30624,0xc30628)]:
 w(count,len(curve['adc']));w(base_c,curve['base_c']);w(step,curve['step_c'])
 for i,v in enumerate(curve['adc']):w(array+i*4,v)
u.mem_write(obj+0x3d2,b'\1');u.reg_write(UC_X86_REG_FPCW,0x1272)
pure={0xad711c,0x4fbfe4,0x5052f0,0x5052a4,0x4f61f8,0x4f6454};writes=[];stopped=False

def hook(u,addr,size,_):
 global stopped
 if addr==stop:stopped=True;u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic!='call':return
 assert ins.operands[0].type==CS_OP_IMM,hex(addr)
 target=ins.operands[0].imm
 if target in pure:return
 assert target==0x550b1c,hex(target)
 esp=u.reg_read(UC_X86_REG_ESP);flags=u.reg_read(UC_X86_REG_EDX)
 writes.append({'record':flags&255,'index':u.reg_read(UC_X86_REG_ECX),'width':2 if flags&512 else 1,'signed':bool(flags&1024),'value':struct.unpack('<i',u.mem_read(esp,4))[0]})
 u.reg_write(UC_X86_REG_ESP,esp+4);u.reg_write(UC_X86_REG_EAX,1);u.reg_write(UC_X86_REG_EIP,addr+size)
u.hook_add(UC_HOOK_CODE,hook)
def call(entry,index,value=0,double=False):
 global stopped
 stopped=False;writes.clear();w(obj+0x1418,0x80);w(sp,stop);u.reg_write(UC_X86_REG_ESP,sp);u.reg_write(UC_X86_REG_EAX,obj);u.reg_write(UC_X86_REG_EDX,index);u.reg_write(UC_X86_REG_ECX,value if not double else 0)
 if double:u.mem_write(sp+4,struct.pack('<d',value))
 u.emu_start(entry,stop+1,count=100000);assert stopped
 return u.reg_read(UC_X86_REG_EAX)
coeff=[]
for kind,entry,record,at in [('gas_temperature',0x505ed8,93,0x1660),('reducer_temperature',0x505f70,43,0x16ac)]:
 for index in [0,1,8]:
  for raw in [0,1,99,100,101,199,200,201,255]:
   call(entry,index,raw);actual=struct.unpack('<I',u.mem_read(obj+at+4*index,4))[0]
   assert writes[0]=={'record':record,'index':index,'width':1,'signed':False,'value':actual};assert actual==min(200,raw)
   coeff.append({'kind':kind,'index':index,'requested_percent':raw-100,'raw':actual})
pressure=[]
for value in [-120.0,-99.9,-12.3,-.1,0,.1,12.3,99.9,120.0]:
 call(0x50622c,4,value,double=True);raw=struct.unpack('<i',u.mem_read(obj+0x1744+16,4))[0]
 assert writes[0]=={'record':124,'index':4,'width':2,'signed':True,'value':raw}
 pressure.append({'percent':value,'raw':raw})
axes=[]
selectors=[r|(g<<5)for r in range(7)for g in range(3)]if a.all_sensors else[0]
for selector in selectors:
 w(obj+0x20e8,selector);w(obj+0x2358,2560);w(obj+0x235c,0x2480);w(obj+0x2360,0x89);u.mem_write(obj+0x20d4,bytes.fromhex('0038340b'))
 for array,count,base_c,step in [(0xb8f240,0xc3060c,0xc30610,0xc30614),(0xb8f308,0xc30620,0xc30624,0xc30628)]:
  names=({0:'default',1:'reducer1',2:'reducer2_38',3:'reducer3',4:'reducer4',5:'reducer5',6:'reducer6'}if array==0xb8f240 else{0:'default',1:'gas1',2:'gas2'})
  sensor=(selector&31)if array==0xb8f240 else(selector>>5);selected=curves['curves'][names[sensor]]
  w(count,len(selected['adc']));w(base_c,selected['base_c']);w(step,selected['step_c'])
  for i,v in enumerate(selected['adc']):w(array+i*4,v)
 for raw in range(256):
  for kind,entry,at in [('gas_temperature',0x505ff8,0x1638),('reducer_temperature',0x5060ec,0x1684)]:
   w(obj+at+4,raw);actual=call(entry,1);actual=actual if actual<0x80000000 else actual-0x100000000
   axes.append(dict(kind=kind,raw=raw,display_c=actual,**({'selector':selector}if a.all_sensors else{})))
ranges={'gas_correction_setter':(0x505ed8,0x505f60),'reducer_correction_setter':(0x505f70,0x505ff8),'gas_axis_getter':(0x505ff8,0x506037),'reducer_axis_getter':(0x5060ec,0x50612b),'pressure_setter':(0x50622c,0x50633b),'temperature_over_label':(0x458532,0x45858f)}
a.output.write_text(json.dumps({'exe_sha256':sha,'scope':('All21 ordinary ECU0x38 temperature sensor combinations'if a.all_sensors else'Ordinary legacy signed-word pressure and default temperature curves')+'; native setters/getters with intercepted serial calls. No vehicle validation.','language_sha256':hashlib.sha256(language).hexdigest(),'over_label':{'index':293,'id':label['id'],'eng':label['eng']},'temperature_order':'visible columns0..7 map to stored8..1; column8 is Over and uses coefficient0; axis0/9 are preserved sentinels','routines':{n:{'start':hex(s),'end':hex(e),'sha256':hashlib.sha256(code(s,e)).hexdigest()}for n,(s,e)in ranges.items()},'temperature_coefficients':coeff,'pressure_coefficients':pressure,'temperature_axes':axes},indent=2)+'\n');print(f'Verified {len(coeff)} temperature corrections, {len(pressure)} pressure corrections, {len(axes)} axes and Over label')
