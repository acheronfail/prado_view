#!/usr/bin/env python3
"""Execute native component default conversions on DFM/runtime factory data.

No saved configuration is read. Original 8c8650/8c8ddc execute in Unicorn with
explicit metadata and the researched default reducer curve. Every external CALL
is whitelisted; entrypoints, imports, GUI and serial I/O are never available.
"""
import argparse,hashlib,json,re,struct
from pathlib import Path
from unicorn import Uc,UC_ARCH_X86,UC_MODE_32,UC_HOOK_CODE,UC_HOOK_MEM_READ
from unicorn.x86_const import *
from capstone import Cs,CS_ARCH_X86,CS_MODE_32,CS_OP_IMM,CS_OP_MEM
from extract_dfm import extract
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('autocal_defaults',type=Path);p.add_argument('--output',required=True,type=Path);p.add_argument('--custom-tables',action='store_true');p.add_argument('--map-profile-audit',action='store_true',help='compare module0 component defaults under six MAP/diagnosis flag contexts');p.add_argument('--extra-injection-profile-audit',action='store_true',help='compare module0 defaults with the sensitivity-disable flag set across the six MAP/diagnosis contexts');p.add_argument('--petrol-profile-audit',action='store_true',help='compare48 MAP/sensitivity/diagnosis/petrol mode contexts');p.add_argument('--changeover-profile-audit',action='store_true',help='compare module0 defaults with gas-start/acceleration/deceleration saved modes');p.add_argument('--strategy-profile-audit',action='store_true',help='compare module0 defaults across five native injection strategies and both turbo states');p.add_argument('--pressure-profile-audit',action='store_true',help='check module0 conversions under seven pressure calibration presets');p.add_argument('--valve-profile-audit',action='store_true',help='compare valve preactivation on/off across MAP/sensitivity/diagnosis contexts');p.add_argument('--monofuel-profile-audit',action='store_true',help='compare ordinary and monofuel MAP/sensitivity/diagnosis/valve contexts');p.add_argument('--minimum-gas-profile-audit',action='store_true',help='compare ordinary/partial-petrol profiles with minimum gas-time fallback off/on');p.add_argument('--partial-petrol-profile-audit',action='store_true',help='compare384 ordinary/partial-petrol MAP/sensitivity/diagnosis/valve/monofuel contexts');p.add_argument('--temperature-profile-audit',action='store_true',help='audit all temperature-source low flag bits over three MAP modes')
a=p.parse_args()
if a.temperature_profile_audit:
 if any(v for k,v in vars(a).items()if k.endswith('_profile_audit')and k!='temperature_profile_audit'):p.error('choose one profile audit')
 a.map_profile_audit=True
if a.partial_petrol_profile_audit:
 if any([a.monofuel_profile_audit,a.valve_profile_audit,a.pressure_profile_audit,a.strategy_profile_audit,a.petrol_profile_audit,a.map_profile_audit,a.extra_injection_profile_audit,a.changeover_profile_audit]):p.error('choose one profile audit')
 a.map_profile_audit=True
if a.monofuel_profile_audit:
 if any([a.valve_profile_audit,a.pressure_profile_audit,a.strategy_profile_audit,a.petrol_profile_audit,a.map_profile_audit,a.extra_injection_profile_audit,a.changeover_profile_audit]):p.error('choose one profile audit')
 a.map_profile_audit=True
if a.valve_profile_audit:
 if any([a.pressure_profile_audit,a.strategy_profile_audit,a.petrol_profile_audit,a.map_profile_audit,a.extra_injection_profile_audit,a.changeover_profile_audit]):p.error('choose one profile audit')
 a.map_profile_audit=True
if a.pressure_profile_audit:
 if a.strategy_profile_audit or a.petrol_profile_audit or a.map_profile_audit or a.extra_injection_profile_audit or a.changeover_profile_audit:p.error('choose one profile audit')
 a.map_profile_audit=True
if a.strategy_profile_audit:
 if a.petrol_profile_audit or a.map_profile_audit or a.extra_injection_profile_audit or a.changeover_profile_audit:p.error('choose one profile audit')
 a.map_profile_audit=True
if a.changeover_profile_audit:
 if a.petrol_profile_audit or a.map_profile_audit or a.extra_injection_profile_audit:p.error('choose one profile audit')
 a.map_profile_audit=True
