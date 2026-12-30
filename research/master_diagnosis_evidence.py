#!/usr/bin/env python3
"""Isolate AEB's master diagnosis defaults and installed product selectors.
No entrypoint, GUI, OS or serial operation executes. Product strings and serial
boundaries are modelled explicitly; only whitelisted native functions execute.
"""
import argparse,configparser,hashlib,json,struct
from pathlib import Path
from unicorn import Uc,UC_ARCH_X86,UC_MODE_32,UC_HOOK_CODE
from unicorn.x86_const import *
from capstone import Cs,CS_ARCH_X86,CS_MODE_32,CS_OP_IMM
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('dll',type=Path);p.add_argument('--output',type=Path,required=True);p.add_argument('--petrol-profile-audit',action='store_true',help='verify diagnosis resets preserve all four petrol-mode flag combinations');a=p.parse_args()
exe=a.exe.read_bytes();dll=a.dll.read_bytes()
assert hashlib.sha256(exe).hexdigest()=='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
assert hashlib.sha256(dll).hexdigest()=='eb7d1200b034f555bbd8e9c3b14d275e20e7d4847b32bfad25efbe806da2ad1e'
def mapped(blob):
 pe=struct.unpack_from('<I',blob,60)[0];opt=struct.unpack_from('<H',blob,pe+20)[0];sections=[struct.unpack_from('<4I',blob,pe+24+opt+i*40+8)for i in range(struct.unpack_from('<H',blob,pe+6)[0])]
 u=Uc(UC_ARCH_X86,UC_MODE_32)
 for start,size in [(0,0x1000),(0x400000,0x1200000),(0x3000000,0x100000),(0x4000000,0x100000)]:u.mem_map(start,size)
 for _,v,n,r in sections:u.mem_write(0x400000+v,blob[r:r+n])
 return u
md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True
u=mapped(dll);sp=0x4080000;stop=0x300f000
# Pure personalization-byte decoder, membership lookup, factory selector only.
def dll_guard(u,addr,size,_):
 if addr==stop:return
 assert any(lo<=addr<hi for lo,hi in [(0x401648,0x40169c),(0x4017e4,0x401800),(0x401850,0x401de0),(0x422944,0x422995)]),hex(addr)
 ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr))
 if ins.mnemonic=='call':assert ins.operands[0].type==CS_OP_IMM and ins.operands[0].imm in [0x401648,0x422944],hex(addr)
u.hook_add(UC_HOOK_CODE,dll_guard)
def dll_call(start,args=[]):
 u.mem_write(sp,struct.pack('<'+'I'*(len(args)+1),stop,*args));u.reg_write(UC_X86_REG_ESP,sp);u.emu_start(start,stop,count=100000);assert u.reg_read(UC_X86_REG_EIP)==stop
 return u.reg_read(UC_X86_REG_EAX)
dll_call(0x401688)
selectors=[]
for mask in [0x80000,0x10000,0x800000]:
 ptr=0x300c000;dll_call(0x401850,[ptr,mask]);value=bool(dll_call(0x4017e4,[ptr]));selectors.append({'mask':mask,'enabled':value})
print('Installed product selectors:',selectors,flush=True)
# Master GUI body excludes form initialisation, string runtime and OS calls.
# Run the real setters; substitute only checkbox/string boundaries.
u=mapped(exe);obj=0x3000000;form=obj+0x8000;checkbox=obj+0x9000;strings=obj+0xa000
writes=[];stopped=False;selected={};cache={};mode='';current_selector=None
pure={0x500058,0x4fbfe4,0x5052f0,0x5052a4,0x505724,0x505830}
def w(addr,v):u.mem_write(addr,struct.pack('<I',v&0xffffffff))
def r(addr):return struct.unpack('<I',u.mem_read(addr,4))[0]
for i in range(256):w(0xc2fccc+4*i,i)
u.mem_write(obj+0x3d2,b'\1');u.mem_write(obj+0x20d4,bytes.fromhex('0038340b'));w(obj+0x2358,2560);w(obj+0x235c,0x2480)
w(0xc2ee28,obj+0x7000);w(obj+0x7000,obj);w(0xc30608,obj)
w(form+0x6f0,checkbox);w(checkbox,obj+0xb000)
# Address-only external function placeholders are intercepted at the CALL.
for address in [0xb5d240,0xb5d24c]:w(address,0x300d000+(address&255))
for i in range(3):
 text='selector'+str(i);u.mem_write(strings+i*100,text.encode('utf-16le')+b'\0\0')
