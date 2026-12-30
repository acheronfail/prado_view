#!/usr/bin/env python3
"""Verify native pressure selectors, reducer-temperature switch and curve params.
Selection/numeric getters, numeric assignments, redraw/focus and refresh are
explicitly modeled. Original handlers, flag/parameter setters and getters run;
all transport calls are intercepted. No UI, OS, Wine or actual serial executes.
Gas/engine source migrations are independently audited by the complete parent
trace, not reduced to flag writes in this proof.
"""
scope=__doc__
from pathlib import Path
source=Path(__file__).with_name('monofuel_evidence.py').read_text().split('mode_cases=[]')[0]
source=source.replace('u.hook_add(UC_HOOK_CODE,hook)','prior=u.hook_add(UC_HOOK_CODE,hook)')
exec(compile(source,str(Path(__file__).with_name('monofuel_evidence.py')),'exec'));u.hook_del(prior)
pure.update([0x503774,0x503784])
for name,tag,lo,hi in [('EditRPullUp',0,1,5000),('EditDeltaT',1,1,100),('EditTMin',2,-40,120),('EditTMax',3,0,180)]:
 props=controls[name];assert props.get('Tag',0)==tag and props.get('MinValue',0)==lo and props['MaxValue']==hi and props['Precision']==1

for i,off in enumerate([0x7d4,0x7d8,0x830,0x808,0x804,0x818,0x814,0x820]):w(form_addr+off,widget+0x100*i);w(widget+0x100*i,obj+0x14000)
numeric={};assigned=[];ui={};meter=measured=0;checked=False
read_sites=[0x454a81,0x454a93,0x454aab,0x454ad2]
def controls_hook(vm,pc,size,ctx):
 if pc in read_sites:
  ptr=vm.reg_read(UC_X86_REG_EAX);vm.reg_write(UC_X86_REG_EAX,meter if ptr==r(form_addr+0x7d4)else measured);vm.reg_write(UC_X86_REG_EIP,pc+size);return
 if pc==0x45ac6c:vm.reg_write(UC_X86_REG_EAX,int(checked));vm.reg_write(UC_X86_REG_EIP,pc+size);return
 if pc in [0x454b0f,0x454b67,0x45ac32]:vm.reg_write(UC_X86_REG_EIP,pc+size);return
 ins=cache.get(pc)
 if ins is None:ins=next(md.disasm(bytes(vm.mem_read(pc,size)),pc));cache[pc]=ins
 if ins.mnemonic=='call'and ins.operands[0].type==CS_OP_IMM:
  target=ins.operands[0].imm
  if target==0x8c1a5c:vm.reg_write(UC_X86_REG_EAX,numeric[vm.reg_read(UC_X86_REG_EAX)]);vm.reg_write(UC_X86_REG_EIP,pc+size);return
  if target==0x8c1a78:
   ptr=vm.reg_read(UC_X86_REG_EAX);value=vm.reg_read(UC_X86_REG_EDX);value=value if value<2**31 else value-2**32;numeric[ptr]=value;assigned.append([ptr-widget,value]);vm.reg_write(UC_X86_REG_EIP,pc+size);return
  if target in [0x454c38,0x733778,0x743c9c,0x87d75c,0x87d744,0x87d2a4]:vm.reg_write(UC_X86_REG_EIP,pc+size);return
 return hook(vm,pc,size,ctx)
u.hook_add(UC_HOOK_CODE,controls_hook)
def seed(f1=9344,f2=137):
 w(obj+0x235c,f1);w(obj+0x2360,f2);w(obj+0x1418,128);u.mem_write(obj+0x37e0,b'\0')
pressure=[]
for flag in [1152,1168,9344,9360]:
 for meter in [0,1]:
  for measured in [0,1]:
   for readonly in [False,True]:
    for keycode in [13,120]:
     seed(flag);u.mem_write(key,struct.pack('<H',keycode));run(0x454a58,eax=form_addr,edx=r(form_addr+0x7d4),ecx=key)
     active=not readonly and keycode==13;after=(flag&~0x2010)|(16 if meter else 0)|(8192 if meter!=measured else 0)
     assert r(obj+0x235c)==(after if active else flag)and r(obj+0x2360)==137
     record3=[x for x in writes if x['record']==3];assert len(record3)==(2 if active else 0)
     if active:assert record3[-1]['value']==[after,137]
     else:assert not writes
     pressure.append([flag,meter,measured,readonly,keycode,r(obj+0x235c)])
