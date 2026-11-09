#!/usr/bin/env python3
"""Execute advance-sequence getter, refresh binding and bounded setter prefix.

Original enum27 getter/setter execute; UI/cursor/checkbox boundaries are modelled.
The complete advance-sequence handler is NOT executed: it continues into checks,
fuel radio callbacks and other writes. No app entrypoint, OS or serial I/O runs.
"""
scope=__doc__
from pathlib import Path
source=Path(__file__).with_name('monofuel_evidence.py').read_text().split('mode_cases=[]')[0]
source=source.replace('u.hook_add(UC_HOOK_CODE,hook)','prior=u.hook_add(UC_HOOK_CODE,hook)')
exec(compile(source,str(Path(__file__).with_name('monofuel_evidence.py')),'exec'))
u.hook_del(prior)
advance_ui=False;projected=[]
for off in [0xa40,0x114c,0x1150]:w(form_addr+off,widget+off)
def sequence_hook(vm,pc,size,context):
 global advance_ui
 if pc in [0x45c64e,0x45d4a0]:
  vm.reg_write(UC_X86_REG_EAX,int(advance_ui));vm.reg_write(UC_X86_REG_EIP,pc+size);return
 if pc==0x45c672:
  advance_ui=bool(vm.reg_read(UC_X86_REG_EDX)&255);projected.append(advance_ui);vm.reg_write(UC_X86_REG_EIP,pc+size);return
 ins=cache.get(pc)
 if ins is None:ins=next(md.disasm(bytes(vm.mem_read(pc,size)),pc));cache[pc]=ins
 if ins.mnemonic=='call' and ins.operands[0].type==CS_OP_IMM and ins.operands[0].imm==0x85d4a4:
  vm.reg_write(UC_X86_REG_EIP,pc+size);return
 return hook(vm,pc,size,context)
u.hook_add(UC_HOOK_CODE,sequence_hook)
cases=[]
for base in [0,9344,0x1234,0xffff]:
 for enabled in [False,True]:
  for initial in [False,True]:
   flag1=base|32 if enabled else base&~32
   w(obj+0x235c,flag1);w(obj+0x2360,137);w(obj+0x2364,0xa55a);w(obj+0x2368,0x5aa5)
   run(0x4ffd10,eax=obj,edx=27);assert bool(u.reg_read(UC_X86_REG_EAX))==enabled and not writes
   advance_ui=initial;projected.clear()
   u.reg_write(UC_X86_REG_EDI,form_addr);run(0x45c63f,esi=0xc2ee28,end=0x45c678)
   assert projected==[enabled] and advance_ui==enabled and not writes
   cases.append([flag1,initial,enabled])
prefix=[]
for base in [0,9344,0x1234,0xffff]:
 for checked in [False,True]:
  w(obj+0x235c,base);w(obj+0x2360,137);w(obj+0x2364,0xa55a);w(obj+0x2368,0x5aa5);w(obj+0x1418,128)
  advance_ui=checked;u.mem_write(form_addr+0x1190,b'\0')
  run(0x45d464,eax=form_addr,end=0x45d4d8)
  expected=base|32 if checked else base&~32
  assert [r(obj+o)for o in [0x235c,0x2360,0x2364,0x2368]]==[expected,137,0xa55a,0x5aa5]
  assert [x for x in writes if x['record']!=53]==[dict(record=3,width=2,value=[expected,137])]
  prefix.append([base,checked,expected])
def code(lo,hi):
 for _,v,n,r0 in sections:
  if 0x400000+v<=lo<hi<=0x400000+v+n:return b[r0+lo-0x400000-v:r0+hi-0x400000-v]
 raise ValueError(hex(lo))
report=dict(exe_sha256=sha,scope=scope,advance_sequence_flag1_mask=32,
 projection_columns=['flag1','initial_ui_checked','projected_checked'],projection=cases,
 prefix_columns=['flag1','wanted_checked','result_flag1'],prefix=prefix,
 routines={name:dict(start=hex(lo),end=hex(hi),sha256=hashlib.sha256(code(lo,hi)).hexdigest())for name,lo,hi in [('getter',0x4ffe74,0x4ffe84),('refresh',0x45c63f,0x45c678),('setter_prefix',0x45d464,0x45d4d8)]})
a.output.write_text(json.dumps(report,indent=2)+'\n');print('Verified16 native sequence projections and8 setter prefixes; full coupled handler remains separate')
