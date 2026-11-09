#!/usr/bin/env python3
"""Verify petrol filter matrix, time-axis, release and maximum-time codecs.

Original native numeric helpers and the full maximum-time Enter handler execute.
UI/numeric/role/string boundaries are explicit models, all transport intercepted.
No EXE entrypoint, OS, window or serial device executes. Matrix values retain
native displayed units; physical correction/percentage meanings are not assumed.
"""
scope=__doc__
from pathlib import Path
source=Path(__file__).with_name('monofuel_evidence.py').read_text().split('mode_cases=[]')[0]
source=source.replace('u.hook_add(UC_HOOK_CODE,hook)','prior=u.hook_add(UC_HOOK_CODE,hook)')
exec(compile(source,str(Path(__file__).with_name('monofuel_evidence.py')),'exec'))
u.hook_del(prior)
pure.update([0x501db4,0x501e24,0x501edc,0x501f24,0x501fa8,0x501ff0,0x50358c,0x503674,0x502534,0x50253c,0x5c5190])
role=False
for off in [0x864,0x868,0x870]:w(form_addr+off,widget+off)
def filter_hook(vm,pc,size,context):
 ins=cache.get(pc)
 if ins is None:ins=next(md.disasm(bytes(vm.mem_read(pc,size)),pc));cache[pc]=ins
 if ins.mnemonic=='call' and ins.operands[0].type==CS_OP_IMM:
  target=ins.operands[0].imm
  if target==0x550bb0:
   esp=vm.reg_read(UC_X86_REG_ESP);flags=vm.reg_read(UC_X86_REG_EDX)
   writes.append(dict(record=flags&255,width=2 if flags&512 else 1,row=vm.reg_read(UC_X86_REG_ECX),column=r(esp+4),value=r(esp)))
   vm.reg_write(UC_X86_REG_ESP,esp+8);vm.reg_write(UC_X86_REG_EAX,1);vm.reg_write(UC_X86_REG_EIP,pc+size);return
  if target in [0x41208c,0x432af4,0x4328a0,0x404718]:
   vm.reg_write(UC_X86_REG_EAX,int(role)if target==0x4328a0 else 0);vm.reg_write(UC_X86_REG_EIP,pc+size);return
 return hook(vm,pc,size,context)
u.hook_add(UC_HOOK_CODE,filter_hook)
w(obj+0x8c8,11);w(obj+0x8cc,11)
for i in range(12):
 w(obj+0x1398+i*4,450+i*200);w(obj+0x13c8+i*4,i*7)
 for j in range(12):w(obj+0x1158+i*48+j*4,30+i+j)
for i in range(8):w(obj+0x1138+i*4,100+i)
# Shim consumes the real ST(0) result. Original executable bytes stay untouched.
result=obj+0x50000;shims={}
def getter(target,index,column=0):
 if target not in shims:
  address=obj+0x51000+len(shims)*32
  program=b'\xe8'+struct.pack('<i',target-address-5)+b'\xdd\x1d'+struct.pack('<I',result)+b'\xc3'
  u.mem_write(address,program);shims[target]=address
 run(shims[target],eax=obj,edx=index,ecx=column)
 return struct.unpack('<d',u.mem_read(result,8))[0]
# Check every matrix coordinate, then every byte at first/interior/last cells.
positions=[]
for row in range(12):
 for column in range(12):
  raw=row*12+column
  run(0x501e24,struct.pack('<d',raw/5),eax=obj,edx=row,ecx=column)
  assert [x for x in writes if x['record']!=53]==[dict(record=113,width=1,row=row,column=column,value=raw)]
  assert r(obj+0x1158+row*48+column*4)==raw
  positions.append([row,column,raw])
matrix=[]
for raw in range(256):
 wanted=raw/5
 for row,column in [(0,0),(5,7),(11,11)]:
  w(obj+0x1418,128)
  run(0x501e24,struct.pack('<d',wanted),eax=obj,edx=row,ecx=column)
  assert [x for x in writes if x['record']!=53]==[dict(record=113,width=1,row=row,column=column,value=raw)]
  assert r(obj+0x1158+row*48+column*4)==raw
  actual=getter(0x501db4,row,column);assert abs(actual-wanted)<1e-10
  if row==0:matrix.append([wanted,raw,actual])
