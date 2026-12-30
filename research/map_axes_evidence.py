#!/usr/bin/env python3
"""Execute the K-cell-centres dialog's complete OK handler and axis codecs.

All UI numeric values, messages, focus/close and transport are intercepted. The
original ordering checks, RPM/time setters, metadata and getters execute. No
application entrypoint, import, OS, Wine, window or real serial device executes.
"""
scope=__doc__
from pathlib import Path
source=Path(__file__).with_name('monofuel_evidence.py').read_text().split('mode_cases=[]')[0]
source=source.replace('u.hook_add(UC_HOOK_CODE,hook)','prior=u.hook_add(UC_HOOK_CODE,hook)')
exec(compile(source,str(Path(__file__).with_name('monofuel_evidence.py')),'exec'))
u.hook_del(prior)
assert r(0xb8acf8)==0xb8ad50 and r(0xb8ad50-0x38)==0xb8b425
assert bytes(u.mem_read(0xb8b425,18))==b'\x11TFormCentriCelleK'
at=0xb8aed8;count=struct.unpack('<H',bytes(u.mem_read(at,2)))[0];at+=6;published={}
for _ in range(count):
 offset,kind,length=struct.unpack('<IHB',bytes(u.mem_read(at,7)));name=bytes(u.mem_read(at+7,length)).decode('ascii');at+=7+length;published[name]=offset
assert published['EditRifGiri0']==0x450 and published['NumEditRifMap0']==0x408
pure.update([0x502534,0x50253c,0x501c00,0x501cdc,0x501bdc,0x501c64])
axis_form=next(f for f in extract(a.exe)['forms']if f['class']=='TFormCentriCelleK')
fields={c['name']:c['properties']for c in walk(axis_form)}
for i in range(12):
 assert fields[f'EditRifGiri{i}']['MinValue']==200 and fields[f'EditRifGiri{i}']['MaxValue']==8000 and fields[f'EditRifGiri{i}']['Precision']==1
 assert fields[f'NumEditRifMap{i}']['MaxValue']==30 and fields[f'NumEditRifMap{i}']['Precision']==0.01
rpm_widgets=[obj+0x18000+i*0x400 for i in range(12)]
time_widgets=[obj+0x1c000+i*0x400 for i in range(12)]
for widgets,offset in [(rpm_widgets,0x450),(time_widgets,0x408)]:
 w(form_addr+offset,widgets[0])
 for i,ptr in enumerate(widgets):w(ptr+0x314,widgets[i+1]if i<11 else 0)
closed=[];focus=[];messages=[]
def axes_hook(vm,pc,size,ctx):
 ins=cache.get(pc)
 if ins is None:ins=next(md.disasm(bytes(vm.mem_read(pc,size)),pc));cache[pc]=ins
 if ins.mnemonic=='call' and ins.operands[0].type==CS_OP_IMM:
  target=ins.operands[0].imm
  if target==0x8c1a5c:
   ptr=vm.reg_read(UC_X86_REG_EAX);vm.reg_write(UC_X86_REG_EAX,rpm[rpm_widgets.index(ptr)]);vm.reg_write(UC_X86_REG_EIP,pc+size);return
  if target==0x8c1b24:
   ptr=vm.reg_read(UC_X86_REG_EAX);u.mem_write(number_ptr,struct.pack('<d',times[time_widgets.index(ptr)]))
   program=b'\xdd\x05'+struct.pack('<I',number_ptr);program+=b'\xe9'+struct.pack('<i',pc+size-(number_bridge+len(program)+5))
   u.mem_write(number_bridge,program);u.ctl_remove_cache(number_bridge,number_bridge+len(program));vm.reg_write(UC_X86_REG_EIP,number_bridge);return
  if target in [0x85af24,0x8589f4,0x85fdd4]:
   if target==0x85af24:closed.append(True)
   elif target==0x8589f4:focus.append(vm.reg_read(UC_X86_REG_EDX))
   else:messages.append(True)
   vm.reg_write(UC_X86_REG_EIP,pc+size);return
 return hook(vm,pc,size,ctx)
u.hook_add(UC_HOOK_CODE,axes_hook)
def seed():
 w(obj+0x8c8,12);w(obj+0x8cc,12);w(obj+0x1418,128)
 for i in range(12):w(obj+0x838+i*4,(i+1)*500);w(obj+0x868+i*4,1000+i*500)
 for i in range(156):w(obj+0x5c8+i*4,100+i%100)
 for i in range(16):w(obj+0xf94+i*4,i-8)
 closed.clear();focus.clear();messages.clear()
