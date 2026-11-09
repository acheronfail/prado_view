#!/usr/bin/env python3
"""Verify ordinary ECU0x38 acceleration response and idle-entry leaning dispatch.
Hash-checked isolated native code, synthetic inputs, intercepted serial writes.
No entrypoint, GUI, import, OS or actual serial operation can execute.
"""
import argparse,hashlib,json,struct
from pathlib import Path
from unicorn import Uc,UC_ARCH_X86,UC_MODE_32,UC_HOOK_CODE
from unicorn.x86_const import *
from capstone import Cs,CS_ARCH_X86,CS_MODE_32,CS_OP_IMM
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--output',type=Path,required=True);p.add_argument('--cutoff',action='store_true');a=p.parse_args()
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
for flag2 in [0x89,0x81]:
 w(obj+0x2360,flag2)
 for record,values in [(116,range(-50,51)),(180,range(100))]+([(106,range(256))]if a.cutoff else[]):
  getter=tramp+{116:0,180:0x100,106:0x200}[record]
  # Getter -> native truncation -> signed integer result.
  program=b'\x68'+struct.pack('<I',record)+b'\x68'+struct.pack('<I',obj)
  program+=b'\xe8'+struct.pack('<i',0x507eac-(getter+len(program)+5))+bytes.fromhex('83c408')
  program+=b'\xe8'+struct.pack('<i',0xad711c-(getter+len(program)+5))+b'\xc3';u.mem_write(getter,program)
  for requested in values:
   writes.clear();stopped=False;w(obj+0x1418,128);w(sp,stop);u.mem_write(sp+4,struct.pack('<IId',obj,record,requested));u.reg_write(UC_X86_REG_ESP,sp)
   u.emu_start(0x509760,stop+1,count=100000);assert stopped
   primary=[v for v in writes if v['record']==record];assert len(primary)==1 and primary[0]['width']==1
   stored=primary[0]['value'];stored=stored if stored<0x80000000 else stored-0x100000000
   assert primary[0]['signed']==(record==116)
   stopped=False;w(sp,stop);u.reg_write(UC_X86_REG_ESP,sp);u.emu_start(getter,stop+1,count=100000);assert stopped
   actual=u.reg_read(UC_X86_REG_EAX);actual=actual if actual<0x80000000 else actual-0x100000000
   assert requested==stored==actual
   cases.append(dict(flag2=flag2,record=record,requested=requested,stored=stored,actual=actual))
# Widget limits and toggle defaults come from the hash-checked form/code.
from extract_dfm import extract
def walk(n):
 yield n
 for c in n.get('children',[]):yield from walk(c)
form=next(f for f in extract(a.exe)['forms']if f['class']=='TFormConfig');controls={n['name']:n['properties']for n in walk(form)if n['name']in['TrackBarArricchimento','EditSmagrimentoMin']}
assert controls['TrackBarArricchimento']['Min']==-50 and controls['TrackBarArricchimento']['Max']==50
assert controls['EditSmagrimentoMin']['MinValue']==1 and controls['EditSmagrimentoMin']['MaxValue']==99 and controls['EditSmagrimentoMin']['Precision']==1
def code(start,end):
 for _,v,n,r in sections:
  if 0x400000+v<=start<end<=0x400000+v+n:return b[r+start-0x400000-v:r+end-0x400000-v]
 raise ValueError(hex(start))
assert code(0x476b5c,0x476b6b)==bytes.fromhex('68000018406a0068b40000008b0951')
assert code(0x476b7a,0x476b86)==bytes.fromhex('6a006a0068b40000008b1052')
extra={}
if a.cutoff:
 from extract_dfm import extract
 form=next(f for f in extract(a.exe)['forms']if f['class']=='TFormConfig')
 controls={n['name']:n['properties']for n in walk(form)if n['name']in['EditNumeroInjBenzinaCutoff','CheckRientroCutOffBenzina','LabelNumeroInjBenzinaCutoff']}
 widget=controls['EditNumeroInjBenzinaCutoff']
 assert widget['Precision']==1 and widget['MaxValue']==255 and widget['OnKeyPress']=='EditNumeroInjBenzinaCutoffKeyPress'
 assert controls['CheckRientroCutOffBenzina']['OnClick']=='CheckRientroCutOffBenzinaClick'
 # Runtime translation overrides the stale Italian design-time "Tempo" caption.
 lang=json.JSONDecoder().raw_decode(b[b.index(b'{\r\n    "LBL"'):].decode('utf-8',errors='replace'))[0]['LBL']
 assert lang[1033]['id']=='LABELNUMINJRIENTROBENZCUTOFF' and lang[1033]['eng']=='Injections for petrol switch-back'
 assert lang[1034]['id']=='CHECKTRANSITORIORIENTROCUTOFF'
 assert code(0x44659c,0x4465a1)==bytes.fromhex('6809040000')
 assert code(0x4465cb,0x4465d1)==bytes.fromhex('8b83a00f0000')
 assert code(0x4465f8,0x4465fd)==bytes.fromhex('680a040000')
 assert code(0x446627,0x44662d)==bytes.fromhex('8b83980f0000')
 assert code(0x48859f,0x4885a4)==bytes.fromhex('be01000000')
 assert code(0x4885b3,0x4885b5)==bytes.fromhex('33f6')
 assert code(0x4885e8,0x4885ed)==bytes.fromhex('6a6a8b0951')
 extra={'cutoff':{'record':106,'file':'Emulazione.Prt0012','unit':'injections','enabled':1,'disabled':0,'max':255,'translated_label':{k:lang[1033][k]for k in ['id','eng','ita']},'translated_toggle':{k:lang[1034][k]for k in ['id','eng','ita']},'design_caption':controls['LabelNumeroInjBenzinaCutoff']['Caption'],'routines':{name:{'start':hex(start),'end':hex(end),'sha256':hashlib.sha256(code(start,end)).hexdigest()}for name,(start,end)in {'translation':(0x446594,0x446632),'checkbox':(0x488588,0x48861c),'numeric_enter':(0x48861c,0x488691),'refresh':(0x45c576,0x45c5f5)}.items()}}}
a.output.write_text(json.dumps({'exe_sha256':sha,'scope':'Complete native engineering setters/getters for116(signed response),180(idle leaning)'+(',106(cutoff petrol injections)'if a.cutoff else'')+', both master-diagnosis states. Native widget bounds and toggle defaults checked. Serial calls intercepted; no UI/OS/entrypoint; no vehicle validation.','idle_toggle':{'enabled':6,'disabled':0},'cases':cases,**extra},indent=2)+'\n');print('Verified',len(cases),'native transient setter/getter cases')
