#!/usr/bin/env python3
"""Verify ordinary ECU0x38 changeover temperature dispatch on all gas curves.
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
pure={0x4fbfe4,0x5052f0,0x5052a4,0x4f65c0,0x4f6454,0xad711c,0x507eac}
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
 writes.append({'record':flags&255,'width':2 if flags&512 else 1,'value':value})
 if target==0x550b1c:u.reg_write(UC_X86_REG_ESP,esp+4)
 u.reg_write(UC_X86_REG_EAX,1);u.reg_write(UC_X86_REG_EIP,addr+size)
u.hook_add(UC_HOOK_CODE,hook)
u.reg_write(UC_X86_REG_FPCW,0x1272)
u.mem_write(obj+0x3d2,b'\1');u.mem_write(obj+0x20d4,bytes.fromhex('0038340b'));w(obj+0x2358,2560);w(obj+0x235c,0x2480);w(obj+0x2360,0x89)
for i in range(256):w(0xc2fccc+4*i,i)
# cdecl engineering getter -> native truncation -> integer return.
program=b'\x6a\x0f\x68'+struct.pack('<I',obj)
program+=b'\xe8'+struct.pack('<i',0x507eac-(tramp+len(program)+5))+bytes.fromhex('83c408')
program+=b'\xe8'+struct.pack('<i',0xad711c-(tramp+len(program)+5))+b'\xc3';u.mem_write(tramp,program)
curves=json.loads((Path(__file__).resolve().parents[1]/'internal/temperature/sensor_curves.json').read_text());assert curves['exe_sha256']==sha
cases=[]
for gas,name in enumerate(['default','gas1','gas2']):
 curve=curves['curves'][name];w(obj+0x20e8,gas<<5)
 w(0xc30620,len(curve['adc']));w(0xc30624,curve['base_c']);w(0xc30628,curve['step_c'])
 for i,v in enumerate(curve['adc']):w(0xb8f308+4*i,v)
 for celsius in range(-40,121):
  writes.clear();stopped=False;w(obj+0x1418,128);w(sp,stop);u.mem_write(sp+4,struct.pack('<IId',obj,15,celsius));u.reg_write(UC_X86_REG_ESP,sp)
  u.emu_start(0x509760,stop+1,count=100000);assert stopped
  primary=[v for v in writes if v['record']==15];assert len(primary)==1 and primary[0]['width']==1
  raw=struct.unpack('<I',u.mem_read(obj+0x239c,4))[0];assert primary[0]['value']==raw<=255
  stopped=False;w(sp,stop);u.reg_write(UC_X86_REG_ESP,sp);u.emu_start(tramp,stop+1,count=100000);assert stopped
  actual=u.reg_read(UC_X86_REG_EAX);actual=actual if actual<0x80000000 else actual-0x100000000
  cases.append({'gas_code':gas,'requested_c':celsius,'raw':raw,'actual_c':actual})
a.output.write_text(json.dumps({'exe_sha256':sha,'scope':'Native engineering setter509760 and getter507eac for enum15, ordinary ECU0x38 branch and all three known gas curves. 53-bit x87 control is explicit. Serial calls intercepted; not vehicle validation.','cases':cases},indent=2)+'\n');print('Verified',len(cases),'native changeover temperature dispatch cases')