if a.petrol_profile_audit:
 if a.map_profile_audit or a.extra_injection_profile_audit:p.error('choose one profile audit')
 a.map_profile_audit=True
if a.extra_injection_profile_audit:
 if a.map_profile_audit:p.error('choose one profile audit')
 a.map_profile_audit=True
b=a.exe.read_bytes();digest=hashlib.sha256(b).hexdigest();runtime=json.loads(a.autocal_defaults.read_text())
if digest!='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433' or runtime['binary_sha256']!=digest:p.error('unsupported inputs')
root=Path(__file__).resolve().parents[1]
missing=json.loads((root/'research/config_schema_evidence.json').read_text())['missing_keys']
def walk(node):
 yield node
 for child in node['children']:yield from walk(child)
components=[]
for form in extract(a.exe)['forms']:
 for c in walk(form):
  props=c['properties'];section=props.get('FileSection');prefix=props.get('FileKeyName')
  if not section or not prefix:continue
  section='AutoCal_2' if section=='AutoCal' else section
  if any(x['section']==section and x['key'].startswith(prefix) and (x['key']==prefix or re.fullmatch(r'[0-9]+(?:_[0-9]+)?',x['key'][len(prefix):])) for x in missing):components.append(dict(c,form=form['name']))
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
profiles=[];custom_tables={};flag_reads=[]
ecu=obj+0x10000
if a.map_profile_audit:
 w(0xc30608,ecu);w(0xc2ee28,ecu+0x8000);w(ecu+0x8000,ecu)
 def observe_flags(u,access,address,size,value,_):flag_reads.append([address-ecu,size])
 u.hook_add(UC_HOOK_MEM_READ,observe_flags,begin=ecu+0x235c,end=ecu+(0x236b if a.strategy_profile_audit or a.minimum_gas_profile_audit else 0x2363))
