#!/usr/bin/env python3
"""Verify native advanced-heating conversions, capability and runtime bounds.

No saved configuration is read. Original 8c8650/8c8ddc execute in Unicorn with
explicit metadata and the researched default reducer curve. Every external CALL
is whitelisted; entrypoints, imports, GUI and serial I/O are never available.
"""
import argparse,hashlib,json,struct
from pathlib import Path
from unicorn import Uc,UC_ARCH_X86,UC_MODE_32,UC_HOOK_CODE
from unicorn.x86_const import *
from capstone import Cs,CS_ARCH_X86,CS_MODE_32,CS_OP_IMM,CS_OP_MEM
from extract_dfm import extract
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--output',required=True,type=Path);a=p.parse_args()
b=a.exe.read_bytes();digest=hashlib.sha256(b).hexdigest()
if digest!='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433':p.error('unsupported inputs')
root=Path(__file__).resolve().parents[1]
u=Uc(UC_ARCH_X86,UC_MODE_32);u.mem_map(0x400000,0x1200000);u.mem_map(0x3000000,0x3000000)
pe=struct.unpack_from('<I',b,60)[0];n=struct.unpack_from('<H',b,pe+6)[0];opt=struct.unpack_from('<H',b,pe+20)[0]
for i in range(n):
 _,va,size,raw=struct.unpack_from('<4I',b,pe+24+opt+i*40+8);u.mem_write(0x400000+va,b[raw:raw+size])
def w(address,value):u.mem_write(address,struct.pack('<I',value&0xffffffff))
def r(address):return struct.unpack('<I',u.mem_read(address,4))[0]
curve=json.loads((root/'internal/temperature/sensor_curves.json').read_text())['curves']['default']
w(0xc3060c,len(curve['adc']));w(0xc30610,curve['base_c']);w(0xc30614,curve['step_c'])
for i,value in enumerate(curve['adc']):w(0xb8f240+i*4,value)
obj=0x3000000;vmt=obj+0x1000;sp=0x5fe0000;sentinel=0x5ff0000;result=sentinel+0x1000
# Return shim consumes the native ST(0) engineering result into a double.
u.mem_write(sentinel,b'\xdd\x1d'+struct.pack('<I',result)+b'\x90')
callbacks={'PreInj_temperaturaGasConvertToEcu':(0x551144,0x551170),
           'PreInj_tempoBenzMinConvertToEcu':(0x551188,0x5511a8),
           'PreInj_pressGasMaxConvertToEcu':(0x551104,0x551124)}
bridges=[sentinel+0x100,sentinel+0x200]
allowed={0xad6dbc,0x8c9c88,0xad711c,0x8c7e64,0xad6eac,0xad70e4,0x4f6364,0x4f61f8,0x5c5190}
allowed.update(x for pair in callbacks.values() for x in pair);allowed.update(bridges)
md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True;cache={}
def hook(u,address,size,_):
 ins=cache.get(address)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(address,size)),address));cache[address]=ins
 if ins.mnemonic!='call':return
 operand=ins.operands[0]
 if operand.type==CS_OP_IMM:target=operand.imm
 elif operand.type==CS_OP_MEM:
  mem=operand.mem
  if mem.index or mem.segment:raise ValueError('unhandled indexed/segment call')
  base=u.reg_read(globals()['UC_X86_REG_'+md.reg_name(mem.base).upper()]) if mem.base else 0
  target=r(base+mem.disp)
 else:raise ValueError('unhandled register call')
 if target==0x732148:
  visible.append(bool(u.reg_read(UC_X86_REG_EDX)&255));u.reg_write(UC_X86_REG_EIP,address+size);return
 if target==0x54f524:
  resets.append([u.reg_read(UC_X86_REG_ESP),r(u.reg_read(UC_X86_REG_ESP)+4)]);u.reg_write(UC_X86_REG_EIP,address+size);return
 if target not in allowed:raise ValueError(f'unhandled call {target:x} at {address:x}')
u.hook_add(UC_HOOK_CODE,hook)
def bridge(address,code,target):
 # Patch only the shim's own relative CALL; original executable bytes are inert
 # outside the isolated emulator and are never changed on disk.
 where=code.index(b'\xe8');code=code[:where+1]+struct.pack('<i',target-(address+where+5))+code[where+5:]
 u.mem_write(address,code)
 u.ctl_remove_cache(address,address+len(code))
 # The two shims are regenerated for each custom field; do not reuse stale
 # disassembly from a previous callback.
 for pc in list(cache):
  if address<=pc<address+len(code):del cache[pc]
