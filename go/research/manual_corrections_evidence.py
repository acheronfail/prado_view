#!/usr/bin/env python3
"""Execute complete manual-map correction events with transport intercepted.

The original map/level helpers and full numeric/step event bodies run. Numeric
input/display, cursor and form redraw are explicit UI boundaries. No entrypoint,
window, import, OS or serial device executes. Native imperative write effects
are retained separately from changes in stored values.
"""
scope=__doc__
from pathlib import Path
source=Path(__file__).with_name('monofuel_evidence.py').read_text().split('mode_cases=[]')[0]
source=source.replace('u.hook_add(UC_HOOK_CODE,hook)','prior=u.hook_add(UC_HOOK_CODE,hook)')
exec(compile(source,str(Path(__file__).with_name('monofuel_evidence.py')),'exec'))
u.hook_del(prior)
pure.update([0x502544,0x502560,0x5025ec,0x5019d4,0x501a18,0x502534,0x50253c])
def signed(n):return n if n<0x80000000 else n-0x100000000
redraw=[]
def corrections_hook(vm,pc,size,context):
 if pc==0x44d51e:
  assert vm.reg_read(UC_X86_REG_EAX)==form_addr
  redraw.append(True);vm.reg_write(UC_X86_REG_EIP,pc+size);return
 ins=cache.get(pc)
 if ins is None:ins=next(md.disasm(bytes(vm.mem_read(pc,size)),pc));cache[pc]=ins
 if ins.mnemonic=='call' and ins.operands[0].type==CS_OP_IMM:
  target=ins.operands[0].imm
  if target==0x85d4a4:vm.reg_write(UC_X86_REG_EIP,pc+size);return
  if target==0x550bb0:
   esp=vm.reg_read(UC_X86_REG_ESP);flags=vm.reg_read(UC_X86_REG_EDX);value=r(esp)
   if flags&1024:value=signed(value)
   writes.append(dict(record=flags&255,width=2 if flags&512 else 1,row=vm.reg_read(UC_X86_REG_ECX),column=r(esp+4),value=value))
   vm.reg_write(UC_X86_REG_ESP,esp+8);vm.reg_write(UC_X86_REG_EAX,1);vm.reg_write(UC_X86_REG_EIP,pc+size);return
 return hook(vm,pc,size,context)