# Complete supported time-axis input domain and release byte domain.
axis=[];release=[]
for raw in range(3001):
 wanted=raw/1000;index=raw%12
 run(0x501f24,struct.pack('<d',wanted),eax=obj,edx=index)
 stored=int(wanted*1000)
 assert [x for x in writes if x['record']!=53]==[dict(record=114,width=2,index=index,value=stored)],(raw,index,writes)
 actual=getter(0x501edc,index);assert abs(actual-stored/1000)<1e-12
 axis.append([wanted,stored,actual])
for raw in range(256):
 index=raw%12;run(0x501ff0,struct.pack('<d',raw),eax=obj,edx=index)
 assert [x for x in writes if x['record']!=53]==[dict(record=115,width=1,index=index,value=raw)]
 actual=getter(0x501fa8,index);assert actual==raw;release.append([raw,actual])
# Full maximum-injection-time Enter path: untouched seven siblings must survive.
maximum=[];w(form_addr+0x868,widget)
for step in range(1,1501):
 numeric=step/50
 for i in range(8):w(obj+0x1138+i*4,100+i)
 displayed.clear();run(0x475708,eax=form_addr,ecx=key)
 raw=r(obj+0x1138+6*4)
 assert [x for x in writes if x['record']!=53]==[dict(record=152,width=2,index=6,value=raw)],(step,raw,writes)
 assert len(displayed)==1 and all(r(obj+0x1138+i*4)==100+i for i in range(8)if i!=6)
 maximum.append([numeric,raw,displayed[0]])
u.mem_write(key,b'x\0');run(0x475708,eax=form_addr,ecx=key);assert not writes;u.mem_write(key,b'\r\0')
# The numeric widget uses .02 precision; execute its real rounding assignment.
# Formatting/window operations after8c1d26 are excluded, as in the prior audit.
pure.update([0xad6eac,0xad70e4,0xad6dbc,0x8c1e1c]);u.mem_write(widget+0x2e0,struct.pack('<d',.02))
rounded=[]
for row in maximum:
 run(0x8c1c70,struct.pack('<d',row[2]),eax=widget,end=0x8c1d26)
 actual=struct.unpack('<d',u.mem_read(widget+0x2f8,8))[0]
 rounded.append(actual)
assert all(abs(want[0]-actual)<1e-10 for want,actual in zip(maximum,rounded))
# Product-independent role visibility slice: factory visibility alone is insufficient.
visibility_cases=[];w(form_addr+0x868,widget+0x868)
for role in [False,True]:
 visibility.clear();u.reg_write(UC_X86_REG_EBP,sp-0x8000);u.reg_write(UC_X86_REG_ESI,sp-0x9000)
 run(0x438d83,ebx=form_addr,end=0x438dfa)
 assert not writes and visibility=={widget+0x870:role,widget+0x864:role,widget+0x868:role}
 visibility_cases.append([role,role,role])
def code(lo,hi):
 for _,v,n,r0 in sections:
  if 0x400000+v<=lo<hi<=0x400000+v+n:return b[r0+lo-0x400000-v:r0+hi-0x400000-v]
 raise ValueError(hex(lo))
report=dict(exe_sha256=sha,scope=scope,matrix_positions=positions,matrix_columns=['requested','raw_byte','displayed'],matrix=matrix,axis_columns=['requested_ms','raw_word','displayed_ms'],axis=axis,release_columns=['raw_byte','displayed'],release=release,maximum_columns=['requested_ms','raw_word','raw_engineering_ms'],maximum=maximum,maximum_widget=rounded,role_columns=['modelled_access','release_grid_visible','maximum_time_visible'],role_cases=visibility_cases,shared_rpm_record=61,routines={name:dict(start=hex(lo),end=hex(hi),sha256=hashlib.sha256(code(lo,hi)).hexdigest())for name,lo,hi in [('matrix_getter',0x501db4,0x501e14),('matrix_setter',0x501e24,0x501ed1),('axis_getter',0x501edc,0x501f16),('axis_setter',0x501f24,0x501f9e),('release_getter',0x501fa8,0x501fe2),('release_setter',0x501ff0,0x502068),('maximum_handler',0x475708,0x47575b),('visibility',0x438d83,0x438dfa)]})
a.output.write_text(json.dumps(report,indent=2)+'\n');print('Verified144 matrix coordinates,768 matrix writes,3001 time-axis writes,256 release writes,1500 full maximum-time Enter cases and role visibility; no real serial I/O')
