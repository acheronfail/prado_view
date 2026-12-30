#!/usr/bin/env python3
"""Research a complete native sensor selector routine on a synthetic baseline.
Every serial CALL is intercepted. Curve installation uses independently verified
ADC tables. The single TAebNumber temperature dependency is explicitly modelled
through its native conversion callbacks; general VCL/OS code never executes.
This is discovery evidence, not a production sensor-change implementation.
"""
import argparse,configparser,hashlib,json,struct
from pathlib import Path
from unicorn import Uc,UC_ARCH_X86,UC_MODE_32,UC_HOOK_CODE
from unicorn.x86_const import *
from capstone import Cs,CS_ARCH_X86,CS_MODE_32,CS_OP_IMM
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--bindings',type=Path,required=True);p.add_argument('--baseline',type=Path,required=True);p.add_argument('--kind',choices=['reducer','gas','gas-changeover','engine-input'],required=True);p.add_argument('--code',type=int,required=True);p.add_argument('--output',type=Path,required=True);p.add_argument('--capabilities-hex',default='7fff07ffc103ff7d3f426000000000000000000000000000000000000000');a=p.parse_args()
b=a.exe.read_bytes();sha=hashlib.sha256(b).hexdigest();assert sha=='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
assert a.code in (range(7)if a.kind=='reducer'else range(3)if a.kind=='gas'else range(2))
pe=struct.unpack_from('<I',b,60)[0];opt=struct.unpack_from('<H',b,pe+20)[0]
sections=[struct.unpack_from('<4I',b,pe+24+opt+i*40+8)for i in range(struct.unpack_from('<H',b,pe+6)[0])]
u=Uc(UC_ARCH_X86,UC_MODE_32)
for start,size in [(0,0x1000),(0x400000,0x1200000),(0x3000000,0x1000000),(0x4000000,0x100000)]:u.mem_map(start,size)
for _,v,n,r in sections:u.mem_write(0x400000+v,b[r:r+n])
obj=0x3000000;sp=0x4080000;stop=0x4001000;scratch=0x300f000;value_addr=0x300e000;tramp=0x300d000
r=lambda addr:struct.unpack('<I',u.mem_read(addr,4))[0]
def w(addr,v):u.mem_write(addr,struct.pack('<I',v&0xffffffff))
binding_doc=json.loads(a.bindings.read_bytes())
if 'native_fields'in binding_doc:
 assert binding_doc['binary_sha256']==sha
 bindings=[dict(section=f['section'],key=f['key'],**f['file_read_binding'])for f in binding_doc['native_fields']if f.get('file_read_binding')]
else:bindings=binding_doc['bindings']
cfg=configparser.ConfigParser(interpolation=None);cfg.optionxform=str;cfg.read(a.baseline)
assert cfg['Generale']['Centralina']=='MODELLO_2568D'
for f in bindings:
 if not 0<=f['offset']<0x8000:continue
 try:value=int(cfg[f['section']][f['key']])
 except (KeyError,ValueError):continue
 if f['reader']=='0x4fda34':u.mem_write(obj+f['offset'],bytes([value&255]))
 elif f['reader']=='0x4fd928':w(obj+f['offset'],value)
w(obj+0x2358,2560);w(obj+0x235c,0x2480);w(obj+0x2360,0x89);u.mem_write(obj+0x20d4,bytes.fromhex('0038340b'));w(0xc30608,obj)
if a.kind in ['gas-changeover','engine-input']:
 w(obj+0x235c,int(cfg['Generale']['Flag1']));w(obj+0x2360,int(cfg['Generale']['Flag2']))
