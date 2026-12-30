#!/usr/bin/env python3
"""Execute the native map-K selector, cache setter and readback conversions.
UI choice/read-only and all transport are intercepted. No entrypoint, OS, Wine,
window or real serial device executes. Firmware fuelling effects are not inferred.
"""
scope=__doc__
from pathlib import Path
source=Path(__file__).with_name('monofuel_evidence.py').read_text().split('mode_cases=[]')[0]
source=source.replace('u.hook_add(UC_HOOK_CODE,hook)','prior=u.hook_add(UC_HOOK_CODE,hook)')
exec(compile(source,str(Path(__file__).with_name('monofuel_evidence.py')),'exec'))
u.hook_del(prior)
pure.update([0x504c74,0x507eac,0x504c30])
w(form_addr+0xfc8,widget)
assert controls['ComboKMappa']['Items.Strings']==['1','1.5','2','2.5']
expected=[128,85,64,51]
def factor_hook(vm,pc,size,ctx):
 if pc==0x488cda:
  vm.reg_write(UC_X86_REG_EAX,choice);vm.reg_write(UC_X86_REG_EIP,pc+size);return
 return hook(vm,pc,size,ctx)
u.hook_add(UC_HOOK_CODE,factor_hook)
# Independent static switch routing links engineering188 to the reciprocal body.
index=bytes(u.mem_read(0x507ed4+188,1))[0]
assert r(0x507fcc+index*4)==0x50836c
assert struct.unpack('<f',u.mem_read(0x509034,4))[0]==128
result=obj+0x51000;bridge=result+0x100
program=b'\x68'+struct.pack('<I',188)+b'\x68'+struct.pack('<I',obj)
program+=b'\xe8'+struct.pack('<i',0x507eac-(bridge+len(program)+5))+b'\x83\xc4\x08\xdd\x1d'+struct.pack('<I',result)+b'\xc3'
u.mem_write(bridge,program)
readback=[];setters=[]
for raw in range(256):
 w(obj+0x2444,raw);run(0x504c30,eax=obj);index=u.reg_read(UC_X86_REG_EAX)
 assert index==(3 if raw<=51 else 2 if raw<=64 else 1 if raw<=85 else 0)
 run(bridge);factor=struct.unpack('<d',u.mem_read(result,8))[0];assert abs(factor-(128/raw if raw else 1))<1e-12
 readback.append([raw,index,factor])
 for choice in range(4):
  w(obj+0x2444,raw);before=bytes(u.mem_read(obj,0x8000));run(0x504c74,eax=obj,edx=choice)
  assert writes==[dict(record=188,width=1,value=expected[choice])]
  after=bytearray(before);after[0x2444:0x2448]=struct.pack('<I',expected[choice]);assert bytes(u.mem_read(obj,0x8000))==bytes(after)
  setters.append([raw,choice,expected[choice]])
handlers=[]
for flag in [9344,1152,1168]:
 for choice in range(4):
  for keycode in [13,120]:
   for readonly in [False,True]:
    w(obj+0x235c,flag);w(obj+0x2444,129);w(obj+0x1418,128);u.mem_write(key,struct.pack('<H',keycode));before=bytes(u.mem_read(obj,0x8000));run(0x488cb8,eax=form_addr,ecx=key)
    active=keycode==13 and not readonly;assert len(writes)==int(active)
    after=bytearray(before)
    if active:assert writes==[dict(record=188,width=1,value=expected[choice])];after[0x2444:0x2448]=struct.pack('<I',expected[choice])
    assert bytes(u.mem_read(obj,0x8000))==bytes(after)
    handlers.append([flag,choice,keycode,readonly,active])
report=dict(exe_sha256=sha,scope=scope,labels=['1','1.5','2','2.5'],raw_values=expected,readback=readback,setters=setters,handlers=handlers,routines={})
for name,start,end in [('enter',0x488cb8,0x488cf0),('choice_getter',0x504c30,0x504c71),('choice_setter',0x504c74,0x504d17),('engineering188',0x50836c,0x508397)]:
 raw=bytes(u.mem_read(start,end-start));report['routines'][name]=dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(raw).hexdigest())
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print(f'Verified {len(readback)} raw readbacks, {len(setters)} setters and {len(handlers)} complete Enter events')
