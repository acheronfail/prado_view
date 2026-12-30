#!/usr/bin/env python3
"""Execute original correction-grid edit arithmetic, setters and complete events.
UI selection/dialog, cursor/redraw, strings and transport are intercepted. The
native role substring predicate runs on synthetic internal role identifiers.
No entrypoint, OS, Wine, live window or serial device executes. Physical fuelling
and firmware acceptance remain unproven. Privileged-role behaviour is retained
as evidence; GasScope's editor follows the standard technician clamp.
"""
scope=__doc__
from pathlib import Path
source=Path(__file__).with_name('monofuel_evidence.py').read_text().split('mode_cases=[]')[0]
source=source.replace('u.hook_add(UC_HOOK_CODE,hook)','prior=u.hook_add(UC_HOOK_CODE,hook)')
exec(compile(source,str(Path(__file__).with_name('monofuel_evidence.py')),'exec'))
u.hook_del(prior)
pure.update([0x50272c,0x50274c,0x432a40,0x4328a0,0xadfd00,0x5885c0])
popup=obj+0x20000;scratch=obj+0x50000;frame=obj+0x60000
w(form_addr+0xd8c,widget);w(form_addr+0x1158,popup);w(popup+0x3e4,widget+0x400)
forms=extract(a.exe)['forms'];dialog=next(f for f in forms if f['class']=='TFormModificaMappa')
dialog_controls={n['name']:n['properties']for n in walk(dialog)}
assert dialog_controls['EditData']['MaxLength']==10
assert dialog_controls['GroupModalita']['Items.Strings']==['A&ssoluto','&Lineare','&Percentuale']
def fixed_role(address):
 raw=bytes(u.mem_read(address,8));out=bytearray([raw[0]^207])
 for value in raw[1:]:out.append(value^out[-1])
 return bytes(out)
roles=[fixed_role(x)for x in [0xb5d21c,0xb5d224,0xb5d22c]]
role_ptrs=[]
for i,value in enumerate(roles):
 ptr=scratch+64*i;w(ptr,len(value));u.mem_write(ptr+4,value+b'\0');role_ptrs.append(ptr+4)
w(0xc304d0,role_ptrs[0])
selection=(1,1,1,1);requested=0;operation=0;accepted=True;ack=True;redraw=[]
def edit_hook(vm,pc,size,ctx):
 if pc in [0x47f1fe,0x47f219,0x47f265,0x47f3fc]:
  if pc==0x47f3fc:redraw.append('grid')
  vm.reg_write(UC_X86_REG_EIP,pc+size);return
 ins=cache.get(pc)
 if ins is None:ins=next(md.disasm(bytes(vm.mem_read(pc,size)),pc));cache[pc]=ins
 if ins.mnemonic=='call'and ins.operands[0].type==CS_OP_IMM:
  target=ins.operands[0].imm;esp=vm.reg_read(UC_X86_REG_ESP)
  if target==0x87d220:
   vm.mem_write(vm.reg_read(UC_X86_REG_EDX),struct.pack('<4I',*selection));vm.reg_write(UC_X86_REG_EIP,pc+size);return
  if target==0x4ec19c:
   assert r(vm.reg_read(UC_X86_REG_ECX))==0
   w(vm.reg_read(UC_X86_REG_EDX),requested);w(vm.reg_read(UC_X86_REG_ECX),operation);w(popup+0x2f4,int(accepted));vm.reg_write(UC_X86_REG_EIP,pc+size);return
  if target in [0x85d4a4,0x7dfb80,0x404718]:vm.reg_write(UC_X86_REG_EIP,pc+size);return
  if target==0x41208c:
   ptr=r(esp);w(ptr,0);vm.reg_write(UC_X86_REG_EAX,ptr);vm.reg_write(UC_X86_REG_EIP,pc+size);return
  if target in [0xadfbc4,0xadf9d8]:
   w(r(esp),r(r(esp+4)));vm.reg_write(UC_X86_REG_EIP,pc+size);return
  if target==0x550bb0:
   flags=vm.reg_read(UC_X86_REG_EDX);value=struct.unpack('<i',u.mem_read(esp,4))[0]
   writes.append(dict(record=flags&255,signed=bool(flags&1024),row=vm.reg_read(UC_X86_REG_ECX),column=r(esp+4),value=value))
   vm.reg_write(UC_X86_REG_ESP,esp+8);vm.reg_write(UC_X86_REG_EAX,int(ack));vm.reg_write(UC_X86_REG_EIP,pc+size);return
 return hook(vm,pc,size,ctx)
u.hook_add(UC_HOOK_CODE,edit_hook)
def signed32(n):return (n+2**31)%2**32-2**31
def expected(base,op,value,limited):
 n=value if op==0 else signed32(base+value)if op==1 else signed32(int(base*(1+value/100)))
 if limited:n=max(-50,min(50,n))
 return max(-127,min(128,n))
def state(grid):
 for row in range(12):
  for c in range(6):w(obj+0xfd4+row*24+c*4,grid[row][c])
 w(obj+0x1418,128)
