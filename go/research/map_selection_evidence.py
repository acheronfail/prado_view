#!/usr/bin/env python3
"""Execute AEB's complete selected-region K-map arrow events in isolation.

UI selection/text, cursor, redraw and transport are intercepted. Original grid
getters/setters and metadata helpers run; no program entrypoint, import, OS,
window, Wine or serial device executes. This proves data effects for an explicitly
provided VCL selection rectangle, not mouse/keyboard selection behaviour.
"""
scope=__doc__
from pathlib import Path
source=Path(__file__).with_name('monofuel_evidence.py').read_text().split('mode_cases=[]')[0]
source=source.replace('u.hook_add(UC_HOOK_CODE,hook)','prior=u.hook_add(UC_HOOK_CODE,hook)')
exec(compile(source,str(Path(__file__).with_name('monofuel_evidence.py')),'exec'))
u.hook_del(prior)
assert controls['EditMappaKStep']['MinValue']==1 and controls['EditMappaKStep']['MaxValue']==254 and controls['EditMappaKStep']['Precision']==1
pure.update([0x47ff70,0x5019d4,0x501a18,0x502534,0x50253c])
redraw=[]
def selection_hook(vm,pc,size,ctx):
 if pc==0x4800c7:
  redraw.append('grid');vm.reg_write(UC_X86_REG_EIP,pc+size);return
 ins=cache.get(pc)
 if ins is None:ins=next(md.disasm(bytes(vm.mem_read(pc,size)),pc));cache[pc]=ins
 if ins.mnemonic=='call' and ins.operands[0].type==CS_OP_IMM:
  target=ins.operands[0].imm
  if target in [0x85d4a4,0x456ce4]:
   if target==0x456ce4:redraw.append('form')
   vm.reg_write(UC_X86_REG_EIP,pc+size);return
  if target==0xae1ad0:vm.reg_write(UC_X86_REG_EAX,step);vm.reg_write(UC_X86_REG_EIP,pc+size);return
  if target==0x87d220:
   ptr=vm.reg_read(UC_X86_REG_EDX);vm.mem_write(ptr,struct.pack('<4I',*selection));vm.reg_write(UC_X86_REG_EIP,pc+size);return
  if target==0x550bb0:
   esp=vm.reg_read(UC_X86_REG_ESP);flags=vm.reg_read(UC_X86_REG_EDX)
   writes.append(dict(record=flags&255,row=vm.reg_read(UC_X86_REG_ECX),column=r(esp+4),value=r(esp)))
   vm.reg_write(UC_X86_REG_ESP,esp+8);vm.reg_write(UC_X86_REG_EAX,1);vm.reg_write(UC_X86_REG_EIP,pc+size);return
 return hook(vm,pc,size,ctx)
u.hook_add(UC_HOOK_CODE,selection_hook)
w(form_addr+0x5bc,widget);w(form_addr+0xe88,widget+0x100);w(widget,obj+0x14000)
pattern=[0,1,4,5,100,200,250,251,254,255]
rectangles=[(0,0,0,0),(0,0,11,11),(2,3,7,8),(11,11,11,11),(0,11,11,11),(11,0,11,11)]
cases=[]
for flag in [9344,1152,1168]:
 for rectangle in rectangles:
  for step in [1,2,5,254]:
   for up in [False,True]:
    w(obj+0x235c,flag);w(obj+0x8c8,12);w(obj+0x8cc,12);w(obj+0x1418,128)
    grid=[[pattern[(row*12+col)%len(pattern)]for col in range(12)]for row in range(13)]
    for row in range(13):
     for col in range(12):w(obj+0x5c8+row*48+col*4,grid[row][col])
    for i in range(16):w(obj+0xf94+i*4,i-8)
    left,top,right,bottom=rectangle;selection=(left+1,top+1,right+1,bottom+1)
    redraw.clear();run(0x47ff60 if up else 0x47ff68,eax=form_addr)
    expected=[row[:]for row in grid];frames=[]
    for row in range(top,bottom+1):
     for col in range(left,right+1):
      n=grid[row][col]+(step if up else -step)
      # The setter compares unsigned ESI. Negative results also store255.
      n=0 if n==0 else n if 0<n<256 else 255
      expected[row][col]=n;frames.append(dict(record=84,row=row,column=col,value=n))
    assert [x for x in writes if x['record']!=53]==frames,(flag,rectangle,step,up,writes,frames)
    actual=[[r(obj+0x5c8+row*48+col*4)for col in range(12)]for row in range(13)]
    assert actual==expected and redraw==['form','grid']
    assert [r(obj+0xf94+i*4)for i in range(16)]==[(i-8)&0xffffffff for i in range(16)]
    assert r(obj+0x235c)==flag and r(obj+0x2360)==137
    cases.append(dict(flag1=flag,rectangle=list(rectangle),step=step,up=up,changes=[[row,col,grid[row][col],expected[row][col]]for row in range(13)for col in range(12)if grid[row][col]!=expected[row][col]]))
report=dict(exe_sha256=sha,scope=scope,fixture_pattern=pattern,cases=cases,routines={})
for name,start,end in [('up',0x47ff60,0x47ff68),('down',0x47ff68,0x47ff70),('selection_step',0x47ff70,0x4800fd),('getter',0x5019d4,0x501a18),('setter',0x501a18,0x501aca)]:
 raw=bytes(u.mem_read(start,end-start));report['routines'][name]=dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(raw).hexdigest())
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print(f'Verified {len(cases)} selected-map native events')
