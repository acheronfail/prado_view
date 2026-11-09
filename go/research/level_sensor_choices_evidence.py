#!/usr/bin/env python3
"""Execute isolated installed-personalisation lookups and level dropdown builder.
Hash-checked EXE/DLL, synthetic UI, guarded pure DLL helpers. No DLL entrypoint,
application, import, OS or serial call executes. Names below are display literals
or the two established translated generic labels, not physical sensor detection.
"""
import argparse, hashlib, json, struct
from pathlib import Path
from unicorn import Uc,UC_ARCH_X86,UC_MODE_32,UC_HOOK_CODE
from unicorn.x86_const import *
from capstone import Cs,CS_ARCH_X86,CS_MODE_32,CS_OP_IMM
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('dll',type=Path);p.add_argument('--output',type=Path,required=True);a=p.parse_args()
def binary(path,expected):
 data=path.read_bytes();assert hashlib.sha256(data).hexdigest()==expected
 pe=struct.unpack_from('<I',data,60)[0];opt=struct.unpack_from('<H',data,pe+20)[0]
 sections=[struct.unpack_from('<4I',data,pe+24+opt+i*40+8)for i in range(struct.unpack_from('<H',data,pe+6)[0])]
 def code(start,end):
  for _,v,n,r in sections:
   if 0x400000+v<=start<end<=0x400000+v+n:return data[r+start-0x400000-v:r+end-0x400000-v]
  raise ValueError(hex(start))
 u=Uc(UC_ARCH_X86,UC_MODE_32)
 for addr,size in [(0,4096),(0x400000,0x1200000),(0x3000000,0x100000),(0x4000000,0x100000)]:u.mem_map(addr,size)
 for _,v,n,r in sections:u.mem_write(0x400000+v,data[r:r+n])
 return data,u,code
exe_sha='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433';dll_sha='eb7d1200b034f555bbd8e9c3b14d275e20e7d4847b32bfad25efbe806da2ad1e'
_,dll,dcode=binary(a.dll,dll_sha);_,u,code=binary(a.exe,exe_sha)
md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True
sp=0x4080000;stop=0x300f000
w=lambda vm,addr,value:vm.mem_write(addr,struct.pack('<I',value))
r=lambda vm,addr:struct.unpack('<I',vm.mem_read(addr,4))[0]
def dll_guard(vm,addr,size,_):
 ins=next(md.disasm(bytes(vm.mem_read(addr,size)),addr))
 assert (0x401614<=addr<0x4017e2 or 0x4017e4<=addr<0x401817 or 0x422944<=addr<0x422995),hex(addr)
 if ins.mnemonic=='call':assert ins.operands[0].type==CS_OP_IMM and ins.operands[0].imm in [0x401614,0x401648,0x422944],(hex(addr),ins.op_str)
dll.hook_add(UC_HOOK_CODE,dll_guard)
def lookup(entry,args=b''):
 w(dll,sp,stop);dll.mem_write(sp+4,args);dll.reg_write(UC_X86_REG_ESP,sp);dll.emu_start(entry,stop,count=100000)
 assert dll.reg_read(UC_X86_REG_EIP)==stop
 return dll.reg_read(UC_X86_REG_EAX)
assert bytes(dll.mem_read(0x5071a8,22))==bytes(22)
lookup(0x40169c)
assert bytes(dll.mem_read(0x5071a8,22))==bytes(22)
queries=['','AEB','4ZL0CAY7','8BWA40P3','V90DS758','800000','1']
for query in queries:
 dll.mem_write(0x3000000,query.encode()+b'\0');assert lookup(0x4017e4,struct.pack('<I',0x3000000))==0
