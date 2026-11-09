#!/usr/bin/env python3
"""Execute calibration numeric bindings and complete Enter handlers in isolation.

Original EXE helpers run with intercepted transport/UI/numeric boundaries. No
application entrypoint, import, serial device, OS or window can execute. This
establishes codecs and write effects, not product eligibility or ECU acceptance.
"""
scope=__doc__
from pathlib import Path
source=Path(__file__).with_name('monofuel_evidence.py').read_text().split('mode_cases=[]')[0]
source=source.replace('u.hook_add(UC_HOOK_CODE,hook)','prior=u.hook_add(UC_HOOK_CODE,hook)')
exec(compile(source,str(Path(__file__).with_name('monofuel_evidence.py')),'exec'))
u.hook_del(prior)
pure.update([0x503258,0x5032c4,0x503420,0x5034a0,0xad6eac,0xad70e4,0xad6dbc,0x8c1e1c])
curve=json.loads((Path(__file__).resolve().parents[1]/'internal/temperature/sensor_curves.json').read_text())['curves']['default']
w(0xc3060c,len(curve['adc']));w(0xc30610,curve['base_c']);w(0xc30614,curve['step_c'])
for i,value in enumerate(curve['adc']):w(0xb8f240+i*4,value)
w(0xc30620,len(curve['adc']));w(0xc30624,curve['base_c']);w(0xc30628,curve['step_c'])
for i,value in enumerate(curve['adc']):w(0xb8f308+i*4,value)
def round_widget(value,precision):
 u.mem_write(widget+0x2e0,struct.pack('<d',precision))
 run(0x8c1c70,struct.pack('<d',value),eax=widget,end=0x8c1d26)
 return struct.unpack('<d',u.mem_read(widget+0x2f8,8))[0]

def calibration_hook(vm,pc,size,context):
 ins=cache.get(pc)
 if ins is None:ins=next(md.disasm(bytes(vm.mem_read(pc,size)),pc));cache[pc]=ins
 if ins.mnemonic=='call' and ins.operands[0].type==CS_OP_IMM and ins.operands[0].imm==0x550bb0:
  esp=vm.reg_read(UC_X86_REG_ESP);flags=vm.reg_read(UC_X86_REG_EDX)
  writes.append(dict(record=flags&255,width=2 if flags&512 else 1,row=vm.reg_read(UC_X86_REG_ECX),column=r(esp+4),value=r(esp)))
  vm.reg_write(UC_X86_REG_ESP,esp+8);vm.reg_write(UC_X86_REG_EAX,1);vm.reg_write(UC_X86_REG_EIP,pc+size);return
 return hook(vm,pc,size,context)
u.hook_add(UC_HOOK_CODE,calibration_hook)
# Name/offset bindings come from the original published primary-form field table.
table=0xb6bb2c;count=struct.unpack('<H',bytes(u.mem_read(table,2)))[0];at=table+6;fields={}
for _ in range(count):
 offset,kind,length=struct.unpack('<IHB',bytes(u.mem_read(at,7)))
 name=bytes(u.mem_read(at+7,length)).decode('ascii');at+=7+length;fields[name]=offset

specs=[
 ('EditGiriAutotaratura',0x744,150,-1,500,3500,1,0x4347d7),
 ('EditTempTaratura',0x73c,144,-1,20,80,1,0x4347c5),
 ('EditScartoMinAlMin',0x904,147,-1,0,1,.02,0x4347e9),
 ('EditSafetyTime',0x90c,122,-1,5,30,1,0x434831),
 ('EditDeltaK',0x910,151,0,1,2,1,0x4347fb),
 ('EditNumControlli',0x924,151,1,1,10,1,0x43480d),
 ('EditNumControlliOk',0x920,151,2,1,10,1,0x43481f),
 ('EditMinUgelli',0xe14,219,2,0,300,1,0x4346ed),
 ('EditMaxUgelli',0xe20,219,3,0,300,1,0x4346ff),
]
profiles=[]
for name,offset,enum,index,lo,hi,step,constructor in specs:
 props=controls[name];assert fields[name]==offset and props.get('DataIndex',-1)==index
 assert props.get('MinValue',0)==lo and props['MaxValue']==hi and props['Precision']==step
 w(form_addr+offset,widget);w(widget+0x304,0xffffffff);w(widget+0x308,index)
 # Execute the real two-instruction enum binding, with an explicit form model.
 run(constructor,eax=form_addr,edx=form_addr,ecx=form_addr,end=constructor+16)
 assert not writes and r(widget+0x304)==enum
 cases=[]
 for n in range(round((hi-lo)/step)+1):
  numeric=round(lo+n*step,8);displayed.clear()
  run(0x44dd4c,eax=form_addr,edx=widget,ecx=key)
  actual=[x for x in writes if x['record']!=53]
  assert len(actual)==1 and len(displayed)==1,(name,n,actual,displayed)
  cases.append([numeric,actual[0],displayed[0],round_widget(displayed[0],step)])
 u.mem_write(key,b'x\0');run(0x44dd4c,eax=form_addr,edx=widget,ecx=key);assert not writes;u.mem_write(key,b'\r\0')
 profiles.append(dict(control=name,offset=hex(offset),enum=enum,index=index,min=lo,max=hi,step=step,constructor=hex(constructor),cases=cases))