if a.pressure_profile_audit:u.hook_add(UC_HOOK_MEM_READ,observe_flags,begin=ecu+0x1e6c,end=ecu+0x1e83)
if a.changeover_profile_audit:u.hook_add(UC_HOOK_MEM_READ,observe_flags,begin=ecu+0x2524,end=ecu+0x2527)
profile_flags=[9344,1152,1168,9856,1664,1680]if a.petrol_profile_audit else [9856,1664,1680]if a.extra_injection_profile_audit else [9344,1152,1168]
contexts=[(None,None)]if not a.map_profile_audit else [(f1,f2)for f1 in profile_flags for f2 in ([1,9,129,137,257,265,385,393]if a.petrol_profile_audit else [137,129])]
if a.partial_petrol_profile_audit or a.minimum_gas_profile_audit:contexts=[((f1 if valve else f1&~128)|(256 if mono else 0),f2|(0 if partial else 8192))for f1 in [9344,1152,1168,9856,1664,1680]for f2 in [1,9,129,137,257,265,385,393]for valve in [False,True]for mono in [False,True]for partial in [True,False]]
if a.minimum_gas_profile_audit:contexts=[(*c,fallback)for c in contexts for fallback in [0,32768]]
if a.monofuel_profile_audit:contexts=[((f1 if valve else f1&~128)|(256 if mono else 0),f2)for f1 in [9344,1152,1168,9856,1664,1680]for f2 in [137,129]for valve in [False,True]for mono in [False,True]]
if a.valve_profile_audit:contexts=[(f1 if enabled else f1&~128,f2)for f1 in [9344,1152,1168,9856,1664,1680]for f2 in [137,129]for enabled in [False,True]]
if a.strategy_profile_audit:contexts=[(9344|(64 if strategy in [2,4]else 0),137|(16384 if strategy==1 else 0)|(32 if turbo else 0),64 if strategy in [3,4]else 0)for strategy in range(5)for turbo in [False,True]]
if a.changeover_profile_audit:contexts=[(9344,137,speed)for speed in [0,1500,1501]]
pressure_presets=json.loads((root/'research/pressure_sensor_evidence.json').read_bytes())['presets'] if a.pressure_profile_audit else []
if a.pressure_profile_audit:contexts=[(1168 if i==0 else 9344,137,i)for i in range(7)]
if a.temperature_profile_audit:contexts=[(f1,136|bits)for f1 in [9344,1152,1168]for bits in range(8)]
for profile,context in [(p,c)for p in runtime['profiles']for c in contexts if not a.map_profile_audit or p['module_selector']==0]:
 if a.map_profile_audit:w(ecu+0x235c,context[0]);w(ecu+0x2360,context[1])
 if a.minimum_gas_profile_audit:w(ecu+0x2364,context[2]);w(ecu+0x2368,0)
 if a.strategy_profile_audit:w(ecu+0x2364,0);w(ecu+0x2368,context[2])
 if a.changeover_profile_audit:w(ecu+0x2524,context[2])
 if a.pressure_profile_audit:
  preset=pressure_presets[context[2]]
  for i,n in enumerate([100,500,100,500,preset['offset'],preset['slope']]):w(ecu+0x1e6c+4*i,n)
 module=profile['module_selector'];overrides={x['name']:x for x in profile['fields']};entries=[]
 for c in components:
  props=c['properties'];default=props.get('DefaultValue',0);rows=1;cols=1
  if c['class']=='TAebVector':
   cols=props.get('ArrayDimension',len(default)-1 if isinstance(default,list) else 0)
   defaults=default[1:] if isinstance(default,list) else [default]*cols
  elif c['class']=='TAebMatrix':
   rows=props.get('RowCount',default[0] if isinstance(default,list) else 0);cols=props.get('ColCount',default[1] if isinstance(default,list) else 0)
   defaults=default[2:] if isinstance(default,list) else [default]*(rows*cols)
  else:defaults=[default]
  bounds=(props.get('ValueMin',0),props.get('ValueMax',0))
  section=props['FileSection']
  if section=='AutoCal':
   override=overrides[c['name']];section=override['section'];default=override['default'];defaults=default if isinstance(default,list) else [default]
   cols=len(defaults) if c['class']=='TAebVector' else 1;bounds=(override['value_min'],override['value_max'])
  if len(defaults)!=rows*cols:raise ValueError(f'default shape mismatch {c["name"]}')
  u.mem_write(obj,bytes(0x1000));w(obj,vmt)
  width=props.get('DataLength',1);w(obj+0x60,width);w(obj+0x5c,props.get('DataMask',(1<<(8*width))-1));u.mem_write(obj+0x71,bytes([props.get('Signed',False)]))
  transformation=props.get('Transformation','ttNone');w(obj+0x7c,{'ttNone':0,'ttFormula':1,'ttCustom':4}[transformation])
  for i,coefficient in enumerate(props.get('Coeffs',[1,0,0,1])):u.mem_write(obj+0x88+i*8,struct.pack('<d',coefficient))
  u.mem_write(obj+0xa8,struct.pack('<d',props.get('Precision',0)))
  u.mem_write(obj+0xb0,struct.pack('<dd',*bounds))
  if transformation=='ttCustom':
   to_ecu,to_user=callbacks[props['OnConvertToEcu']]
   # cdecl(obj,double) -> event ECX=integer output, stack=double (RET8).
   bridge(bridges[0],bytes.fromhex('5589e583ec048d4dfcff7510ff750ce8000000008b45fc89ec5dc3'),to_ecu)
   # cdecl(obj,raw) -> event ECX=raw, stack=double output (RET4), returns ST0.
   bridge(bridges[1],bytes.fromhex('5589e583ec088b4d0c8d45f850e800000000dd45f889ec5dc3'),to_user)
   w(vmt+0x68,bridges[0]);w(vmt+0x70,bridges[1])
  if transformation=='ttCustom' and a.custom_tables and c['name'] not in custom_tables:
   transitions=[];previous=None
   for raw in range(1<<(8*width)):
    physical=run(0x8c8ddc,struct.pack('<Ii',obj,raw),True)
    value=format(physical,'.6g')
    if value!=previous:transitions.append(dict(first=raw,value=value));previous=value
   custom_tables[c['name']]=transitions
  for index,value in enumerate(defaults):
   raw=run(0x8c8650,struct.pack('<IdI',obj,value,0))
   if raw>=0x80000000:raw-=0x100000000
   physical=run(0x8c8ddc,struct.pack('<Ii',obj,raw),True)
   kind=props.get('Type','')
   suffix=''
   if c['class']=='TAebVector' or c['class']=='TAebMatrix' and kind=='mtVector':suffix=str(index)
   elif c['class']=='TAebMatrix':suffix=f'{index//cols}_{index%cols}'
   elif kind=='ntVectorElement':suffix=str(props.get('RowIndex',0))
   elif kind=='ntMatrixElement':suffix=f'{props.get("RowIndex",0)}_{props.get("ColIndex",0)}'
   entries.append(dict(name=c['name'],section=section,key=props['FileKeyName']+suffix,raw=raw,physical=physical,
                       value=format(physical,'.6g') if props.get('StoreUserValue',True) else str(raw)))
 profiles.append(dict(module_selector=module,entries=entries,**(dict(flag1=context[0],flag2=context[1],**({'flag3':context[2]}if a.minimum_gas_profile_audit else{}),**({'flag4':context[2]}if a.strategy_profile_audit else{}),**({'speed':context[2]}if a.changeover_profile_audit else{}))if a.map_profile_audit else{})))