def state():return [r(obj+0x838+i*4)for i in range(12)],[r(obj+0x868+i*4)for i in range(12)]
def safe_siblings():
 assert [r(obj+0x5c8+i*4)for i in range(156)]==[100+i%100 for i in range(156)]
 assert [r(obj+0xf94+i*4)for i in range(16)]==[(i-8)&0xffffffff for i in range(16)]
# Timer2560 has0.00256ms per stored word. Original setter adds0.5 then truncates.
conversions=[]
for hundredths in range(3001):
 wanted=hundredths/100;seed();run(0x501cdc,eax=obj,edx=0,args=struct.pack('<d',wanted))
 frames=[x for x in writes if x['record']!=53];assert len(frames)==1 and frames[0]['record']==55 and frames[0]['width']==2 and frames[0]['index']==0
 raw=frames[0]['value'];assert raw==int(wanted/0.00256+0.5) and state()[1][0]==raw
 # Read the actual getter through an x87 store bridge.
 end=tramp+0x800;u.mem_write(end,b'\xdd\x1d'+struct.pack('<I',number_ptr)+b'\xc3');run(0x501c64,eax=obj,edx=0,end=end)
 # Capture the returned x87 result with one isolated store instruction.
 boundary=stop;u.emu_start(end,end+6,count=1);display=struct.unpack('<d',u.mem_read(number_ptr,8))[0]
 assert abs(display-raw*0.00256)<1e-12,(wanted,raw,display);conversions.append([wanted,raw,display])
cases=[]
for flag in [9344,1152,1168]:
 for kind in ['valid','rpm-collision','rpm-reversed','time-collision','time-reversed','rounded-time-collision','zero-first']:
  seed();w(obj+0x235c,flag);rpm=[(i+1)*500 for i in range(12)];times=[2+i*2 for i in range(12)]
  rpm[4]=2600;times[3]=8.01
  if kind=='rpm-collision':rpm[4]=rpm[3]
  if kind=='rpm-reversed':rpm[4]=rpm[3]-1
  if kind=='time-collision':times[3]=times[2]
  if kind=='time-reversed':times[3]=times[2]-0.01
  if kind=='rounded-time-collision':times[0]=2.001;times[1]=2.002
  if kind=='zero-first':times[0]=0
  initial=state();run(0x4eb498,eax=form_addr);safe_siblings()
  actual=state();data=[x for x in writes if x['record']!=53]
  expected_rpm=initial[0]if kind.startswith('rpm-')else rpm
  expected_time=initial[1]if 'collision' in kind and kind!='rounded-time-collision' or kind=='time-reversed' or kind.startswith('rpm-')else [int(t/0.00256+0.5)for t in times]
  assert actual==(expected_rpm,expected_time),(kind,actual,expected_time)
  assert bool(closed)==(kind in ['valid','rounded-time-collision','zero-first'])
  assert len(focus)==(0 if closed else 1) and bool(messages)==bool(focus)
  if kind.startswith('time-'):assert [x['record']for x in data]==[61]*12 # Native has already written RPM.
  if kind.startswith('rpm-'):assert not data
  cases.append(dict(flag1=flag,kind=kind,rpm=rpm,times=times,after_rpm=actual[0],after_time=actual[1],closed=bool(closed),writes=data))
report=dict(exe_sha256=sha,scope=scope,form='TFormCentriCelleK',routing=dict(primary_button='0x4559d0',constructor='0x4ea4ac',class_pointer='0xb8acf8',vmt='0xb8ad50',class_name='0xb8b425'),bounds=dict(rpm=[200,8000,1],time=[0,30,0.01]),conversions=conversions,cases=cases,routines={})
for name,start,end in [('ok',0x4eb498,0x4eb6c3),('rpm_get',0x501bdc,0x501c00),('rpm_set',0x501c00,0x501c63),('time_get',0x501c64,0x501cc6),('time_set',0x501cdc,0x501da4)]:
 raw=bytes(u.mem_read(start,end-start));report['routines'][name]=dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(raw).hexdigest())
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print(f'Verified {len(conversions)} time conversions and {len(cases)} complete axis commits')