w(obj+0x1418,0x80);u.mem_write(obj+0x3d2,b'\1');w(obj+0x228,obj+0x9000);w(obj+0xd8,obj+0x9100);w(obj+0x6c,obj+0xa000);w(obj+0xa040,obj+0xb000);w(obj+0xb000,obj+0xc000)
for i in range(256):w(0xc2fccc+i*4,i)
caps=bytes.fromhex(a.capabilities_hex);assert len(caps)==30
for i,value in enumerate(caps):w(obj+0x23c8+i*4,value)
u.mem_write(obj+0x2440,b'\1');u.mem_write(0xc305e0,caps)

curves=json.loads((Path(__file__).resolve().parents[1]/'internal/temperature/sensor_curves.json').read_text());assert curves['exe_sha256']==sha
names={0:'default',1:'reducer1',2:'reducer2_38',3:'reducer3',4:'reducer4',5:'reducer5',6:'reducer6'}
def install(kind,code):
 name=names[code]if kind=='reducer'else {0:'default',1:'gas1',2:'gas2'}[code];c=curves['curves'][name]
 array,count,base,step=(0xb8f240,0xc3060c,0xc30610,0xc30614)if kind=='reducer'else (0xb8f308,0xc30620,0xc30624,0xc30628)
 w(count,len(c['adc']));w(base,c['base_c']);w(step,c['step_c'])
 for i,v in enumerate(c['adc']):w(array+i*4,v)
install('reducer',r(obj+0x20e8)&31);install('gas',(r(obj+0x20e8)>>5)&7)
if a.kind in ['gas-changeover','engine-input']and r(obj+0x2360)&4:
 for address,index in [(0xc30620,4),(0xc30624,3),(0xc30628,2)]:w(address,r(obj+0x2220+index*4))
 w(0xc3062c,((r(obj+0x2220)&255)<<8)|(r(obj+0x2224)&255));w(0xc30630,1)
 for i in range(30):w(0xb8f308+i*4,r(obj+0x2234+i*4))

# PreInj_temperaturaGas is TStreamDati child112 at field0x228 (base0x68),
# indexed word241/11. Seed20°C using the previously verified old-curve inverse.
inverse_doc=json.loads((Path(__file__).parent/'sensor_selection_evidence.json').read_text());assert inverse_doc['exe_sha256']==sha
old_reducer=names[r(obj+0x20e8)&31];inverse_profile=next(p for p in inverse_doc['profiles']if p['curve']==old_reducer)
assert inverse_profile['start_c']==-40 and inverse_profile['step_c']==.25
w(obj+0x9000+0x158,inverse_profile['raw'][240])
# Model only the component dispatch boundary. Execute the complete native
# ConvertToUser/ConvertToEcu wrappers, including Precision=2 and input bounds.
comp=obj+0x9000;vmt=0x3020000;to_user=0x3021000;to_ecu=0x3021100
w(comp,vmt);w(comp+0x5c,65535);w(comp+0x60,2);w(comp+0x7c,4)
u.mem_write(comp+0xa8,struct.pack('<d',2));u.mem_write(comp+0xb0,struct.pack('<dd',0,40))
for address,program,target in [(to_user,bytes.fromhex('5589e583ec088b4d0c8d45f850e800000000dd45f889ec5dc3'),0x551170),(to_ecu,bytes.fromhex('5589e583ec048d4dfcff7510ff750ce8000000008b45fc89ec5dc3'),0x551144)]:
 where=program.index(b'\xe8');program=program[:where+1]+struct.pack('<i',target-(address+where+5))+program[where+5:];u.mem_write(address,program)