if a.map_profile_audit:
 assert len(profiles)==(24 if a.temperature_profile_audit else 768 if a.minimum_gas_profile_audit else 384 if a.partial_petrol_profile_audit else 48 if a.monofuel_profile_audit else 24 if a.valve_profile_audit else 7 if a.pressure_profile_audit else 10 if a.strategy_profile_audit else 3 if a.changeover_profile_audit else 48 if a.petrol_profile_audit else 6) and not flag_reads
 assert all(p['entries']==profiles[0]['entries']for p in profiles)
 fingerprint=lambda x:hashlib.sha256(json.dumps(x,sort_keys=True,separators=(',',':')).encode()).hexdigest()
 report=dict(binary_sha256=digest,scope=('Native module0 component defaults under24 temperature-source/MAP contexts.'if a.temperature_profile_audit else 'Native module0 component defaults under768 ordinary/partial-petrol/minimum-gas-fallback contexts.'if a.minimum_gas_profile_audit else 'Native module0 component defaults under384 ordinary/partial-petrol MAP/sensitivity/diagnosis/valve/monofuel contexts.'if a.partial_petrol_profile_audit else 'Native module0 component defaults under48 ordinary/monofuel MAP/sensitivity/diagnosis/valve profiles.'if a.monofuel_profile_audit else 'Native module0 component defaults under24 valve/MAP/sensitivity/diagnosis profiles.'if a.valve_profile_audit else 'Native module0 component defaults under seven pressure calibration presets; pressure word reads also observed.'if a.pressure_profile_audit else 'Native module0 component default conversions under ten strategy/turbo profiles.'if a.strategy_profile_audit else 'Native module0 component default conversions under gas-start/acceleration/deceleration contexts.'if a.changeover_profile_audit else 'Native module0 component default encode/decode wrappers under48 synthetic MAP/sensitivity/diagnosis/petrol mode contexts.'if a.petrol_profile_audit else 'Native module0 component default encode/decode wrappers under six synthetic MAP/diagnosis flag contexts.')+' DFM/factory metadata and default temperature curve are held fixed. All external calls whitelisted, no native UI/import/OS/serial. This does not establish arbitrary metadata, firmware or vehicle behaviour.',**({'sensitivity_disabled':True}if a.extra_injection_profile_audit else {}),component_entries=len(profiles[0]['entries']),entries_sha256=fingerprint(profiles[0]['entries']),observed_flag_word_reads=flag_reads,profiles=[dict(flag1=p['flag1'],flag2=p['flag2'],**({'flag3':p['flag3']}if a.minimum_gas_profile_audit else{}),**({'flag4':p['flag4']}if a.strategy_profile_audit else{}),**({'speed':p['speed']}if a.changeover_profile_audit else{}),entries_sha256=fingerprint(p['entries']))for p in profiles])
 with a.output.open('x')as f:json.dump(report,f,indent=2);f.write('\n')
 print('Verified',report['component_entries'],'identical native component encode/decode entries across',len(profiles),'contexts; no flag-word reads')
else:
 with a.output.open('x') as f:json.dump(dict(binary_sha256=digest,scope='native default conversions; C %g spelling inferred from format literal',profiles=profiles,custom_tables=custom_tables),f,indent=2);f.write('\n')
 print([(x['module_selector'],len(x['entries'])) for x in profiles])