readonly=False;radio=[]
for flag in [1152,1168,9344,9360]:
 for tag in [0,1]:
  seed(flag);w(widget+0xc,tag);run(0x454a30,eax=form_addr,edx=widget)
  expected=(flag|8)if tag else flag&~8;assert r(obj+0x235c)==expected
  assert [x for x in writes if x['record']==3]==[dict(record=3,width=2,value=[expected,137])]
  radio.append([flag,tag,expected])
reducer=[]
for bits in range(8):
 for checked in [False,True]:
  for loading in [False,True]:
   seed(f2=136|bits);u.mem_write(form_addr+0x1190,bytes([loading]));run(0x45ac58,eax=form_addr)
   expected=((136|bits)&~1)|int(checked)if not loading else 136|bits
   assert r(obj+0x2360)==expected and r(obj+0x235c)==9344
   assert len([x for x in writes if x['record']==3])==int(not loading)
   reducer.append([136|bits,checked,loading,expected])
# Complete numeric Exit bodies, with native cache getters/setters. Model input
# controls as supplied whole numbers; host focus and status rendering are inert.
parameters=[]
u.mem_write(form_addr+0x1890,b'\1')
for tag,off,inputs in [(0,0x808,range(1,5001)),(1,0x804,range(1,101)),(2,0x818,range(-40,121)),(3,0x814,range(0,181))]:
 sender=r(form_addr+off);w(sender+0xc,tag)
 for value in inputs:
  seed();assigned.clear();initial=[18,92,5,-20,30]
  for i,n in enumerate(initial):w(obj+0x2220+i*4,n)
  numeric.clear();numeric.update({r(form_addr+0x808):4700,r(form_addr+0x804):5,r(form_addr+0x818):-20,r(form_addr+0x814):130});numeric[sender]=value
  run(0x45a9d8,eax=form_addr,edx=sender)
  raw=[struct.unpack('<i',u.mem_read(obj+0x2220+i*4,4))[0]for i in range(5)];expected=initial[:]
  if tag==0:expected[0]=value//256;expected[1]=value%256
  elif tag==1:expected[2]=value
  elif tag==2:expected[3]=value
  else:expected[4]=min(30,(value-initial[3])//initial[2])
  assert raw==expected,(tag,value,raw,expected)
  assert numeric[r(form_addr+0x808)]==((raw[0]&255)<<8)|(raw[1]&255)
  assert numeric[r(form_addr+0x814)]==raw[3]+raw[4]*raw[2]
  assert all(x['record']in [138,53]for x in writes)
  parameters.append([tag,value,raw,numeric[r(form_addr+0x814)]])
# Count/bound normalization is explicit even when requested max <= current min.
for minimum in [0,120]:
 seed();initial=[18,92,5,minimum,30]
 for i,n in enumerate(initial):w(obj+0x2220+i*4,n)
 numeric={r(form_addr+0x808):4700,r(form_addr+0x804):5,r(form_addr+0x818):minimum,r(form_addr+0x814):0}
 sender=r(form_addr+0x814);w(sender+0xc,3);run(0x45a9d8,eax=form_addr,edx=sender)
 assert r(obj+0x2230)==1 and numeric[sender]==minimum+5
report=dict(exe_sha256=sha,scope=scope,pressure=pressure,map_source=radio,reducer_changeover=reducer,parameter_cases=parameters,pressure_mask=8208,temperature_mask=7,engine_parameter_record=138,engine_curve_record=139,routines={})
for name,start,end in [('pressure_combo',0x454a58,0x454b77),('map_source',0x454a30,0x454a57),('reducer_checkbox',0x45ac58,0x45ac88),('gas_checkbox',0x45ac88,0x45ad58),('engine_checkbox',0x45ad58,0x45ae90),('temperature_parameters',0x45a9d8,0x45ac58),('mode_setter',0x500058,0x500cad),('custom_engine_curve',0x504740,0x5047f1)]:
 raw=bytes(u.mem_read(start,end-start));report['routines'][name]=dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(raw).hexdigest())
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print(f'Verified {len(pressure)} pressure events, {len(radio)} MAP source events, {len(reducer)} reducer events and {len(parameters)} numeric parameter bodies')
