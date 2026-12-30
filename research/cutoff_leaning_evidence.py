#!/usr/bin/env python3
"""Verify ordinary ECU0x38 cut-off correction136 and injection count137 engineering dispatch.
Hash-checked isolated native code, synthetic inputs, intercepted serial writes.
No entrypoint, GUI, import, OS or actual serial operation can execute.
"""
import argparse,hashlib,json,struct
from pathlib import Path
from unicorn import Uc,UC_ARCH_X86,UC_MODE_32,UC_HOOK_CODE
from unicorn.x86_const import *
from capstone import Cs,CS_ARCH_X86,CS_MODE_32,CS_OP_IMM
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--output',type=Path,required=True);a=p.parse_args()
b=a.exe.read_bytes();sha=hashlib.sha256(b).hexdigest();assert sha=='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
pe=struct.unpack_from('<I',b,60)[0];opt=struct.unpack_from('<H',b,pe+20)[0]
sections=[struct.unpack_from('<4I',b,pe+24+opt+i*40+8)for i in range(struct.unpack_from('<H',b,pe+6)[0])]
u=Uc(UC_ARCH_X86,UC_MODE_32)
for start,size in [(0x400000,0x1200000),(0x3000000,0x100000),(0x4000000,0x100000)]:u.mem_map(start,size)
for _,v,n,r in sections:u.mem_write(0x400000+v,b[r:r+n])
obj=0x3000000;sp=0x4080000;stop=0x300f000;tramp=0x300e000
md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True;cache={};writes=[];stopped=False
pure={0x4fbfe4,0x5052f0,0x5052a4,0xad711c,0x507eac}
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
 assert target in [0x550a1c,0x550b1c],(hex(addr),hex(target))
 esp=u.reg_read(UC_X86_REG_ESP);flags=u.reg_read(UC_X86_REG_EDX)
 value=u.reg_read(UC_X86_REG_ECX)if target==0x550a1c else struct.unpack('<I',u.mem_read(esp,4))[0]
 writes.append({'record':flags&255,'width':2 if flags&512 else 1,'signed':bool(flags&1024),'value':value})
 if target==0x550b1c:u.reg_write(UC_X86_REG_ESP,esp+4)
 u.reg_write(UC_X86_REG_EAX,1);u.reg_write(UC_X86_REG_EIP,addr+size)
u.hook_add(UC_HOOK_CODE,hook)
u.reg_write(UC_X86_REG_FPCW,0x1272)
u.mem_write(obj+0x3d2,b'\1');u.mem_write(obj+0x20d4,bytes.fromhex('0038340b'));w(obj+0x2358,2560);w(obj+0x235c,0x2480);w(obj+0x2360,0x89)
for i in range(256):w(0xc2fccc+4*i,i)
cases=[]
for record in [136,137]:
 getter=tramp+(record-136)*0x100
 program=b'\x68'+struct.pack('<I',record)+b'\x68'+struct.pack('<I',obj)
 program+=b'\xe8'+struct.pack('<i',0x507eac-(getter+len(program)+5))+bytes.fromhex('83c408')
 program+=b'\xe8'+struct.pack('<i',0xad711c-(getter+len(program)+5))+b'\xc3';u.mem_write(getter,program)
 for flag1 in [9344,1152,1168]:
  w(obj+0x235c,flag1)
  for flag2 in [137,129]:
   w(obj+0x2360,flag2)
   for raw in range(256):
    requested=raw-100 if record==136 else raw
    writes.clear();stopped=False;w(obj+0x1418,128);w(sp,stop);u.mem_write(sp+4,struct.pack('<IId',obj,record,requested));u.reg_write(UC_X86_REG_ESP,sp)
    u.emu_start(0x509760,stop+1,count=100000);assert stopped
    primary=[v for v in writes if v['record']==record];assert len(primary)==1 and primary[0]['width']==1 and not primary[0]['signed'] and primary[0]['value']==raw
    stopped=False;w(sp,stop);u.reg_write(UC_X86_REG_ESP,sp);u.emu_start(getter,stop+1,count=100000);assert stopped
    actual=u.reg_read(UC_X86_REG_EAX);actual=actual if actual<0x80000000 else actual-0x100000000;assert requested==actual
    cases.append([flag1,flag2,record,requested,raw,actual])
from extract_dfm import extract
def walk(n):
 yield n
 for c in n.get('children',[]):yield from walk(c)
form=next(f for f in extract(a.exe)['forms']if f['class']=='TFormConfig');controls={n['name']:n['properties']for n in walk(form)if n['name']in ['EditSmagrRientroCutoff','EditNumeroIniettateSmagr']}
percentage=controls['EditSmagrRientroCutoff'];count=controls['EditNumeroIniettateSmagr']
assert percentage['MinValue']==-100 and percentage['MaxValue']==100 and percentage['Precision']==1 and percentage['UnitLabel.Caption']=='%'
assert count['MaxValue']==254 and count['Precision']==1
assert all(c['OnKeyPress']=='EditRifLambdaKeyPress'for c in controls.values())
def code(start,end):
 for _,v,n,r in sections:
  if 0x400000+v<=start<end<=0x400000+v+n:return b[r+start-0x400000-v:r+end-0x400000-v]
 raise ValueError(hex(start))
assert code(0x4345df,0x4345ef)==bytes.fromhex('8b8180090000c7800403000088000000')
assert code(0x4345f1,0x434601)==bytes.fromhex('8b8a88090000c7810403000089000000')
report=dict(exe_sha256=sha,scope='Complete synthetic engineering setters/getters136/137 in six ordinary profiles. All raw byte values, including values outside editor bounds, tested. Serial intercepted; no entrypoint/GUI/OS or vehicle validation. DFM visibility alone does not establish firmware availability.',records={'136':{'file':'Emulazione.SmagrimentoRientroCutoff','unit':'percent','raw_offset':100,'min':-100,'max':100},'137':{'file':'Emulazione.NumeroIniettateSmagrimento','unit':'injections','min':0,'max':254}},case_columns=['flag1','flag2','record','requested','stored','actual'],cases=cases,routines={name:dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(code(start,end)).hexdigest())for name,(start,end)in {'constructor_bindings':(0x4345dd,0x434601),'generic_numeric_handler':(0x44dd4c,0x44de33),'percentage_getter':(0x5089a2,0x5089bc),'percentage_setter':(0x50a2e2,0x50a305)}.items()})
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print('Verified',len(cases),'native cut-off correction/count conversions')