def run(entry,args,physical=False,registers=None):
 w(sp,sentinel)
 u.mem_write(sp+4,args)
 u.reg_write(UC_X86_REG_ESP,sp);u.reg_write(UC_X86_REG_FPCW,0x1272)
 for reg,value in (registers or {}).items():u.reg_write(reg,value)
 end=sentinel+6 if physical else sentinel
 u.emu_start(entry,end,count=20000)
 if u.reg_read(UC_X86_REG_EIP)!=end:raise ValueError('instruction budget exhausted')
 return struct.unpack('<d',u.mem_read(result,8))[0] if physical else u.reg_read(UC_X86_REG_EAX)

components={c['name']:c for c in extract(a.exe)['forms']if c['name']=='StreamDati'for c in c['children']if c['name'].startswith('PreInj_')}
assert len(components)==5
published={}
for name,expected in [('PreInj_tempoPicco',0x220),('PreInj_tempoMantenimento',0x224),('PreInj_temperaturaGas',0x228),('PreInj_tempoBenzMin',0x22c),('PreInj_pressGasMax',0x230)]:
 token=name.encode();pos=b.find(token);offset,type_index,length=struct.unpack_from('<IHB',b,pos-7)
 assert offset==expected and type_index==6 and length==len(token)
 published[name]=dict(object_offset=offset,file_offset=hex(pos-7))
def walk(node):
 yield node
 for child in node.get('children',[]):yield from walk(child)
widgets={node['name']:node['properties']['Value']for form in extract(a.exe)['forms']if form['class']=='TFormConfig'for node in walk(form)if node['name']in ['RiscTempoPicco','RiscTempoMantenimento','RiscTempGas','RiscTempinjBenzMin','RiscPressGasMax']}
assert set(widgets.values())=={'StreamDati.'+name for name in components}

bounds_cases=[];resets=[];ecu=obj+0x10000;peak=obj+0x20000;pressure=obj+0x21000
for offset,ptr in [(0x220,peak),(0x230,pressure)]:w(ecu+offset,ptr)
w(0xc30608,ecu)
allowed.update([0x4ffd10,0x50905c,0x8c945c,0x5c5190])
boundary=0x549264
# Stop at the audited section's exact end, before the outer loader continues.
def bounds_stop(vm,address,size,_):
 if address==boundary:vm.emu_stop()
u.hook_add(UC_HOOK_CODE,bounds_stop)
for clock in [1280,2560,5120]:
 for ticks in [0,1,5,25,100,127,255,1000,65535]:
  for f1 in [9344,9346]:
   for mode,guard in [(0,0),(1,0),(2,0),(8,0),(32,0),(64,0),(64,1)]:
    w(ecu+0x2358,clock);w(ecu+0x235c,f1);w(ecu+0x25a8,ticks);u.mem_write(ecu+0x3d1,bytes([guard]))
    for ptr,default,hi in [(peak,9,5),(pressure,1,1.6)]:u.mem_write(ptr+0xb0,struct.pack('<dd',0,hi));u.mem_write(ptr+0x168,struct.pack('<d',default))
    ebp=sp-0x1000;w(ebp+8,ecu);w(ebp+12,0);w(ebp+0x18,mode);w(sp,sentinel);u.reg_write(UC_X86_REG_ESP,sp);u.reg_write(UC_X86_REG_EBP,ebp);u.reg_write(UC_X86_REG_FPCW,0x1272);resets.clear()
    u.emu_start(0x54919f,sentinel,count=10000);assert u.reg_read(UC_X86_REG_EIP)==boundary
    peak_default=struct.unpack('<d',u.mem_read(peak+0x168,8))[0];peak_max=struct.unpack('<d',u.mem_read(peak+0xb8,8))[0]
    pressure_default=struct.unpack('<d',u.mem_read(pressure+0x168,8))[0];pressure_max=struct.unpack('<d',u.mem_read(pressure+0xb8,8))[0]
    active=bool(mode&0x60)and not guard
    assert peak_default==(0 if active else 9) and len(resets)==int(active)
    assert [item[1]for item in resets]==([241]if active else[])
    assert abs(pressure_max-(2.6 if active and f1&2 else 1.6))<1e-12
    assert abs(pressure_default-(2.2 if active and f1&2 else 1))<1e-12
    if not active:assert peak_max==5
    bounds_cases.append([clock,ticks,f1,mode,guard,peak_default,peak_max,pressure_default,pressure_max])