lookup={0x432eb4:0x80000,0x432e3c:0x10000,0x432b30:0x800000}
custom=False
def hook(u,addr,size,_):
 global stopped,current_selector,custom
 if addr in [stop,0x4ab28a]:stopped=True;u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic!='call':return
 esp=u.reg_read(UC_X86_REG_ESP)
 if ins.operands[0].type!=CS_OP_IMM:
  # Only the known checkbox getter and two product/identity DLL boundaries.
  if addr==0x4ab054:u.reg_write(UC_X86_REG_EAX,int(selected['enabled']))
  elif addr in [0x4ab128,0x4ab19a]:u.reg_write(UC_X86_REG_EAX,int(selected[current_selector]))
  elif addr==0x4ab20c:u.reg_write(UC_X86_REG_EAX,int(selected[0x800000]))
  elif addr==0x4ab217:u.reg_write(UC_X86_REG_EAX,0) # installed ordinary model is0x38, not the0x23 special case
  else:raise AssertionError((hex(addr),ins.op_str))
  u.reg_write(UC_X86_REG_EIP,addr+size);return
 target=ins.operands[0].imm
 if target in pure:return
 if target in lookup:
  current_selector=lookup[target];w(r(esp),strings+list(lookup).index(target)*100)
 elif target==0x41208c:u.reg_write(UC_X86_REG_EAX,0)
 elif target in [0x4046e8,0x404718,0xae1438]:
  # C++ temporary string/exception bookkeeping; no mutation of ECU state.
  if target==0x4046e8:u.reg_write(UC_X86_REG_EAX,0)
 elif target==0x54fae8:custom=True;u.emu_stop();return
 elif target==0x550a9c:
  flags=u.reg_read(UC_X86_REG_EDX);count=(flags>>12)&15;values=list(struct.unpack('<'+'I'*count,u.mem_read(u.reg_read(UC_X86_REG_ECX),count*4)))
  writes.append({'record':flags&255,'index':None,'values':values});u.reg_write(UC_X86_REG_EAX,1)
 elif target==0x550bb0:
  writes.append({'record':u.reg_read(UC_X86_REG_EDX)&255,'index':u.reg_read(UC_X86_REG_ECX),'column':r(esp+4),'values':[r(esp)]});u.reg_write(UC_X86_REG_ESP,esp+8);u.reg_write(UC_X86_REG_EAX,1)
 elif target==0x550b1c:
  writes.append({'record':u.reg_read(UC_X86_REG_EDX)&255,'index':u.reg_read(UC_X86_REG_ECX),'values':[r(esp)]});u.reg_write(UC_X86_REG_ESP,esp+4);u.reg_write(UC_X86_REG_EAX,1)
 elif target==0x550a1c:
  writes.append({'record':u.reg_read(UC_X86_REG_EDX)&255,'index':None,'values':[u.reg_read(UC_X86_REG_ECX)]});u.reg_write(UC_X86_REG_EAX,1)
 else:raise AssertionError((hex(addr),hex(target)))
 u.reg_write(UC_X86_REG_EIP,addr+size)
u.hook_add(UC_HOOK_CODE,hook)
cases=[]
for petrol_flags in ([1,129,257,385]if a.petrol_profile_audit else [129]):
 for enabled in [False,True]:
  for variant in range(4):
   selected={'enabled':enabled,0x80000:bool(variant&1),0x10000:bool(variant&2),0x800000:False}
   for i in range(5):w(obj+0x159c+i*4,0xa0+i)
   for i in range(25):w(obj+0x15b0+i*4,(i*7+3)&255)
   w(obj+0x2360,petrol_flags|8 if not enabled else petrol_flags);w(obj+0x1418,128)
   writes.clear();stopped=False;custom=False;w(sp,stop);u.reg_write(UC_X86_REG_ESP,sp);u.reg_write(UC_X86_REG_EAX,obj);u.reg_write(UC_X86_REG_EDX,11);u.reg_write(UC_X86_REG_ECX,int(enabled))
   u.emu_start(0x500058,stop+1,count=100000);assert stopped
   stopped=False;w(sp,stop);u.reg_write(UC_X86_REG_ESP,sp);u.reg_write(UC_X86_REG_EBP,sp+0x100);u.reg_write(UC_X86_REG_EBX,form);u.reg_write(UC_X86_REG_EDI,0xc2ee28)
   u.emu_start(0x4ab04c,stop+1,count=100000);assert stopped and not custom
   flags2=r(obj+0x2360);masks=[r(obj+0x159c+4*i)for i in range(5)];actions=[[r(obj+0x15b0+4*(row*5+col))for col in range(5)]for row in range(5)]
   assert flags2==(petrol_flags|8 if enabled else petrol_flags)
   assert all(wr['record']in[3,28,31,53]for wr in writes)
   expected=[249,25 if variant&2 else 9,1 if variant&1 else 0,0,0]if enabled else[0]*5
   assert masks==expected
   expected_actions=[[0]*3 for _ in range(3)]
   if enabled:expected_actions[0]=[255,16 if variant&2 else 0,1 if variant&1 else 0]
   assert [row[:3]for row in actions[:3]]==expected_actions
   assert all(actions[row][col]==((row*5+col)*7+3)&255 for row in range(5)for col in range(5)if row>=3 or col>=3)
   cases.append({'enabled':enabled,'selector_0x80000':selected[0x80000],'selector_0x10000':selected[0x10000],'flag2':flags2,'detection_masks':masks,'actions':actions,'writes':list(writes)})
a.output.write_text(json.dumps({'exe_sha256':hashlib.sha256(exe).hexdigest(),'dll_sha256':hashlib.sha256(dll).hexdigest(),'scope':'Isolated ordinary master flag setter plus GUI body through known string/checkbox boundaries; four legacy default variants. Custom-resource0x23 branch not executed. No OS/serial/entrypoint. Vehicle validation pending.','installed_selectors':selectors,'cases':cases},indent=2)+'\n')
print('Verified',len(cases),'master diagnosis transitions',flush=True)
