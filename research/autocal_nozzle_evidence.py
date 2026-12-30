#!/usr/bin/env python3
"""Isolate product-gated legacy AutoCal nozzle-message routing.
Factory resource decoding and bounded EXE branch only; all GUI/import/string
boundaries are intercepted. No entrypoint, actual serial, GUI or OS executes.
"""
import argparse,hashlib,json,struct
from pathlib import Path
from unicorn import Uc,UC_ARCH_X86,UC_MODE_32,UC_HOOK_CODE
from unicorn.x86_const import *
from capstone import Cs,CS_ARCH_X86,CS_MODE_32,CS_OP_IMM
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('dll',type=Path);p.add_argument('--output',type=Path,required=True);a=p.parse_args()
exe=a.exe.read_bytes();dll=a.dll.read_bytes();sha=hashlib.sha256(exe).hexdigest();dllsha=hashlib.sha256(dll).hexdigest();assert sha=='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433';assert dllsha=='eb7d1200b034f555bbd8e9c3b14d275e20e7d4847b32bfad25efbe806da2ad1e'
def mapped(b):
 pe=struct.unpack_from('<I',b,60)[0];opt=struct.unpack_from('<H',b,pe+20)[0];ss=[struct.unpack_from('<4I',b,pe+24+opt+i*40+8)for i in range(struct.unpack_from('<H',b,pe+6)[0])];u=Uc(UC_ARCH_X86,UC_MODE_32)
 for start,size in [(0,0x1000),(0x400000,0x1200000),(0x3000000,0x100000),(0x4000000,0x100000)]:u.mem_map(start,size)
 for _,v,n,r in ss:u.mem_write(0x400000+v,b[r:r+n])
 return u
md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True;sp=0x4080000;stop=0x300f000
u=mapped(dll)
def dll_guard(u,addr,size,_):
 assert any(lo<=addr<hi for lo,hi in [(0x401648,0x40169c),(0x4017e4,0x401800),(0x401850,0x401de0),(0x422944,0x422995)]),hex(addr)
 ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr))
 if ins.mnemonic=='call':assert ins.operands[0].type==CS_OP_IMM and ins.operands[0].imm in [0x401648,0x422944],hex(addr)
u.hook_add(UC_HOOK_CODE,dll_guard)
def dll_call(start,args=[]):
 u.mem_write(sp,struct.pack('<'+'I'*(len(args)+1),stop,*args));u.reg_write(UC_X86_REG_ESP,sp);u.emu_start(start,stop,count=100000);assert u.reg_read(UC_X86_REG_EIP)==stop;return u.reg_read(UC_X86_REG_EAX)
dll_call(0x401688);ptr=0x300c000;dll_call(0x401850,[ptr,0x20000]);installed=bool(dll_call(0x4017e4,[ptr]))
u=mapped(exe);obj=0x3000000;bp=sp;cache={};messages=[];stopped=False
r=lambda addr:struct.unpack('<I',u.mem_read(addr,4))[0]
def w(addr,n):u.mem_write(addr,struct.pack('<I',n&0xffffffff))
def code(start,end):return bytes(u.mem_read(start,end-start))
# Real initializer passes selector0x20000 and copies its string into c30528.
assert code(0x43260d,0x432612)==bytes.fromhex('6800000200')
assert code(0x432621,0x432626)==bytes.fromhex('e86af9ffff')
assert code(0x43262c,0x432632)==bytes.fromhex('52682805c300')
# The helper used by the fault path copies that same global string.
assert code(0x432e8e,0x432e93)==bytes.fromhex('682805c300')
assert code(0x4e0a0c,0x4e0a11)==bytes.fromhex('e86724f5ff')
def hook(u,addr,size,_):
 global stopped
 if addr==0x4e0b34:stopped=True;u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic!='call':return
 esp=u.reg_read(UC_X86_REG_ESP)
 if addr==0x4e0a2a:
  assert ins.operands[0].type!=CS_OP_IMM and r(esp)==0x300e000
  u.reg_write(UC_X86_REG_EAX,int(enabled))
 else:
  assert ins.operands[0].type==CS_OP_IMM,(hex(addr),ins.op_str);target=ins.operands[0].imm
  if target in [0x41208c,0x4046e8]:u.reg_write(UC_X86_REG_EAX,r(esp))
  elif target==0x432e78:w(r(esp),0x300e000)
  elif target==0xae148c:
   offset=r(esp+8)-obj;assert offset in [0x7b0,0x7b4];messages.append(902 if offset==0x7b0 else 903)
  else:assert target in [0x404718,0xae145c,0xae1438],(hex(addr),hex(target))
 u.reg_write(UC_X86_REG_EIP,addr+size)
u.hook_add(UC_HOOK_CODE,hook);cases=[]
for enabled in [False,True]:
 for faults in [0,128]:
  for detail in range(256):
   u.mem_write(bp-0x14f,bytes([faults,detail]));w(bp-0xf8,0);w(bp-0x108,0);messages.clear();stopped=False;u.reg_write(UC_X86_REG_EBP,bp);u.reg_write(UC_X86_REG_ESP,bp-0x400);u.reg_write(UC_X86_REG_EBX,obj);u.reg_write(UC_X86_REG_ESI,obj+0x20000)
   u.emu_start(0x4e09ee,0x4e0b35,count=10000);assert stopped
   expected=([902]if detail&1 else[903]if detail&2 else[])if enabled and faults&128 else[];assert messages==expected
   cases.append([enabled,faults,detail,list(messages)])
lang=json.JSONDecoder().raw_decode(exe[exe.index(b'{\r\n    "LBL"'):].decode('utf8',errors='replace'))[0]['LBL'];assert lang[902]['id'] and lang[903]['id']
report=dict(exe_sha256=sha,dll_sha256=dllsha,scope=__doc__,product_selector=0x20000,installed_enabled=installed,global_string='0xc30528',fault_mask=128,detail_priority=[1,2],messages=[dict(index=i,**{k:lang[i][k]for k in ['id','eng','ita']})for i in [902,903]],case_columns=['product_enabled','faults','detail','language_indexes'],cases=cases,routines={name:dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(code(start,end)).hexdigest())for name,(start,end)in {'product_binding':(0x432607,0x43263a),'product_getter':(0x432e78,0x432eb4),'fault_branch':(0x4e09ee,0x4e0b34)}.items()})
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print('Verified',len(cases),'native nozzle routes; installed selector0x20000:',installed)