# Native component engineering->raw and raw->engineering, holding the measured
# active ordinary peak bound at5000us. Actual ECU peak limits must be read fresh.
conversions=[]
for name,c in components.items():
 props=c['properties'];rows=[]
 u.mem_write(obj,bytes(0x1000));w(obj,vmt);width=props['DataLength'];w(obj+0x60,width);w(obj+0x5c,props['DataMask'])
 transformation=props.get('Transformation','ttNone');w(obj+0x7c,{'ttNone':0,'ttFormula':1,'ttCustom':4}[transformation])
 for i,coefficient in enumerate(props['Coeffs']):u.mem_write(obj+0x88+i*8,struct.pack('<d',coefficient))
 u.mem_write(obj+0xa8,struct.pack('<d',props.get('Precision',0)))
 lo,hi=props.get('ValueMin',0),props.get('ValueMax',0)
 if name=='PreInj_tempoPicco':hi=5000
 u.mem_write(obj+0xb0,struct.pack('<dd',lo,hi))
 if transformation=='ttCustom':
  to_ecu,to_user=callbacks[props['OnConvertToEcu']]
  bridge(bridges[0],bytes.fromhex('5589e583ec048d4dfcff7510ff750ce8000000008b45fc89ec5dc3'),to_ecu)
  bridge(bridges[1],bytes.fromhex('5589e583ec088b4d0c8d45f850e800000000dd45f889ec5dc3'),to_user)
  w(vmt+0x68,bridges[0]);w(vmt+0x70,bridges[1])
 values=(list(range(5001))+[-1,5001]if name=='PreInj_tempoPicco'else [x/10 for x in range(int(lo*10),int(hi*10)+1)]+[lo-0.1,hi+0.1])
 for value in values:
  raw=run(0x8c8650,struct.pack('<IdI',obj,value,0));actual=run(0x8c8ddc,struct.pack('<Ii',obj,raw),True);rows.append([value,raw,actual])
 conversions.append(dict(name=name,index=props.get('RowIndex',0),lo=lo,hi=hi,values=rows))
# Execute the full visibility decision; availability of194 must still be
# established by the client, since this UI slice reads its cached global byte.
capabilities=[];visible=[];boundary=0x437aa7;form=obj+0x30000
w(form+0x106c,obj+0x31000)
for value in range(256):
 u.mem_write(0xc305ea,bytes([value]));visible.clear();u.reg_write(UC_X86_REG_EBX,form);u.reg_write(UC_X86_REG_ESP,sp)
 u.emu_start(0x437a8f,sentinel,count=1000);assert u.reg_read(UC_X86_REG_EIP)==boundary
 assert visible==[bool(value&2)];capabilities.append([value,visible[0]])
def code(start,end):
 for i in range(n):
  _,va,size,offset=struct.unpack_from('<4I',b,pe+24+opt+i*40+8)
  if 0x400000+va<=start<end<=0x400000+va+size:return b[offset+start-0x400000-va:offset+end-0x400000-va]
 raise ValueError(hex(start))
ranges={'runtime_bounds':(0x54919f,0x549264),'peak_source':(0x509203,0x509239),'pressure_flag':(0x4ffdbe,0x4ffdce),'capability':(0x437a8f,0x437aa7),'to_ecu':(0x8c8650,0x8c8a08),'pressure_conversion':(0x551104,0x551140),'petrol_conversion':(0x551188,0x5511d8)}
report=dict(exe_sha256=digest,scope='Isolated native advanced heating runtime bounds and component conversions. No UI entrypoint or serial execution. Component metadata from original DFM; runtime-bound override established separately. Factory reload54f524 is intercepted, not executed. Temperature conversion uses the fixed default reducer curve; other selected curves and complete editor/transport remain further work.',fields={k:v['properties']for k,v in components.items()},published_fields=published,widget_bindings=widgets,bounds_columns=['timer_clock','record74_index0','flag1','mode','object_guard','peak_default','peak_max_us','pressure_default_bar','pressure_max_bar'],bounds=bounds_cases,conversions=conversions,capability=dict(record=194,byte_index=10,mask=2,cases=capabilities),routines={k:dict(start=hex(lo),end=hex(hi),sha256=hashlib.sha256(code(lo,hi)).hexdigest())for k,(lo,hi)in ranges.items()})
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print('Verified',len(bounds_cases),'runtime bounds and',sum(len(x['values'])for x in conversions),'advanced conversions')
