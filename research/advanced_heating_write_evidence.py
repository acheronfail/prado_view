#!/usr/bin/env python3
"""Verify advanced-heating widget acquisition and native indexed-word commits.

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
 if target==0xae1b7c:
  u.mem_write(numeric_ptr,struct.pack('<d',numeric));program=b'\xdd\x05'+struct.pack('<I',numeric_ptr)
  program+=b'\xe9'+struct.pack('<i',address+size-(parse_bridge+len(program)+5));u.mem_write(parse_bridge,program);u.ctl_remove_cache(parse_bridge,parse_bridge+len(program));u.reg_write(UC_X86_REG_EIP,parse_bridge);return
 if target in [0xadc010,0x4046e8,0x732244,0xae1438,0x8c9800]:
  u.reg_write(UC_X86_REG_EAX,0);u.reg_write(UC_X86_REG_EIP,address+size);return
 if target==0x89fd34:
  u.reg_write(UC_X86_REG_EAX,int(connected));u.reg_write(UC_X86_REG_EIP,address+size);return
 if target in [lock_begin,lock_end,adapter_version]:
  u.reg_write(UC_X86_REG_EAX,0);u.reg_write(UC_X86_REG_EIP,address+size);return
 if target==indexed_write:
  esp=u.reg_read(UC_X86_REG_ESP);writes.append([u.reg_read(UC_X86_REG_EDX),u.reg_read(UC_X86_REG_ECX),r(esp)])
  u.reg_write(UC_X86_REG_ESP,esp+4);u.reg_write(UC_X86_REG_EAX,int(ack));u.reg_write(UC_X86_REG_EIP,address+size);return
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


u.mem_map(0,4096)
components={c['name']:c for f in extract(a.exe)['forms']if f['name']=='StreamDati'for c in f['children']if c['name'].startswith('PreInj_')}
widget=obj+0x2000;owner=obj+0x3000;interface=obj+0x4000;interface_vmt=obj+0x5000;lock=obj+0x6000;lock_vmt=obj+0x7000
lock_begin=sentinel+0x300;lock_end=sentinel+0x310;adapter_version=sentinel+0x320;indexed_write=sentinel+0x330;numeric_ptr=sentinel+0x400;parse_bridge=sentinel+0x500
w(owner+0x40,interface);w(interface,interface_vmt);w(owner+0x60,lock);w(lock,lock_vmt)
w(lock_vmt,lock_begin);w(lock_vmt+4,lock_end);w(interface_vmt+0x144,adapter_version);w(interface_vmt+0xbc,indexed_write)
allowed.update([0x8d8b54,0x8d9f8c,0x8ca2c4,0x8ca27c,0x8ca1a4,0x8ca174,0x8ca690,0x8ca190,0x8c94b0,0x8c95dc,0x8ca470,0x8c84d4,0x8c9580,0x8c8650,0x8c8ddc])
# Original component virtual methods, with only custom-conversion ABI shims.
# No data-change or validation events are declared for these five components.
peaks=[0,1,5000,5001];cases=[];writes=[]
for name,c in components.items():
 props=c['properties'];values=peaks if name=='PreInj_tempoPicco'else [0,0.1,7,20]if name=='PreInj_tempoMantenimento'else [2,2.1,5,20]if name=='PreInj_tempoBenzMin'else [0,0.1,1,1.6]if name=='PreInj_pressGasMax'else [0,1,20,40]
 assert not any(k.startswith('On')and k not in ['OnConvertToEcu','OnConvertToUser']for k in props)
 for numeric in values:
  for connected in [False,True]:
   for ack in [False,True]:
    for loading in [False,True]:
     u.mem_write(obj,bytes(0x1000));u.mem_write(widget,bytes(0x400));u.mem_write(vmt,bytes(u.mem_read(0xbc8c5c,0x100)));w(obj,vmt);w(widget+0x2f4,obj)
     if name in ['PreInj_temperaturaGas','PreInj_pressGasMax']:u.mem_write(widget+0x32c,b'\1');w(widget+0x330,1);w(widget+0x334,1)
     width=props['DataLength'];w(obj+0x60,width);w(obj+0x5c,props['DataMask']);w(obj+0x6c,props['SerialCode']);w(obj+0x58,props.get('RowIndex',0));w(obj+0x54,0xffffffff);w(obj+0xc0,owner)
     # Positive cached source data avoids unverified native read transport.
     u.mem_write(obj+0x68,b'\1');u.mem_write(obj+0x120,bytes([loading]));w(obj+0x158,141)
     t=props.get('Transformation','ttNone');w(obj+0x7c,{'ttNone':0,'ttFormula':1,'ttCustom':4}[t])
     for i,coefficient in enumerate(props['Coeffs']):u.mem_write(obj+0x88+i*8,struct.pack('<d',coefficient))
     u.mem_write(obj+0xa8,struct.pack('<d',props.get('Precision',0)));u.mem_write(obj+0xb0,struct.pack('<dd',props.get('ValueMin',0),5000 if name=='PreInj_tempoPicco'else props.get('ValueMax',0)))
     if t=='ttCustom':
      to_ecu,to_user=callbacks[props['OnConvertToEcu']]
      bridge(bridges[0],bytes.fromhex('5589e583ec048d4dfcff7510ff750ce8000000008b45fc89ec5dc3'),to_ecu)
      bridge(bridges[1],bytes.fromhex('5589e583ec088b4d0c8d45f850e800000000dd45f889ec5dc3'),to_user)
      w(vmt+0x68,bridges[0]);w(vmt+0x70,bridges[1])
     expected=run(0x8c8650,struct.pack('<IdI',obj,numeric,0));writes.clear()
     returned=run(0x8d9f8c,struct.pack('<I',widget))&255
     assert writes==([[0x2f1,props.get('RowIndex',0),expected]]if connected and not loading else[]),(name,numeric,connected,ack,loading,writes)
     assert returned==int(not loading and(not connected or ack)),(name,returned)
     assert r(obj+0x158)==(expected if not loading and(not connected or ack)else 141)
     cases.append([name,numeric,connected,ack,loading,expected,returned,r(obj+0x158),writes.copy()])
def code(start,end):
 for i in range(n):
  _,va,size,offset=struct.unpack_from('<4I',b,pe+24+opt+i*40+8)
  if 0x400000+va<=start<end<=0x400000+va+size:return b[offset+start-0x400000-va:offset+end-0x400000-va]
 raise ValueError(hex(start))
ranges={'acquire':(0x8d9f8c,0x8da0e8),'set_data':(0x8ca2c4,0x8ca334),'write':(0x8ca470,0x8ca690),'descriptor':(0x8c84d4,0x8c85d0),'before_callback':(0x8c95dc,0x8c9628)}
report=dict(exe_sha256=digest,scope='Complete native TValueEditEx.AcquireValue through TAebNumber.SetData/SetDataInEcu, real descriptor and component conversion. Text parsing/resource/exception scaffolding, connected state, owner lock/adapter version, transport and subscriber notification are explicit modelled boundaries. Positive cached source and same engineering-unit selection simulated (unit conversion branch executes for temperature/pressure). Legacy adapter mode only, no UI entrypoint/OS/serial. Return true while disconnected is a local-cache success, not ECU acknowledgement. Custom callbacks/default reducer curve as prior conversion evidence; peak limit5000 is synthetic.',columns=['component','requested','connected','ack','loading_guard','raw','returned','cached_raw','indexed_writes_flags_row_raw'],cases=cases,routines={k:dict(start=hex(lo),end=hex(hi),sha256=hashlib.sha256(code(lo,hi)).hexdigest())for k,(lo,hi)in ranges.items()})
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print('Verified',len(cases),'native advanced-heating commit paths')