assert lookup(0x401814)==0
assert code(0xb5d526,0xb5d533)==b'_GetPersData\0'
assert code(0xb5d54c,0xb5d55c).startswith(b'_GetSubCliCode\0')
obj=0x3000000;form=obj+0x10000;frame=sp-0x100;listptr=obj+0x14000;items=[]
for i,text in enumerate(['Non-standard','Non-standard inverted']):u.mem_write(obj+0x15000+i*64,text.encode()+b'\0')
w(u,0xc2ee28,obj+0x13000);w(u,obj+0x13000,obj);u.mem_write(obj+0x20d5,b'\x38');w(u,frame-0x7d8,listptr)
cache={};observed=[]
def zstr(ptr):return bytes(u.mem_read(ptr,128)).split(b'\0')[0].decode('cp1252')
def guard(vm,addr,size,_):
 if addr==0x441a89:vm.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(vm.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic!='call':return
 esp=vm.reg_read(UC_X86_REG_ESP)
 if ins.operands[0].type!=CS_OP_IMM:
  if ins.op_str=='dword ptr [0xb5d240]':vm.reg_write(UC_X86_REG_EAX,0)
  elif ins.op_str=='dword ptr [0xb5d24c]':vm.reg_write(UC_X86_REG_EAX,0)
  elif ins.op_str in ['dword ptr [edi + 0x40]','dword ptr [edx + 0x40]']:
   assert vm.reg_read(UC_X86_REG_EAX)==listptr
   items.append(dict(index=vm.reg_read(UC_X86_REG_ECX),name=zstr(vm.reg_read(UC_X86_REG_EDX))))
  else:raise ValueError((hex(addr),ins.op_str))
  vm.reg_write(UC_X86_REG_EIP,addr+size);return
 target=ins.operands[0].imm
 if target==0x5079e4:return
 if target in [0x41208c,0x432b30,0x432ba8,0x432c98]:
  out=r(vm,esp);w(vm,out,0);vm.reg_write(UC_X86_REG_EAX,out)
 elif target in [0x404718,0xae1438]:pass
 elif target==0xae11b4:
  out,ptr=r(vm,esp),r(vm,esp+4);w(vm,out,ptr);vm.reg_write(UC_X86_REG_EAX,out)
 elif target==0x4046e8:vm.reg_write(UC_X86_REG_EAX,r(vm,esp))
 elif target==0x8d795c:
  out,key=r(vm,esp),r(vm,esp+8);assert key in [156,157];w(vm,out,obj+0x15000+(key-156)*64)
 else:raise ValueError((hex(addr),hex(target)))
 observed.append(hex(target));vm.reg_write(UC_X86_REG_EIP,addr+size)
u.hook_add(UC_HOOK_CODE,guard)
cases=[]
for available in [False,True]:
 for bits in [0,1,4,255]:
  items.clear();u.mem_write(obj+0x2440,bytes([int(available)]));w(u,obj+0x23e8,bits)
  for reg,value in [(UC_X86_REG_EBP,frame),(UC_X86_REG_ESP,frame-0x900),(UC_X86_REG_EBX,form),(UC_X86_REG_ESI,obj+0x16000)]:u.reg_write(reg,value)
  u.emu_start(0x441343,stop,count=20000);assert u.reg_read(UC_X86_REG_EIP)==0x441a89
  expected=[0]+([5]if available and bits&4 else[])+[1,14,15]
  assert [x['index']for x in items]==expected,items
  cases.append(dict(available194=available,byte8=bits,items=list(items)))
report=dict(exe_sha256=exe_sha,dll_sha256=dll_sha,scope='Guarded pure installed Resources.dll InitPers/GetPersData/GetSubCliCode; complete native level dropdown construction441343..441a89 on model38. DLL entrypoint/import/OS/serial never executes. String/UI/translation boundaries modelled. Alternate personalisations and model32 choices remain separate.',installed_personalisation=dict(empty_program_after_init=True,get_pers_data_results=[dict(query=q,result=False)for q in queries],subclient_code=0),cases=cases,routines={name:dict(start=hex(start),end=hex(end),sha256=hashlib.sha256((dcode if source=='dll' else code)(start,end)).hexdigest())for name,(source,start,end)in {'dropdown':('exe',0x441343,0x441a89),'cartesio_capability':('exe',0x5079e4,0x507a06),'dll_init':('dll',0x40169c,0x4017e2),'dll_pers_data':('dll',0x4017e4,0x4017fe),'dll_subclient':('dll',0x401814,0x401817),'dll_substring':('dll',0x422944,0x422995)}.items()})
a.output.write_text(json.dumps(report,indent=2)+'\n');print('Verified installed DLL lookups and',len(cases),'native model38 dropdown profiles')
