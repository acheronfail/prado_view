#!/usr/bin/env python3
"""Execute AEB's pressure-axis neighbour checks and native axis setter.
Synthetic ordinary ECU0x38 state. No UI, entrypoint, import, OS or serial code
executes. Every transport call is intercepted; refresh44a550 is never executed.
"""
import argparse,hashlib,json,struct
from pathlib import Path
from unicorn import Uc,UC_ARCH_X86,UC_MODE_32,UC_HOOK_CODE
from unicorn.x86_const import *
from capstone import Cs,CS_ARCH_X86,CS_MODE_32,CS_OP_IMM
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--output',type=Path,required=True);p.add_argument('--all-points',action='store_true');a=p.parse_args()
b=a.exe.read_bytes();sha=hashlib.sha256(b).hexdigest();assert sha=='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
pe=struct.unpack_from('<I',b,60)[0];opt=struct.unpack_from('<H',b,pe+20)[0]
sections=[struct.unpack_from('<4I',b,pe+24+opt+i*40+8)for i in range(struct.unpack_from('<H',b,pe+6)[0])]
u=Uc(UC_ARCH_X86,UC_MODE_32)
for start,size in [(0x400000,0x1200000),(0x3000000,0x100000),(0x4000000,0x100000)]:u.mem_map(start,size)
for _,v,n,r in sections:u.mem_write(0x400000+v,b[r:r+n])
obj=0x3000000;sp=0x4080000;md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True;cache={};writes=[];stopped=None
def w(addr,v):u.mem_write(addr,struct.pack('<I',v&0xffffffff))
def r(addr):return struct.unpack('<I',u.mem_read(addr,4))[0]
for i in range(256):w(0xc2fccc+i*4,i)
w(0xc2ee28,obj+0x8000);w(obj+0x8000,obj);u.mem_write(obj+0x3d2,b'\1');u.mem_write(obj+0x20d4,bytes.fromhex('0038340b'));w(obj+0x2358,2560);w(obj+0x235c,0x2480);w(obj+0x2360,0x89)
u.reg_write(UC_X86_REG_FPCW,0x1272)
pure={0x506358,0x506394,0x5052f0,0x5052a4,0x4fbfe4,0xad711c}
def hook(u,addr,size,_):
 global stopped
 if addr in [0x459278,0x459295]:stopped='accepted'if addr==0x459278 else'rejected';u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic!='call':return
 assert ins.operands[0].type==CS_OP_IMM,(hex(addr),ins.op_str)
 target=ins.operands[0].imm
 if target in pure:return
 assert target==0x550b1c,(hex(addr),hex(target))
 esp=u.reg_read(UC_X86_REG_ESP);flags=u.reg_read(UC_X86_REG_EDX)
 writes.append({'record':flags&255,'index':u.reg_read(UC_X86_REG_ECX),'width':2 if flags&512 else 1,'signed':bool(flags&1024),'value':r(esp)})
 u.reg_write(UC_X86_REG_ESP,esp+4);u.reg_write(UC_X86_REG_EAX,1);u.reg_write(UC_X86_REG_EIP,addr+size)
u.hook_add(UC_HOOK_CODE,hook)
root=Path(__file__).resolve().parent
source=json.loads((root/'pressure_settings_evidence.json').read_bytes());assert source['exe_sha256']==sha
baselines=[v['axis_mbar']for v in source['cases']if (v['low_bar'],v['working_bar'])in[(.5,.95),(.4,1.2),(.4,1.6),(.4,2.2)]]
baselines += [[500,550,600,650,700,750,800,850,900,950,990,1050,1100,1150,1200],[500,550,600,650,700,750,800,850,900,950,1000,1050,1100,1150,1200]]
cases=[];coeff=[(i-7)*111 for i in range(15)]
for axis in baselines:
 for index in (range(15) if a.all_points else [11]):
  left,right=(axis[index-1] if index else 0),(axis[index+1] if index<14 else 65536)
  requests=(sorted({0,1,65535,axis[index]-1,axis[index],axis[index]+1,left-1,left,left+1,right-1,right,right+1,(left+right)//2}) if a.all_points else range(left-1,right+2))
  for requested in requests:
   if not 0<=requested<=65535:continue
   for i,v in enumerate(axis):w(obj+0x1708+4*i,v)
   for i,v in enumerate(coeff):w(obj+0x1744+4*i,v)
   w(obj+0x1418,128);u.mem_write(sp+12,struct.pack('<d',requested/1000))
   u.reg_write(UC_X86_REG_ESP,sp);u.reg_write(UC_X86_REG_EBP,0xc2ee28);u.reg_write(UC_X86_REG_EBX,index);u.reg_write(UC_X86_REG_EDI,0)
   writes.clear();stopped=None;u.emu_start(0x4591c0,0x459296,count=100000);assert stopped
   after=list(struct.unpack('<15I',u.mem_read(obj+0x1708,60)));after_coeff=list(struct.unpack('<15i',u.mem_read(obj+0x1744,60)));assert after_coeff==coeff
   primary=[v for v in writes if v['record']==123]
   if stopped=='accepted':
    assert len(primary)==1 and primary[0]=={'record':123,'index':index,'width':2,'signed':False,'value':after[index]}
    assert all(v==axis[i]for i,v in enumerate(after)if i!=index)
   else:assert not primary and after==axis
   cases.append(dict(axis_mbar=axis,requested_mbar=requested,accepted=stopped=='accepted',stored_mbar=after[index],coefficients_unchanged=True,**({'index':index} if a.all_points else {})))
a.output.write_text(json.dumps({'exe_sha256':sha,'scope':'Native axis-edit neighbour checks4591c0..459278, all requested indices and native setter506394. Synthetic ordinary profile; stopped before UI refresh. Serial writes intercepted. No vehicle validation.','index':'all15'if a.all_points else 11,'bounds':'strictly between neighbours; endpoints have one neighbour; before native millibar truncation','cases':cases},separators=(',',':'))+'\n');print('Verified',len(cases),'native pressure-axis cases with untouched coefficients')