u.hook_add(UC_HOOK_CODE,corrections_hook)
region=[list(struct.unpack('<12I',bytes(u.mem_read(0xb8f794+row*48,48))))for row in range(13)]
assert region==[[4*min(row//3,3)+(0 if col==0 else 1)for col in range(12)]for row in range(13)]
names=['EditCorrCarbMinimoM','EditCorrCarbMinimoFM','EditCorrCarbBassoM','EditCorrCarbBassoFM','EditCorrCarbMedioM','EditCorrCarbMedioFM','EditCorrCarbMassimoM','EditCorrCarbMassimoFM']
slots=[0x60c,0x624,0x610,0x628,0x614,0x620,0x618,0x61c]
table=0xb6bb2c;field_count=struct.unpack('<H',bytes(u.mem_read(table,2)))[0];at=table+6;published={}
for _ in range(field_count):
 offset,kind,length=struct.unpack('<IHB',bytes(u.mem_read(at,7)))
 name=bytes(u.mem_read(at+7,length)).decode('ascii');at+=7+length;published[name]=offset
for tag,(name,offset)in enumerate(zip(names,slots)):
 assert published[name]==offset
 props=controls[name];assert props.get('Tag',0)==tag and props['MinValue']==-50 and props['MaxValue']==50 and props['Precision']==1
 w(form_addr+offset,widget+offset)
pattern=[0,1,4,5,100,200,250,251,254,255]
def seed(levels=None,constant=None):
 w(obj+0x8c8,12);w(obj+0x8cc,12);w(obj+0x1418,128)
 grid=[[pattern[(row*12+col)%len(pattern)]if constant is None else constant for col in range(12)]for row in range(13)]
 level=[[-90+row*4+col for col in range(4)]for row in range(4)]
 for row in range(13):
  for col in range(12):w(obj+0x5c8+row*48+col*4,grid[row][col])
 for row in range(4):
  for col in range(4):
   if col<2:level[row][col]=0 if levels is None else levels[row*2+col]
   w(obj+0xf94+row*16+col*4,level[row][col])
 return grid,level
def actual():
 return ([[r(obj+0x5c8+row*48+col*4)for col in range(12)]for row in range(13)],
         [[signed(r(obj+0xf94+row*16+col*4))for col in range(4)]for row in range(4)])
def expected(grid,level,tag,delta):
 row,col=divmod(tag,2);wanted=4*row+col;frames=[]
 for r0 in range(13):
  for c0 in range(12):
   result=grid[r0][c0]+delta
   if region[r0][c0]==wanted and 0<=result<=255:
    frames.append(dict(record=84,width=1,row=r0,column=c0,value=result));grid[r0][c0]=result
 level[row][col]=max(-128,min(127,level[row][col]+delta))
 frames.append(dict(record=149,width=1,row=row,column=col,value=level[row][col]))
 return frames
def changes(before,after):return [[row,col,before[row][col],after[row][col]]for row in range(13)for col in range(12)if before[row][col]!=after[row][col]]
numeric=[]
contexts=[(9344,tag,0,wanted)for tag in range(8)for wanted in range(-50,51)]
contexts += [(9344,tag,old,wanted)for tag in range(8)for old in [-128,-55,-50,-49,-48,-5,5,48,49,50,55,127]for wanted in [-50,0,50]]
contexts += [(flag1,tag,0,wanted)for flag1 in [1152,1168]for tag in range(8)for wanted in [-50,50]]
for flag1,tag,old,requested in contexts:
 w(obj+0x235c,flag1);levels=[0]*8;levels[tag]=old;grid,level=seed(levels);original=[row[:]for row in grid]
 frames=expected(grid,level,tag,requested-old)
 w(widget+0xc,tag);redraw.clear();run(0x44d47c,eax=form_addr,edx=widget,ecx=key)
 assert [x for x in writes if x['record']!=53]==frames,(tag,old,requested)
 assert actual()==(grid,level) and [signed(x)for x in shown]==[requested]and redraw==[True]
 assert r(obj+0x235c)==flag1 and r(obj+0x2360)==137
 numeric.append(dict(flag1=flag1,tag=tag,before_level=old,wanted=requested,after_level=level[tag//2][tag%2],data_write_calls=len(frames),cell_changes=changes(original,grid)))
u.mem_write(key,b'x\0');run(0x44d47c,eax=form_addr,edx=widget,ecx=key);assert not writes;u.mem_write(key,b'\r\0')

step_cases=[];w(obj+0x235c,9344)
levels_to_try=[-128,-55,-50,-49,-48,-5,0,5,48,49,50,55,127]
for start in levels_to_try:
 for down in [False,True]:
  grid,level=seed([start]*8);original=[row[:]for row in grid];frames=[];delta=-5 if down else 5
  for tag in range(8):
   value=level[tag//2][tag%2]
   if (down and value>-50)or(not down and value<50):frames+=expected(grid,level,tag,delta)
  run(0x4746f4,eax=form_addr,ecx=int(down))
  assert [x for x in writes if x['record']!=53]==frames,(start,down)
  assert actual()==(grid,level)and [signed(x)for x in shown]==[level[t//2][t%2]for t in range(8)]
  step_cases.append(dict(before_level=start,down=down,after_level=level[0][0],data_write_calls=len(frames),cell_changes=changes(original,grid)))
# Saturation is skipped, not clipped: an opposite request is not an undo.
grid,level=seed(constant=254);w(widget+0xc,0);requested=5
run(0x44d47c,eax=form_addr,edx=widget,ecx=key);up=actual();assert up[0][0][0]==254 and up[1][0][0]==5
requested=0;run(0x44d47c,eax=form_addr,edx=widget,ecx=key);back=actual();assert back[0][0][0]==249 and back[1][0][0]==0
def code(lo,hi):
 for _,v,n,r0 in sections:
  if 0x400000+v<=lo<hi<=0x400000+v+n:return b[r0+lo-0x400000-v:r0+hi-0x400000-v]
 raise ValueError(hex(lo))
report=dict(exe_sha256=sha,scope=scope,visible_rows=12,stored_rows=13,columns=12,
 region_table=region,region_table_address='0xb8f794',region_table_sha256=hashlib.sha256(code(0xb8f794,0xb8fa04)).hexdigest(),
 fixture_pattern=pattern,controls=[dict(name=name,tag=tag,offset=hex(slots[tag]),row=tag//2,column=tag%2)for tag,name in enumerate(names)],
 numeric=numeric,steps=step_cases,noninvertible_example=dict(initial_k=254,increased_k=254,returned_k=249,initial_level=0,requested_level=5,returned_level=0),
 routines={name:dict(start=hex(lo),end=hex(hi),sha256=hashlib.sha256(code(lo,hi)).hexdigest())for name,lo,hi in [('enter',0x44d47c,0x44d52a),('step_all',0x4746f4,0x474896),('apply_delta',0x5025ec,0x5026c3),('level_setter',0x502560,0x5025ea)]})
a.output.write_text(json.dumps(report,indent=2)+'\n');print('Verified',len(numeric),'full numeric correction events,',len(step_cases),'whole-table step events and noninvertible saturation; no real serial I/O')
