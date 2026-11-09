#!/usr/bin/env python3
"""Recover sensor IDs and verify fractional forward/inverse sensor conversions.
Only pure native temperature arithmetic executes in the emulator. No entrypoint,
UI, imported routine, filesystem/OS operation or serial function can run.
Requires unicorn2.1.4 and capstone5.0.9; uses independently recovered ADC tables.
"""
import argparse,hashlib,json,struct
from pathlib import Path
from unicorn import Uc,UC_ARCH_X86,UC_MODE_32,UC_HOOK_CODE
from unicorn.x86_const import *
from capstone import Cs,CS_ARCH_X86,CS_MODE_32,CS_OP_IMM
from extract_dfm import extract
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--output',type=Path,required=True);p.add_argument('--model-output',type=Path);a=p.parse_args()
b=a.exe.read_bytes();sha=hashlib.sha256(b).hexdigest();assert sha=='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
pe=struct.unpack_from('<I',b,60)[0];opt=struct.unpack_from('<H',b,pe+20)[0]
sections=[struct.unpack_from('<4I',b,pe+24+opt+i*40+8)for i in range(struct.unpack_from('<H',b,pe+6)[0])]
def offset(va):
 for _,v,n,r in sections:
  if 0x400000+v<=va<0x400000+v+n:return r+va-0x400000-v
 raise ValueError(hex(va))
def code(s,e):return b[offset(s):offset(e)]
def walk(n):
 yield n
 for c in n['children']:yield from walk(c)
form=next(f for f in extract(a.exe)['forms']if f['class']=='TFormConfig')
controls={n['name']:n['properties']['Items.Strings']for n in walk(form)if n['name']in ['ComboTempRiduttore','ComboTempMotore']}
# Read the ECX object IDs immediately preceding each native AddObject call.
# DFM item order alone is not a selector encoding.
def choice(address,label):
 raw=code(address,address+5)
 if raw[:2]==b'\x33\xc9':n=0
 else:assert raw[0]==0xb9;n=struct.unpack_from('<I',raw,1)[0]
 return {'code':n,'name':label,'object_id_at':hex(address)}
reducer=[choice(at,label)for at,label in zip([0x44206f,0x4420b2,0x4420f5,0x44213e,0x442178,0x4421bb,0x4421fe],controls['ComboTempRiduttore'][:7])]
gas=[choice(at,label)for at,label in zip([0x442476,0x4424bf,0x4424f9],controls['ComboTempMotore'])]
assert [x['code']for x in reducer]==[1,6,2,0,3,4,5];assert [x['code']for x in gas]==[1,0,2]
assert code(0x503b5f,0x503b62)==bytes.fromhex('83e01f')
assert code(0x503d74,0x503d7c)==bytes.fromhex('c1e00525e0000000')
curves=json.loads((Path(__file__).resolve().parents[1]/'internal/temperature/sensor_curves.json').read_text());assert curves['exe_sha256']==sha
u=Uc(UC_ARCH_X86,UC_MODE_32)
for start,size in [(0x400000,0x1200000),(0x3000000,0x100000),(0x4000000,0x100000)]:u.mem_map(start,size)
for _,v,n,r in sections:u.mem_write(0x400000+v,b[r:r+n])
sp=0x4080000;stop=0x300f000;tramp=0x300e000;result=0x300d000
md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True;cache={};stopped=False
component=0x3008000;vmt=0x3009000;to_user=0x300a000;to_ecu=0x300a100
u.reg_write(UC_X86_REG_FPCW,0x1272)
def hook(u,addr,size,_):
 global stopped
 if addr==stop:stopped=True;u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic=='call':
  target=ins.operands[0].imm if ins.operands[0].type==CS_OP_IMM else None
  if target is None and addr in [0x8c9047,0x8c8999]:
   register,slot=(UC_X86_REG_EDX,0x70)if addr==0x8c9047 else(UC_X86_REG_ECX,0x68)
   assert u.reg_read(register)==vmt
   target=struct.unpack('<I',u.mem_read(vmt+slot,4))[0]
  assert target in [0xad711c,0x4f6364,0x4f65c0,0x4f61f8,0x4f6454,0x8c8ddc,0x8c8650,0xad6dbc,0x8c9c88,0x8c7e64,0xad6eac,0xad70e4,0x5c5190,0x551144,0x551170,to_user,to_ecu],f'forbidden call at {addr:x}: {ins.op_str}'
u.hook_add(UC_HOOK_CODE,hook)
def w(addr,v):u.mem_write(addr,struct.pack('<i',v))
def invoke(entry,argument,inverse):
 global stopped
 stopped=False;u.reg_write(UC_X86_REG_ESP,sp);w(sp,stop);u.mem_write(sp+4,struct.pack('<f',argument)if inverse else struct.pack('<I',argument))
 u.emu_start(entry,stop+1,count=10000);assert stopped
 return u.reg_read(UC_X86_REG_EAX)
# Store full forward values before the display cast for sensor migration.
forward_entries={0x4f61f8:tramp,0x4f6454:tramp+0x100}
for entry,address in forward_entries.items():
 program=b'\xff\x74\x24\x04'
 program+=b'\xe8'+struct.pack('<i',entry-(address+len(program)+5))+b'\x83\xc4\x04'
 program+=b'\xdd\x1d'+struct.pack('<I',result)+b'\xc3'
 u.mem_write(address,program)
def install(c):
 for array,count,base,step in [(0xb8f240,0xc3060c,0xc30610,0xc30614),(0xb8f308,0xc30620,0xc30624,0xc30628)]:
  w(count,len(c['adc']));w(base,c['base_c']);w(step,c['step_c'])
  for i,v in enumerate(c['adc']):w(array+i*4,v)