w(vmt+0x70,to_user);w(vmt+0x68,to_ecu)
md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True;cache={};writes=[];component=[];last=[];stopped=False;calls=[]
pure={0xadc010,0xad711c,0x4fbfe4,0x5052f0,0x5052a4,0x507eac,0x509760,0x4ffd10,0x5077ac,0x503b3c,0x503d54,0x5058c8,0x50594c,0x505ff8,0x5060ec,0x50603c,0x506130,0x505d28,0x505d50,0x4f61f8,0x4f6364,0x4f6454,0x4f65c0,0x551144,0x551170,0x500cb0,0x505a08,0x505a38,0x54f8b0,0x54f900,0x50698c,0x5069d0}
if a.kind in ['gas-changeover','engine-input']:pure.update([0x500058,0x50905c,0x50a990,0x503774,0x5037e0])
pure.update([0x8c8ddc,0x8c8650,0xad6dbc,0x8c9c88,0x8c7e64,0xad6eac,0xad70e4,0x5c5190,to_user,to_ecu])
def jump_program(program,next_address):
 global tramp
 program+=b'\xe9'+struct.pack('<i',next_address-(tramp+len(program)+5));u.mem_write(tramp,program);u.reg_write(UC_X86_REG_EIP,tramp);tramp+=0x100
def hook(u,addr,size,_):
 global stopped
 if addr==stop:stopped=True;u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 last.append(f'{addr:x} {ins.mnemonic} {ins.op_str}');del last[:-30]
 if ins.mnemonic!='call':return
 target=ins.operands[0].imm if ins.operands[0].type==CS_OP_IMM else None
 if target is None and addr in [0x8c9047,0x8c8999]:
  # Only the established conversion virtual methods may reach our bridges.
  register,slot=(UC_X86_REG_EDX,0x70)if addr==0x8c9047 else(UC_X86_REG_ECX,0x68)
  assert u.reg_read(register)==vmt
  target=r(vmt+slot)
 esp=u.reg_read(UC_X86_REG_ESP);eax=u.reg_read(UC_X86_REG_EAX);edx=u.reg_read(UC_X86_REG_EDX);ecx=u.reg_read(UC_X86_REG_ECX)
 tag=u.reg_read(UC_X86_REG_FPTAG);depth=sum(((tag>>(2*i))&3)!=3 for i in range(8))
 calls.append({'at':hex(addr),'target':hex(target)if target is not None else ins.op_str,'depth':depth,'sp':hex(esp),'arg':bytes(u.mem_read(esp,8)).hex()});del calls[:-20]
 if target==0x504740 and a.kind in ['gas-changeover','engine-input']and r(esp+4):return # original custom engine-curve installation
 if target in pure:return
 if target==0x550a9c:
  assert edx&255==3
  writes.append(dict(at=hex(addr),record=3,index=None,width=2,signed=False,values=[r(ecx),r(ecx+4)]));u.reg_write(UC_X86_REG_EAX,1)
 elif target in [0x550a1c,0x550b1c]:
  flags=edx;value=ecx if target==0x550a1c else r(esp)
  writes.append({'at':hex(addr),'record':flags&255,'index':ecx if target==0x550b1c else None,'width':2 if flags&512 else 1,'signed':bool(flags&1024),'value':value})
  if target==0x550b1c:u.reg_write(UC_X86_REG_ESP,esp+4)
  u.reg_write(UC_X86_REG_EAX,1)
 elif target==0x504030:install('reducer',r(esp+4)&31)
 elif target==0x504740:
  install('gas',(r(obj+0x20e8)>>5)&7)
  if a.kind in ['gas-changeover','engine-input']:w(0xc30630,0)
 elif target==0x8cc6f0:
  assert r(esp)==obj+0x9100
  component.append({'operation':'SetVectorData','record':261,'index':r(esp+12),'stored_value':struct.unpack('<d',u.mem_read(esp+4,8))[0],'orchestration':'modeled; native conversion already executed by caller'})
  u.reg_write(UC_X86_REG_EAX,1)
 elif target==0x8ca27c:
  assert eax==obj+0x9000
  # Execute native callback dispatch and component precision, not just the
  # underlying curve helper. The result remains on the native x87 stack.
  program=b'\x68'+struct.pack('<I',r(eax+0x158))+b'\x68'+struct.pack('<I',comp);program+=b'\xe8'+struct.pack('<i',0x8c8ddc-(tramp+len(program)+5));program+=b'\x83\xc4\x08'
  component.append({'operation':'GetDouble','raw':r(eax+0x158)});jump_program(program,addr+size);return
 elif target==0x8ca2ac:
  assert eax==obj+0x9000
  value=struct.unpack('<d',u.mem_read(esp,8))[0];component.append({'operation':'SetDouble','celsius':value})
  program=b'\x68'+struct.pack('<I',comp+0x158)+bytes.fromhex('ff742408ff742408')+b'\x68'+struct.pack('<I',comp)
  program+=b'\xe8'+struct.pack('<i',0x8c8650-(tramp+len(program)+5))+bytes.fromhex('83c410')
  program+=b'\xa3'+struct.pack('<I',comp+0x158)+bytes.fromhex('83c408')
  jump_program(program,addr+size);return
 elif target is None:raise RuntimeError('unhandled indirect '+last[-1])
 else:raise RuntimeError(f'unhandled call {target:x} at{addr:x}')
 u.reg_write(UC_X86_REG_EIP,addr+size)