# Synthetic return shim captures the original getter's ST(0), never modifying EXE bytes.
return_value=obj+0x52000;getter_bridge=obj+0x51000
program=b'\x68'+struct.pack('<I',144)+b'\x68'+struct.pack('<I',obj)
program+=b'\xe8'+struct.pack('<i',0x507eac-(getter_bridge+len(program)+5))
program+=b'\x83\xc4\x08\xdd\x1d'+struct.pack('<I',return_value)+b'\xc3'
u.mem_write(getter_bridge,program)
temperature_profiles=[]
curves=json.loads((Path(__file__).resolve().parents[1]/'internal/temperature/sensor_curves.json').read_text())['curves']
for gas,name in enumerate(['default','gas1','gas2']):
 curve=curves[name];w(obj+0x20e8,gas<<5)
 w(0xc30620,len(curve['adc']));w(0xc30624,curve['base_c']);w(0xc30628,curve['step_c'])
 for i,value in enumerate(curve['adc']):w(0xb8f308+i*4,value)
 w(widget+0x304,144);w(widget+0x308,0xffffffff);rows=[]
 for numeric in range(20,81):
  displayed.clear();run(0x44dd4c,eax=form_addr,edx=widget,ecx=key)
  actual=[x for x in writes if x['record']!=53];assert len(actual)==1 and len(displayed)==1
  rows.append([numeric,actual[0]['value'],displayed[0],round_widget(displayed[0],1)])
 reading=[]
 for raw in range(256):
  w(obj+0x23a4,raw);run(getter_bridge)
  engineering=struct.unpack('<d',u.mem_read(return_value,8))[0]
  reading.append([raw,engineering,round_widget(engineering,1)])
 temperature_profiles.append(dict(gas_code=gas,curve=name,cases=rows,raw_readings=reading))
tolerance=[];props=controls['EditScartoMinFuoriMin'];assert props['Precision']==.02 and props['MinValue']==.02 and props['MaxValue']==1
w(widget+0xc,props.get('Tag',0))
for n in range(1,51):
 numeric=n/50;displayed.clear();run(0x45bfa4,eax=form_addr,edx=widget,ecx=key)
 actual=[x for x in writes if x['record']!=53];assert len(actual)==1 and len(displayed)==1
 tolerance.append([numeric,actual[0],displayed[0],round_widget(displayed[0],.02)])

defaults=[];w(form_addr+0x87c,widget)
for flag1 in [9344,9346,1152,1154,1168,1170]:
 w(obj+0x235c,flag1);cases=[];column=None
 for n in range(100,1001):
  for row in range(8):
   for col in range(2):w(obj+0x10f8+row*8+col*4,100+row*2+col)
  numeric=n/100;displayed.clear();run(0x4709d8,eax=form_addr,ecx=key)
  actual=[x for x in writes if x['record']!=53]
  assert len(actual)==8 and len(displayed)==8
  col=actual[0]['column'];raw=actual[0]['value']
  assert all(x==dict(record=143,width=2,row=row,column=col,value=raw)for row,x in enumerate(actual))
  assert all(r(obj+0x10f8+row*8+col*4)==raw and r(obj+0x10f8+row*8+(1-col)*4)==100+row*2+(1-col)for row in range(8))
  assert all(v==displayed[0]for v in displayed)
  if column is None:column=col
  assert column==col
  cases.append([numeric,raw,displayed[0],round_widget(displayed[0],.01)])
 defaults.append(dict(flag1=flag1,column=column,cases=cases))
u.mem_write(key,b'x\0');run(0x4709d8,eax=form_addr,ecx=key);assert not writes
def code(lo,hi):
 for _,v,n,r0 in sections:
  if 0x400000+v<=lo<hi<=0x400000+v+n:return b[r0+lo-0x400000-v:r0+hi-0x400000-v]
 raise ValueError(hex(lo))
report=dict(exe_sha256=sha,scope=scope,generic=profiles,temperature_profiles=temperature_profiles,tolerance=tolerance,default_time=defaults,
 routines={name:dict(start=hex(lo),end=hex(hi),sha256=hashlib.sha256(code(lo,hi)).hexdigest())for name,lo,hi in [('generic_enter',0x44dd4c,0x44de33),('tolerance_enter',0x45bfa4,0x45bfeb),('default_time_enter',0x4709d8,0x470a90)]})
a.output.write_text(json.dumps(report,indent=2)+'\n');print('Verified calibration bindings and all supported numeric inputs; no real serial I/O')