profiles=[]
for name,c in curves['curves'].items():
 if name=='reducer2_other':continue # ECU0x38 profile only
 install(c)
 raw=[]
 for quarter in range(-160,561):
  r=invoke(0x4f6364,quarter/4,True);g=invoke(0x4f65c0,quarter/4,True);assert r==g and r<=255
  raw.append(r)
 forward=[]
 for adc in range(256):
  invoke(forward_entries[0x4f61f8],adc,False);r=struct.unpack('<d',u.mem_read(result,8))[0]
  invoke(forward_entries[0x4f6454],adc,False);g=struct.unpack('<d',u.mem_read(result,8))[0]
  assert r==g
  forward.append(r)
 words=[]
 for adc in [256,257,511,1024,4095,32767,65535]:
  invoke(forward_entries[0x4f61f8],adc,False);r=struct.unpack('<d',u.mem_read(result,8))[0]
  invoke(forward_entries[0x4f6454],adc,False);g=struct.unpack('<d',u.mem_read(result,8))[0]
  assert r==g
  words.append({'raw':adc,'celsius':r})
 profiles.append({'curve':name,'start_c':-40,'step_c':.25,'raw':raw,'forward_c':forward,'forward_word':words})
# Execute the complete component conversion wrappers on seven reducer curves.
# Metadata matches the recovered PreInj_temperaturaGas DFM: unsigned word,
# custom callbacks, Precision2 and engineering bounds0..40.
w(component,vmt);w(component+0x5c,65535);w(component+0x60,2);w(component+0x7c,4)
u.mem_write(component+0xa8,struct.pack('<d',2));u.mem_write(component+0xb0,struct.pack('<dd',0,40))
for address,program,target in [(to_user,bytes.fromhex('5589e583ec088b4d0c8d45f850e800000000dd45f889ec5dc3'),0x551170),(to_ecu,bytes.fromhex('5589e583ec048d4dfcff7510ff750ce8000000008b45fc89ec5dc3'),0x551144)]:
 where=program.index(b'\xe8');program=program[:where+1]+struct.pack('<i',target-(address+where+5))+program[where+5:];u.mem_write(address,program)
w(vmt+0x70,to_user);w(vmt+0x68,to_ecu)
component_forward=tramp+0x200
program=bytes.fromhex('ff742408ff742408');program+=b'\xe8'+struct.pack('<i',0x8c8ddc-(component_forward+len(program)+5))+bytes.fromhex('83c408dd1d')+struct.pack('<I',result)+b'\xc3';u.mem_write(component_forward,program)
def component_call(entry,args):
 global stopped
 stopped=False;u.reg_write(UC_X86_REG_ESP,sp);w(sp,stop);u.mem_write(sp+4,args)
 u.emu_start(entry,stop+1,count=20000);assert stopped
 return u.reg_read(UC_X86_REG_EAX)
component_migrations=[];reducer_names=['default','reducer1','reducer2_38','reducer3','reducer4','reducer5','reducer6']
for old in reducer_names:
 install(curves['curves'][old]);values=[]
 for adc in [0,88,100,141,142,155,247,256,65535]:
  component_call(component_forward,struct.pack('<II',component,adc));values.append((adc,struct.unpack('<d',u.mem_read(result,8))[0]))
 for new in reducer_names:
  install(curves['curves'][new])
  for adc,celsius in values:
   raw=component_call(0x8c8650,struct.pack('<IdI',component,celsius,0));assert raw<=255
   component_migrations.append({'old_curve':old,'new_curve':new,'before_raw':adc,'engineering_c':celsius,'after_raw':raw})
ranges={'reducer_change':(0x503b50,0x503d54),'gas_change':(0x503d68,0x504030),'reducer_inverse':(0x4f6364,0x4f6454),'gas_inverse':(0x4f65c0,0x4f66b0),'component_to_user':(0x8c8ddc,0x8c90e8),'component_to_ecu':(0x8c8650,0x8c8a50)}
a.output.write_text(json.dumps({'exe_sha256':sha,'scope':'Pure arithmetic on independently recovered ECU0x38 curves: all721 quarter-degree inverse inputs from-40 to140 and all256 fractional forward ADC values through both native helpers per curve, seven extra word samples, and441 complete pre-injection component conversions including precision/bounds. Static selector IDs and dependency routine fingerprints. Not a complete sensor-change trace or vehicle validation; curve-installation/branding and component serial orchestration still need verification.','reducer_choices':reducer,'gas_choices':gas,'record':134,'reducer_mask':31,'gas_mask':224,'gas_shift':5,'routines':{n:{'start':hex(s),'end':hex(e),'sha256':hashlib.sha256(code(s,e)).hexdigest()}for n,(s,e)in ranges.items()},'profiles':profiles,'component_migrations':component_migrations},indent=2)+'\n');print(f'Verified selector IDs, {len(profiles)*721*2} inverse, {len(profiles)*256*2} fractional forward and {len(component_migrations)} component conversions')

if a.model_output:
 reducer_curves={0:'default',1:'reducer1',2:'reducer2_38',3:'reducer3',4:'reducer4',5:'reducer5',6:'reducer6'}
 gas_curves={0:'default',1:'gas1',2:'gas2'}
 a.model_output.write_text(json.dumps({'exe_sha256':sha,'reducer':[{'code':v['code'],'name':v['name'],'curve':reducer_curves[v['code']]}for v in reducer],'gas':[{'code':v['code'],'name':v['name'],'curve':gas_curves[v['code']]}for v in gas]},indent=2)+'\n')
