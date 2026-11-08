#!/usr/bin/env python3
"""Recover original AutoCal runtime engineering defaults, without a saved config.

Requires the isolated research unicorn/capstone environment. Executes only
413f9c and its pure feature/default setters. No OS/import/serial calls are allowed.
The final component-reset loop is skipped: output is the engineering DefaultValue
state, which still requires native raw conversion before use in an export.
"""
import argparse,hashlib,json,struct
from pathlib import Path
from unicorn import Uc,UC_ARCH_X86,UC_MODE_32,UC_HOOK_CODE
from unicorn.x86_const import UC_X86_REG_EAX,UC_X86_REG_ESP,UC_X86_REG_EIP,UC_X86_REG_FPCW
from capstone import Cs,CS_ARCH_X86,CS_MODE_32,CS_OP_IMM
from extract_dfm import extract

p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--output',required=True,type=Path);a=p.parse_args()
b=a.exe.read_bytes();digest=hashlib.sha256(b).hexdigest()
if digest!='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433':p.error('unsupported EXE')
forms=extract(a.exe)['forms'];form=next(f for f in forms if f['name']=='AutoCalDM')
components={c['name']:c for c in form['children']}
# Published field table entries are offset/type-index/short-string; validate
# names against the independently parsed DFM rather than assuming name order.
start=b.find(b'MNFLD_PRESS_THD')-7;fields=[];pos=start
while pos<len(b):
 offset,index,length=struct.unpack_from('<IHB',b,pos);name=b[pos+7:pos+7+length].decode('ascii',errors='replace')
 if offset>0x1000 or name not in components:break
 fields.append((offset,name));pos+=7+length
if len(fields)<30:raise ValueError('published field table incomplete')
pe=struct.unpack_from('<I',b,60)[0];n=struct.unpack_from('<H',b,pe+6)[0];opt=struct.unpack_from('<H',b,pe+20)[0]
md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True
results=[]
for module in [0,4]:
 u=Uc(UC_ARCH_X86,UC_MODE_32);u.mem_map(0x400000,0x1200000);u.mem_map(0x3000000,0x3000000)
 for i in range(n):
  _,va,size,raw=struct.unpack_from('<4I',b,pe+24+opt+i*40+8);u.mem_write(0x400000+va,b[raw:raw+size])
 def w(address,value):u.mem_write(address,struct.pack('<I',value&0xffffffff))
 def r(address):return struct.unpack('<I',u.mem_read(address,4))[0]
 main=0x3000000;dm=0x3010000;arena=0x3100000;objects={}
 w(main+0x235c,0x2480);w(main+0x2360,0x89);w(0xc2ee28,main+0x800);w(main+0x800,main)
 for i,(offset,name) in enumerate(fields):
  obj=0x3020000+i*0x1000;w(dm+offset,obj);objects[obj]=name
  c=components[name];props=c['properties'];default=props.get('DefaultValue',0)
  count=props.get('ArrayDimension',0)
  if module==4 and name in ['PETR_INJ_TBP','MUL_ACT','PETR_MNFLD_PRESS_RV','GAS_MNFLD_PRESS_RV']:count=30
  w(obj+0x4c,count)
  if isinstance(default,list):
   values=default[1:];values=(values+[0.0]*count)[:count]
   w(obj+0x160,arena)
   for j,value in enumerate(values):u.mem_write(arena+j*8,struct.pack('<d',value))
   arena+=max(count,1)*8+16
  else:u.mem_write(obj+0x168,struct.pack('<d',default))
  u.mem_write(obj+0xb0,struct.pack('<d',props.get('ValueMin',0)))
  u.mem_write(obj+0xb8,struct.pack('<d',props.get('ValueMax',0)))
 sentinel=0x5ff0000;sp=0x5fe0000;w(sp,sentinel);w(sp+4,dm);w(sp+8,0)
 u.reg_write(UC_X86_REG_ESP,sp);u.reg_write(UC_X86_REG_FPCW,0x1272)
 cache={};calls={}
 def hook(u,address,size,_):
  if address==sentinel:u.emu_stop();return
  ins=cache.get(address)
  if ins is None:ins=next(md.disasm(bytes(u.mem_read(address,size)),address));cache[address]=ins
  if ins.mnemonic!='call':return
  target=ins.operands[0].imm if ins.operands[0].type==CS_OP_IMM else None
  calls[hex(target) if target else 'indirect']=calls.get(hex(target) if target else 'indirect',0)+1
  if target in [0x42eff8,0x4ffd10,0x8ccdd0,0x8c945c]:return
  if target==0x8ca1fc:
   obj=u.reg_read(UC_X86_REG_EAX)
   if objects.get(obj)!='MODULE_VERSION':raise ValueError('unexpected getter')
   u.reg_write(UC_X86_REG_EAX,module)
  elif target==0x42f7f8:pass # applies the already-recovered engineering defaults
  else:raise ValueError(f'unhandled call {target} at {address:x}')
  u.reg_write(UC_X86_REG_EIP,address+size)
 u.hook_add(UC_HOOK_CODE,hook);u.emu_start(0x413f9c,sentinel,count=200000)
 if u.reg_read(UC_X86_REG_EIP)!=sentinel:raise ValueError('instruction budget exhausted')
 entries=[]
 for offset,name in fields:
  props=components[name]['properties']
  if not props.get('FileKeyName'):continue
  obj=r(dm+offset);c=components[name]
  if c['class']=='TAebVector':
   count=r(obj+0x4c);ptr=r(obj+0x160);value=[struct.unpack('<d',u.mem_read(ptr+j*8,8))[0] for j in range(count)]
  else:value=struct.unpack('<d',u.mem_read(obj+0x168,8))[0]
  entries.append(dict(name=name,section='AutoCal_2' if module==4 else 'AutoCal',key=props['FileKeyName'],default=value,value_min=struct.unpack('<d',u.mem_read(obj+0xb0,8))[0],value_max=struct.unpack('<d',u.mem_read(obj+0xb8,8))[0]))
 results.append(dict(module_selector=module,fields=entries,calls=calls))
with a.output.open('x') as f:json.dump(dict(binary_sha256=digest,entry='0x413f9c',field_table_file_offset=hex(start),scope='engineering defaults only; reset/raw conversion omitted',profiles=results),f,indent=2);f.write('\n')
print(f'{len(fields)} published fields, {len(results)} runtime default profiles recovered')
