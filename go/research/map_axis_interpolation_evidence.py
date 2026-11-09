#!/usr/bin/env python3
"""Execute native axis interpolation plus numeric-widget rounding and commit.

Full interpolation events execute, along with the original integer setter and
floating setter's rounding/cache assignment. UI formatting/parser reads, focus,
messages and transport are intercepted; no entrypoint, OS, Wine or serial access.
"""
scope=__doc__
from pathlib import Path
source=Path(__file__).with_name('map_axes_evidence.py').read_text().split('# Timer2560')[0]
source=source.replace('u.hook_add(UC_HOOK_CODE,axes_hook)','axes_prior=u.hook_add(UC_HOOK_CODE,axes_hook)')
exec(compile(source,str(Path(__file__).with_name('map_axes_evidence.py')),'exec'))
u.hook_del(axes_prior)
pure.update([0x8c1a5c,0x8c1a78,0x8c1c70,0x8c1e1c,0xad6eac,0xad70e4,0xad6dbc])
assert published['EditRifGiri11']==0x4ac and published['NumEditRifMap11']==0x43c
assert published['EditMaxValRpm']==0x4b8 and published['EditMaxValInj']==0x4c8
assert fields['EditMaxValRpm']['MinValue']==200 and fields['EditMaxValRpm']['MaxValue']==8000 and fields['EditMaxValRpm']['Precision']==1
assert fields['EditMaxValInj']['MinValue']==5 and fields['EditMaxValInj']['MaxValue']==30 and fields['EditMaxValInj']['Precision']==1
max_rpm=widget+0x400;max_time=widget+0x800
w(form_addr+0x4ac,rpm_widgets[-1]);w(form_addr+0x43c,time_widgets[-1]);w(form_addr+0x4b8,max_rpm);w(form_addr+0x4c8,max_time)
for ptr in rpm_widgets+[max_rpm]:u.mem_write(ptr+0x2e0,struct.pack('<d',1))
for ptr in time_widgets:u.mem_write(ptr+0x2e0,struct.pack('<d',.01))
u.mem_write(max_time+0x2e0,struct.pack('<d',1))
def value(ptr):return struct.unpack('<d',u.mem_read(ptr+0x2f8,8))[0]
def interpolation_hook(vm,pc,size,ctx):
 # Window/string work after the numeric cache assignment is excluded.
 if pc==0x8c1d26:vm.reg_write(UC_X86_REG_EIP,0x8c1d92);return
 if pc==0x8c1ad1:vm.reg_write(UC_X86_REG_EIP,0x8c1b09);return
 ins=cache.get(pc)
 if ins is None:ins=next(md.disasm(bytes(vm.mem_read(pc,size)),pc));cache[pc]=ins
 if ins.mnemonic=='call' and ins.operands[0].type==CS_OP_IMM:
  target=ins.operands[0].imm
  if target==0x8c1b24:
   ptr=vm.reg_read(UC_X86_REG_EAX);u.mem_write(number_ptr,struct.pack('<d',value(ptr)))
   program=b'\xdd\x05'+struct.pack('<I',number_ptr);program+=b'\xe9'+struct.pack('<i',pc+size-(number_bridge+len(program)+5))
   u.mem_write(number_bridge,program);u.ctl_remove_cache(number_bridge,number_bridge+len(program));vm.reg_write(UC_X86_REG_EIP,number_bridge);return
  if target in pure:return
 return axes_hook(vm,pc,size,ctx)
u.hook_add(UC_HOOK_CODE,interpolation_hook)
def widget_seed():
 seed()
 for i,ptr in enumerate(rpm_widgets):u.mem_write(ptr+0x2f8,struct.pack('<d',(i+1)*500))
 for i,ptr in enumerate(time_widgets):u.mem_write(ptr+0x2f8,struct.pack('<d',2+i*2))
def ui():return [int(value(ptr))for ptr in rpm_widgets],[value(ptr)for ptr in time_widgets]
rpm_cases=[]
for maximum in range(200,8001):
 widget_seed();initial=state();u.mem_write(max_rpm+0x2f8,struct.pack('<d',maximum));run(0x4eb7e0,eax=form_addr)
 points,time_points=ui();expected=[(maximum//12)*(i+1)for i in range(11)]+[maximum]
 assert points==expected and time_points==[2+i*2 for i in range(12)] and not writes and state()==initial
 safe_siblings();rpm_cases.append([maximum,points])
time_cases=[]
for maximum in range(5,31):
 widget_seed();initial=state();u.mem_write(max_time+0x2f8,struct.pack('<d',maximum));run(0x4eb868,eax=form_addr)
 rpm_points,points=ui();step=maximum/12;total=0;expected=[]
 for i in range(11):total+=step;expected.append(int(total*100+.5)/100)
 expected.append(maximum)
 assert rpm_points==[(i+1)*500 for i in range(12)] and all(abs(a-b)<1e-12 for a,b in zip(points,expected)) and not writes and state()==initial
 safe_siblings();time_cases.append([maximum,points])
commits=[]
for flag in [9344,1152,1168]:
 for rpm_max in [200,2399,2400,6000,7999,8000]:
  for time_max in [5,6,17,30]:
   widget_seed();w(obj+0x235c,flag);u.mem_write(max_rpm+0x2f8,struct.pack('<d',rpm_max));u.mem_write(max_time+0x2f8,struct.pack('<d',time_max))
   run(0x4eb7e0,eax=form_addr);run(0x4eb868,eax=form_addr);rpm,times=ui();assert not writes
   run(0x4eb498,eax=form_addr);safe_siblings();assert closed==[True]and not messages and not focus
   assert state()==(rpm,[int(t/.00256+.5)for t in times]);assert r(obj+0x235c)==flag and r(obj+0x2360)==137
   frames=[x for x in writes if x['record']!=53];assert [x['record']for x in frames]==[61]*12+[55]*12
   commits.append(dict(flag1=flag,rpm_max=rpm_max,time_max=time_max,rpm=rpm,times=times,time_words=state()[1]))
report=dict(exe_sha256=sha,scope=scope,rpm=rpm_cases,time=time_cases,commits=commits,routines={})
for name,start,end in [('rpm_interpolate',0x4eb7e0,0x4eb868),('time_interpolate',0x4eb868,0x4eb914),('integer_assignment',0x8c1a78,0x8c1b24),('float_assignment',0x8c1c70,0x8c1da3)]:
 raw=bytes(u.mem_read(start,end-start));report['routines'][name]=dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(raw).hexdigest())
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print(f'Verified {len(rpm_cases)} RPM and {len(time_cases)} time interpolations, plus {len(commits)} complete commits')