def check(before,changes,dirty=True):
 after=bytearray(before)
 if dirty:
  after[0x37e0]=1
  value=struct.unpack('<I',after[0x1418:0x141c])[0]&~128
  after[0x1418:0x141c]=struct.pack('<I',value)
 for row,c,value in changes:after[0xfd4+row*24+c*4:0xfd4+row*24+c*4+4]=struct.pack('<i',value)
 actual=bytes(u.mem_read(obj,0x8000));assert actual==bytes(after),[(hex(i),after[i],actual[i])for i in range(len(after))if after[i]!=actual[i]][:20]
cases=[]
for role in range(2):
 w(0xc304cc,role_ptrs[role])
 for base in range(-128,128):
  for operation in range(3):
   for requested in [-999999999,-100,-99,-50,-33,-1,0,1,33,50,99,100,2147483647]:
    w(obj+0xfd4,base);w(frame-0x30,operation);w(frame-0x2c,requested);w(frame-0x34,0);u.reg_write(UC_X86_REG_EBP,frame)
    before=bytes(u.mem_read(obj,0x8000))
    # run has no EDI argument; the arithmetic body preserves the outer form EDI.
    u.reg_write(UC_X86_REG_EDI,form_addr);run(0x47f2ca,ebx=0,end=0x47f390)
    result=struct.unpack('<i',u.mem_read(obj+0xfd4,4))[0];assert result==expected(base,operation,requested,role==0),(role,base,operation,requested,result,expected(base,operation,requested,role==0))
    assert writes==[dict(record=235,signed=True,row=0,column=0,value=result)];check(before,[(0,0,result)])
    cases.append([role,operation,base,requested,result])
full=[];pattern=[-128,-127,-51,-50,-1,0,1,49,50,51,126,127]
for role in range(3):
 w(0xc304cc,role_ptrs[role])
 for rect in [(0,0,0,0),(0,0,5,11),(1,3,4,7),(5,11,5,11)]:
  for operation in range(3):
   for requested in [-99,-1,1,99]:
    grid=[[pattern[(row*6+c)%len(pattern)]for c in range(6)]for row in range(12)];state(grid);before=bytes(u.mem_read(obj,0x8000));selection=tuple(x+1 for x in rect);redraw.clear();run(0x47f184,eax=form_addr)
    left,top,right,bottom=rect;changes=[(row,c,expected(grid[row][c],operation,requested,role==0))for row in range(top,bottom+1)for c in range(left,right+1)]
    assert [x for x in writes if x['record']!=53]==[dict(record=235,signed=True,row=row,column=c,value=value)for row,c,value in changes]and redraw==['grid'];assert [x for x in writes if x['record']==53]==[dict(record=53,width=1,value=0,index=0)];check(before,changes)
    full.append(dict(role=role,rectangle=list(rect),operation=operation,value=requested,after=[[row,c,value]for row,c,value in changes]))
accepted=False;before=bytes(u.mem_read(obj,0x8000));redraw.clear();run(0x47f184,eax=form_addr);assert not writes and not redraw;check(before,[],False)
# Setter alone: complete signed-byte neighbourhood and explicit 128 cache/wire
# mismatch, ACK failures, and offline cache guard. Never address hidden/aliased cells.
setters=[]
for value in range(-256,257):
 w(obj+0xfd4,17);before=bytes(u.mem_read(obj,0x8000));run(0x50274c,struct.pack('<i',value),eax=obj,edx=0,ecx=0)
 result=max(-127,min(128,value));assert writes==[dict(record=235,signed=True,row=0,column=0,value=result)];check(before,[(0,0,result)]);setters.append([value,result,signed32(result)if result<128 else -128])
ack=False;w(obj+0xfd4,17);before=bytes(u.mem_read(obj,0x8000));run(0x50274c,struct.pack('<i',1),eax=obj,edx=0,ecx=0);assert len(writes)==1;check(before,[])
u.mem_write(obj+0x3d2,b'\0');before=bytes(u.mem_read(obj,0x8000));run(0x50274c,struct.pack('<i',1),eax=obj,edx=0,ecx=0);assert not writes;check(before,[])
report=dict(exe_sha256=sha,scope=scope,arithmetic=cases,events=full,setters=setters,standard_role=0,standard_result_bounds=[-50,50],input_max_length=10,operations=['set','add','percent'],routines={})
for name,start,end in [('edit',0x47f184,0x47f42f),('setter',0x50274c,0x5027e8),('role',0x4328a0,0x43290e),('integer_dialog',0x4ec19c,0x4ec231),('close_integer',0x4ec374,0x4ec3f4),('truncate',0xad711c,0xad714c)]:
 raw=bytes(u.mem_read(start,end-start));report['routines'][name]=dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(raw).hexdigest())
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print(f'Verified {len(cases)} native arithmetic cases, {len(full)} complete selection events and {len(setters)} setter boundaries, cancellation/NACK/offline guards')