u.hook_add(UC_HOOK_CODE,hook);u.reg_write(UC_X86_REG_FPCW,0x1272);u.reg_write(UC_X86_REG_ESP,sp);w(sp,stop);w(sp+4,obj);w(sp+8,a.code)
if a.kind in ['gas-changeover','engine-input']:
 u.reg_write(UC_X86_REG_EAX,obj);u.reg_write(UC_X86_REG_EDX,9 if a.kind=='gas-changeover'else 10);u.reg_write(UC_X86_REG_ECX,a.code)
before=bytes(u.mem_read(obj,0x8000))
try:u.emu_start(0x500058 if a.kind in ['gas-changeover','engine-input']else 0x503b50 if a.kind=='reducer'else 0x503d68,stop+1,count=200000)
except Exception as e:raise RuntimeError(f'{e}; last={last}')from e
assert stopped,f'count={r(0xc3060c)}, base={r(0xc30610)}, step={r(0xc30614)}, scratch={bytes(u.mem_read(u.reg_read(UC_X86_REG_EBP)+8,4)).hex()}; calls={calls}; instruction budget exhausted at{u.reg_read(UC_X86_REG_EIP):x}; last={last}'
changed=[]
for f in bindings:
 if not 0<=f['offset']<0x8000:continue
 size=1 if f['reader']=='0x4fda34'else 4
 if f['reader']not in ['0x4fd928','0x4fda34']:continue
 off=f['offset'];old=int.from_bytes(before[off:off+size],'little');new=int.from_bytes(u.mem_read(obj+off,size),'little')
 if old!=new:changed.append({'section':f['section'],'key':f['key'],'offset':hex(off),'before':old,'after':new})
a.output.write_text(json.dumps({'exe_sha256':sha,'kind':a.kind,'code':a.code,'capabilities_hex':caps.hex(),'baseline_sha256':hashlib.sha256(a.baseline.read_bytes()).hexdigest(),'binding_sha256':hashlib.sha256(a.bindings.read_bytes()).hexdigest(),'writes':writes,'changed_fields':changed,'component_callbacks':component,'component_raw_after':r(obj+0x9000+0x158),'official_flag_after':r(obj+0x1418)&128,'scope':('Native source-mode routine; the engine custom-curve installation executes natively when enabled. Legacy curves and component dispatch use the explicitly modeled existing harness. Entry conditions, wiring, firmware and transport orchestration remain unverified. No OS or serial execution.'if a.kind in ['gas-changeover','engine-input']else 'Native parent selector routine, curve installation modeled from verified ADC tables, known PreInj component dispatch modeled through complete native8c8ddc/8c8650 wrappers and callbacks, including Precision2 and bounds0..40. No OS or serial execution. Component serial write orchestration not yet verified.')},indent=2)+'\n');print('Reached native selector return:',len(writes),'core writes,',len(changed),'changed fields')
