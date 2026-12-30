#!/usr/bin/env python3
"""Trace native core configuration writes with serial calls intercepted.

RESEARCH ONLY. Components and the serial prefix/finalisation are not executed.
The date is synthetic; no OS clock, file I/O in AEB, or serial call can run.
The resulting partial trace is not a production restore plan.

Usage: python trace_native_restore.py researched.exe synthetic.ini --output trace.json
Requires unicorn==2.1.4 and capstone==5.0.9 in an isolated research environment.
The hash-checked EXE is mapped only in the emulator; entrypoints, initializers,
GUI, imports and serial operations never execute. Every CALL is intercepted,
explicitly modelled, or restricted to researched pure native helpers.
Output includes binding offsets and raw values and is created with mode0600.
Use make_restore_fixture.py to avoid retaining private vehicle calibration.
"""
import sys,struct,json,hashlib,configparser,argparse,collections,re,os
from pathlib import Path
from unicorn import *
from unicorn.x86_const import *
from capstone import *
parser=argparse.ArgumentParser(description=__doc__)
parser.add_argument('exe',type=Path)
parser.add_argument('decoded_config',type=Path)
parser.add_argument('--output',required=True,type=Path)
parser.add_argument('--x87-control',type=lambda s:int(s,0),default=0x1272,help='emulated x87 control word; 53-bit precision reproduces the saved timing default')
parser.add_argument('--diagnosis-profile-audit',action='store_true',help='include native mode2 after synthetic file load; record read descriptors for diagnosis profile comparison')
parser.add_argument('--map-profile-audit',action='store_true',help='include native mode2 and both flag words for MAP operating-profile comparison')
parser.add_argument('--defaults-only',action='store_true',help='native default initialization and save only; ignores saved values except map shape')
parser.add_argument('--values-output',type=Path,help='private native values for local comparison; never commit')
parser.add_argument('--transactions',type=Path,help='offline legacy read transactions; starts from native defaults, not saved values')
parser.add_argument('--seed-transactions',type=Path,help='seed the native object with captured reads before loading the file; no serial I/O')
parser.add_argument('--injector-resource',type=Path,help='offline injection-only native mode9 using a decoded factory resource; emits before/after native fields')
parser.add_argument('--factory-mask',type=lambda s:int(s,0),default=0x40,help='research native mode9 resource mask; requires a factory resource; selected-injector trace remains mask0x40')
parser.add_argument('--injector-code',type=int,help='research selected injector including custom map and native parameter setters; requires --injector-resource')
parser.add_argument('--sensor-curves',action='store_true',help='model ordinary ECU0x38 curve installation and execute both native inverse helpers')
args_cli=parser.parse_args()
profile_audit=args_cli.diagnosis_profile_audit or args_cli.map_profile_audit
if args_cli.injector_code is not None and not args_cli.injector_resource:parser.error('injector-code requires injector-resource')
if args_cli.factory_mask not in [2,0x40,0x80]:parser.error('factory-mask must be an independently established 2,0x40 or0x80')
if args_cli.factory_mask!=0x40 and (not args_cli.injector_resource or args_cli.injector_code is not None):parser.error('non-injector factory mask requires a resource and no injector-code')
if args_cli.output.exists():parser.error('output already exists')
if args_cli.defaults_only and args_cli.transactions:parser.error('defaults-only cannot load transactions')
if args_cli.injector_resource and (args_cli.seed_transactions or args_cli.transactions or args_cli.defaults_only):parser.error('injector resource trace requires a synthetic file baseline')
if args_cli.seed_transactions and (args_cli.transactions or args_cli.defaults_only):parser.error('seed-transactions requires a normal file load')
path=args_cli.exe
b=path.read_bytes()
if hashlib.sha256(b).hexdigest()!='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433':
 parser.error('unsupported EXE build')
u=Uc(UC_ARCH_X86,UC_MODE_32);u.mem_map(0x400000,0x1200000);u.mem_map(0,0x1000);u.mem_map(0x3000000,0x1000000);u.mem_map(0x4000000,0x100000)
pe=struct.unpack_from('<I',b,60)[0];n=struct.unpack_from('<H',b,pe+6)[0];opt=struct.unpack_from('<H',b,pe+20)[0]
for i in range(n):
 _,va,size,raw=struct.unpack_from('<4I',b,pe+24+opt+i*40+8);u.mem_write(0x400000+va,b[raw:raw+size])
# 53-bit arithmetic reproduces the independently observed Prt00043 default.
# This is an explicit emulation setting, not a measurement of AEB's startup CW.
u.reg_write(UC_X86_REG_FPCW,args_cli.x87_control)
obj=0x3000000;bp=0x4080000;heap=0x3100000;md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True
r=lambda a:struct.unpack('<I',u.mem_read(a,4))[0]
def w(a,x):u.mem_write(a,struct.pack('<I',x&0xffffffff))
def reg(x):return u.reg_read(x)
def string(a):
 if not a:return ''
 data=bytearray()
 for i in range(10000):
  c=bytes(u.mem_read(a+i*2,2))
  if c==b'\0\0':break
  data.extend(c)
 return data.decode('utf-16le')
def alloc(s):
 global heap
 a=heap;data=s.encode('utf-16le')+b'\0\0';w(a,len(s));a+=4;u.mem_write(a,data);heap=a+len(data)+8;return a
cfg=configparser.ConfigParser(interpolation=None);cfg.optionxform=str;cfg.read(args_cli.decoded_config)
if cfg.get('Generale','Centralina',fallback='')!='MODELLO_2568D':
 parser.error('this discovery profile requires MODELLO_2568D')
injector_map_doc=json.loads((Path(__file__).parent/'injector_map_evidence.json').read_text())
injector_lookup_doc=json.loads((Path(__file__).parent/'injector_presets_evidence.json').read_text())
assert injector_map_doc['exe_sha256']==hashlib.sha256(b).hexdigest()
assert injector_lookup_doc['dll_sha256']=='eb7d1200b034f555bbd8e9c3b14d275e20e7d4847b32bfad25efbe806da2ad1e'
injector_maps={v['name']:v for v in injector_map_doc['maps']}
map_lookups=[];touched=set();selector_probes={}
out=[];reads=[];bindings={};last=[];cache={};mode=1;writes=[];memory_reads=[]
skipped=collections.Counter()
wire={};wire_observations=[];last_status=0
transaction_input=args_cli.transactions or args_cli.seed_transactions
if transaction_input:
 for line in transaction_input.read_text().splitlines():
  tx=json.loads(line);request=bytes.fromhex(tx.get('request_hex',''))
  if not request or request[0] not in [8,9,10,40,41]:continue
  # Legacy framing: operation, record, optional index/column, checksum.
  body=request[:-1];at=2;serial=body[1]
  if serial==255:
   serial+=body[2];at+=1
  row=body[at] if request[0] in [9,10,41] else None
  col=body[at+1] if request[0]==10 else None
  key=(serial,bool(request[0]&0x20),row,col)
  wire.setdefault(key,tx)

w(bp+8,obj);w(bp+12,mode);w(bp+24,0xffffffff);u.reg_write(UC_X86_REG_EBP,bp);u.reg_write(UC_X86_REG_ESP,bp-0x4000)
w(obj+0x2358,2560) # Supported profile timebase, independently read as scalar121.
w(obj+0x235c,0x2480);w(obj+0x2360,0x89);u.mem_write(obj+0x20d4,bytes.fromhex('0038340b'))
# Valid pointer chains for the native protocol status probe. Status calls are intercepted.
w(obj+0x6c,obj+0x8000);w(obj+0x8040,obj+0x9000);w(obj+0x9000,obj+0xa000)
w(0xc30608,obj)
curve_source=Path(__file__).resolve().parents[1]/'internal/temperature/sensor_curves.json'
curve_doc=json.loads(curve_source.read_text())
if curve_doc['exe_sha256']!=hashlib.sha256(b).hexdigest():raise ValueError('curve build mismatch')
curve=curve_doc['curves']['default']
w(0xc30620,len(curve['adc']));w(0xc30624,curve['base_c']);w(0xc30628,curve['step_c'])
for i,adc in enumerate(curve['adc']):w(0xb8f308+i*4,adc)
def install_sensor_curve(kind,selector):
 names=({0:'default',1:'reducer1',2:'reducer2_38',3:'reducer3',4:'reducer4',5:'reducer5',6:'reducer6'} if kind=='reducer' else {0:'default',1:'gas1',2:'gas2'})
 code=(selector&31)if kind=='reducer'else((selector>>5)&7)
 if selector>255 or code not in names:raise ValueError('unsupported ordinary sensor selector')
 curve=curve_doc['curves'][names[code]]
 array,count,base,step=(0xb8f240,0xc3060c,0xc30610,0xc30614)if kind=='reducer'else(0xb8f308,0xc30620,0xc30624,0xc30628)
 w(count,len(curve['adc']));w(base,curve['base_c']);w(step,curve['step_c'])
 for i,adc in enumerate(curve['adc']):w(array+i*4,adc)
if args_cli.sensor_curves:
 selector=int(cfg['Temperatura']['TipoSensoreTemperaturaGas']);install_sensor_curve('reducer',selector);install_sensor_curve('gas',selector)

for i in range(256):w(0xc2fccc+i*4,i);w(0xc300cc+i*4,i)
def hook(u,a,size,_):
 global heap,last_status
 if a==0x54c1cc:
  u.emu_stop();return
 ins=cache.get(a)
 if ins is None:
  ins=next(md.disasm(bytes(u.mem_read(a,size)),a));cache[a]=ins
 last.append(f'{a:x} {ins.mnemonic} {ins.op_str}')
 if len(last)>10:last.pop(0)
 if ins.mnemonic!='call':return
 target=ins.operands[0].imm if ins.operands[0].type==CS_OP_IMM else None
 sp=reg(UC_X86_REG_ESP);args=[r(sp+i*4) for i in range(6)]
 eax=reg(UC_X86_REG_EAX);edx=reg(UC_X86_REG_EDX);ecx=reg(UC_X86_REG_ECX)
 if target in [0x550a1c,0x550a9c,0x550b1c,0x550bb0,0x550c4c]:
  count=((edx>>12)&255) if edx&0x100 and target in [0x550a9c,0x550c4c] else 1
  width=2 if edx&0x200 else 1
  pointer=ecx if target in [0x550a9c,0x550c4c] else None
  values=[r(pointer+4*i) for i in range(count)] if pointer is not None else [ecx if target==0x550a1c else args[0]]
  writes.append(dict(at=hex(a),helper=hex(target),code=edx,record=(edx&255)+(255 if edx&0x10000000 else 0),width=width,count=count,values=values,pointer=pointer-obj if pointer is not None else None,index=(args[0] if target==0x550c4c else ecx) if target in [0x550b1c,0x550bb0,0x550c4c] else None,column=args[1] if target==0x550bb0 else None,last_reads=memory_reads[-5:]))
  if target in [0x550b1c,0x550c4c]:u.reg_write(UC_X86_REG_ESP,sp+4)
  if target==0x550bb0:u.reg_write(UC_X86_REG_ESP,sp+8)
  u.reg_write(UC_X86_REG_EAX,1)
 elif target in [0x55086c,0x5508ec,0x550980]:
  reads.append(dict(at=hex(a),helper=hex(target),code=edx,destination=ecx-obj,index=(args[1] if target==0x550980 else args[0]) if target!=0x55086c else None,column=args[0] if target==0x550980 else None))
  if transaction_input:
   serial=(edx&255)+(255 if edx&0x10000000 else 0)
   row=(args[1] if target==0x550980 else args[0]) if target!=0x55086c else None
   col=args[0] if target==0x550980 else None
   query=(serial,bool(edx&0x100) and col is None,row,col)
   tx=wire.get(query);payload=bytes.fromhex(tx.get('payload_hex','')) if tx else b''
   last_status=0 if tx and tx['status']==83 else 4
   count=((edx>>12)&255) if edx&0x100 and target!=0x550980 else 1
   width=2 if edx&0x200 else 1
   if last_status==0:
    if count==1 and len(payload)==1 and width==2:width=1
    if len(payload)!=count*width:
     raise RuntimeError(f'wire length mismatch for {query}: {len(payload)} vs {count*width}')
    for index in range(count):
     value=int.from_bytes(payload[index*width:(index+1)*width],'little',signed=bool(edx&0x400))
     w(ecx+index*4,value)
   wire_observations.append(dict(at=hex(a),query=list(query),status=tx['status'] if tx else None))

  if target==0x5508ec:u.reg_write(UC_X86_REG_ESP,sp+4)
  if target==0x550980:u.reg_write(UC_X86_REG_ESP,sp+8)
  u.reg_write(UC_X86_REG_EAX,1)
 elif target in [0x4fd928,0x4fda34]:
  section,key=string(args[3]),string(args[2]);v=cfg.get(section,key,fallback=None)
  if (args_cli.transactions or args_cli.defaults_only) and (section,key) not in [('MappaCoefficientiK','NumeroRighe'),('MappaCoefficientiK','NumeroColonne')]:v=None
  if obj<=args[1]<obj+0x8000:bindings[(section,key)]={'offset':args[1]-obj,'reader':hex(target),'at':hex(a)}
  if v is not None:
   if target==0x4fda34:u.mem_write(args[1],bytes([int(v)&255]))
   else:w(args[1],int(v))
 elif target==0x4fdb40:
  bindings[(string(args[3]),string(args[2]))]={'offset':args[1]-obj,'reader':hex(target),'at':hex(a)}
  v=cfg.get(string(args[3]),string(args[2]),fallback=None)
  if args_cli.transactions or args_cli.defaults_only:v=None
  if v is not None:u.mem_write(args[1],v.encode('latin1')+b'\0')
 elif target in [0x4fdec4,0x4fde34]:
  out.append(dict(at=hex(a),writer=hex(target),section=string(args[3]),key=string(args[2]),value=int(bool(args[1]&255)) if target==0x4fde34 else args[1]))

 elif args_cli.sensor_curves and target in [0x504030,0x504740]:
  install_sensor_curve('reducer'if target==0x504030 else'gas',args[1]if target==0x504030 else r(obj+0x20e8))
 elif target in [0xae1438,0x404718,0xadefa0,0x50b940,0x504030,0x504740,0x54f524]:
  skipped[hex(target)]+=1
 elif target in [0x8c945c,0x8ccdd0]:
  u.reg_write(UC_X86_REG_ESP,sp+8)
 elif target==0x4fdf54:
  v=bytearray();ptr=args[1]
  while u.mem_read(ptr,1)!=b'\0':v.extend(u.mem_read(ptr,1));ptr+=1
  out.append(dict(at=hex(a),writer=hex(target),section=string(args[3]),key=string(args[2]),value=v.decode('latin1')))
 elif target==0xace330:
  u.mem_write(args[0],bytes(u.mem_read(args[1],args[2])));u.reg_write(UC_X86_REG_EAX,args[0])
 elif target==0xace7bb:
  u.mem_write(args[0],bytes([args[1]&255])*args[2]);u.reg_write(UC_X86_REG_EAX,args[0])
 elif args_cli.sensor_curves and target in [0x4f6364,0x4f61f8,0x4f6454]:
  return
 elif target==0x4f6364:
  u.reg_write(UC_X86_REG_EAX,0)
 elif target==0xae1520:
  u.reg_write(UC_X86_REG_EAX,int(string(r(args[0]))==string(r(args[1]))))
 elif target==0x5a612c:
  w(edx,alloc(string(eax).replace('\\','/').rsplit('/',1)[-1]));u.reg_write(UC_X86_REG_EAX,edx)
 elif target==0x4066b8:
  ptr=heap;data=string(r(args[1])).encode('latin1')+b'\0';u.mem_write(ptr,data);heap+=len(data)+8;w(args[0],ptr);u.reg_write(UC_X86_REG_EAX,args[0])
 elif target==0x54ca50:
  w(args[0],alloc(cfg['Generale']['Centralina']));u.reg_write(UC_X86_REG_EAX,args[0])
 elif target==0x433134:
  w(eax,0)
 elif target==0x43337c:
  w(args[0],0);u.reg_write(UC_X86_REG_EAX,args[0])
 elif target==0x41208c:
  w(args[0],0);u.reg_write(UC_X86_REG_EAX,args[0])
 elif target in [0x432b30,0x432f2c]:
  w(args[0],0);u.reg_write(UC_X86_REG_EAX,args[0])
 elif target is None and ins.op_str in ['dword ptr [0xb5d240]','dword ptr [0xb5d29c]','dword ptr [0xb5d2a0]']:
  u.reg_write(UC_X86_REG_EAX,0)
 elif target==0x4046e8:
  w(args[0],0);u.reg_write(UC_X86_REG_EAX,args[0])
 elif target in [0xae11b4,0xae12e8]:
  if target==0xae11b4:
   raw=bytearray();ptr=args[1]
   while ptr and u.mem_read(ptr,1)!=b'\0':raw.extend(u.mem_read(ptr,1));ptr+=1
   text=raw.decode('latin1')
  else:text=string(args[1])
  w(args[0],alloc(text));u.reg_write(UC_X86_REG_EAX,args[0])
 elif target==0xae148c:
  w(args[0],alloc(string(r(args[1]))+string(r(args[2]))));u.reg_write(UC_X86_REG_EAX,args[0])
 elif target==0xae1cf4:
  w(args[0],alloc(string(args[1])+string(r(args[2]))));u.reg_write(UC_X86_REG_EAX,args[0])
 elif target==0x5a4c74:
  w(edx,alloc(str(eax)));u.reg_write(UC_X86_REG_EAX,edx)
 elif args_cli.injector_resource and target==0x420664:
  code=args[1];fuel=string(args[2]).lower()
  matches=[m for m in injector_maps.values() if code in m['injector_codes'] and m['fuel'] in [fuel,'all']]
  selected=matches[0] if matches else injector_maps['default_map_all']
  w(args[0],alloc(selected['name']));u.reg_write(UC_X86_REG_EAX,args[0]);map_lookups.append(dict(code=code,fuel=fuel,name=selected['name']))
 elif args_cli.injector_resource and target==0x4202f0:
  selected=injector_maps[string(args[1])]
  for row in range(13):
   for col in range(12):w(args[0]+(row*12+col)*4,selected['rows'][row][col] if row<len(selected['rows']) else 0xffffffff)
  u.reg_write(UC_X86_REG_EAX,1)
 elif args_cli.injector_resource and target in [0xadc010,0x5512b0,0x509760,0x50a990,0x504ecc,0x5034a0,0x5033c4,0x503390,0x504d94,0x5052a4,0x4fbfe4,0x503860,0x500058]:
  return
 elif target in [0x5a89cc,0x507d20,0x4ffd10,0x502534,0x50253c,0xad711c,0x4f60f4,0x505134,0x5c5190,0x507108,0x50905c,0x5052f0,0x4fc004,0x5077ac,0x507eac,0x4f65c0]:
  # Execute the original pure capability predicate; no OS calls.
  return
 elif target is None and ins.op_str=='dword ptr [ebx + 0xcc]':
  if transaction_input:
   # The recorded probe precedes vector124 and returns a two-byte element.
   # Keep this release/profile-specific until the DLL's generic dispatch is recovered.
   probe=wire.get((edx,False,0,None))
   width=len(bytes.fromhex(probe['payload_hex'])) if probe and probe['status']==83 else -1
   reads.append(dict(at=hex(a),helper='captured_element_width_probe',code=edx,index=ecx,reply_width=width))
   u.reg_write(UC_X86_REG_EAX,width&0xffffffff)
  else:
   reads.append(dict(at=hex(a),helper='metadata_query_unresolved',code=edx,index=ecx));u.reg_write(UC_X86_REG_EAX,0xffffffff)
 elif target is None and ins.op_str in ['dword ptr [edx + 0xe4]', 'dword ptr [edx + 0xe8]']:
  u.reg_write(UC_X86_REG_EAX,last_status if ins.op_str.endswith('0xe8]') else 0)
 elif target is None:
  raise RuntimeError(f'indirect at {a:x}: {ins.op_str}')
 else:raise RuntimeError(f'unhandled call {target:x} at {a:x}, args {[hex(x) for x in args]}')
 u.reg_write(UC_X86_REG_EIP,a+size)
def memory(u,access,address,size,value,_):
 if mode==8 and obj<=address<obj+0x8000:memory_reads.append(dict(offset=address-obj,size=size))
u.mem_write(0x5a89cc,bytes.fromhex("d9eec3")) # Synthetic date=0; no OS clock is called.
u.hook_add(UC_HOOK_MEM_READ,memory)
def modified(u,access,address,size,value,_):
 if mode in [9,'parameters','pressure_dependency'] and obj<=address<obj+0x8000:touched.update(range(address-obj,address-obj+size))
u.hook_add(UC_HOOK_MEM_WRITE,modified)
def invoke(address,eax=0,edx=0,ecx=0,arguments=()):
 sp=bp-0x8000;w(sp,0x4001000)
 for i,value in enumerate(arguments):w(sp+4+i*4,value)
 u.reg_write(UC_X86_REG_ESP,sp);u.reg_write(UC_X86_REG_EAX,eax);u.reg_write(UC_X86_REG_EDX,edx);u.reg_write(UC_X86_REG_ECX,ecx)
 u.emu_start(address,0x4001000,count=100000)
 if reg(UC_X86_REG_EIP)!=0x4001000:raise RuntimeError('probe instruction limit')
 return reg(UC_X86_REG_EAX)
u.hook_add(UC_HOOK_CODE,hook)
phase_results=[]
baseline_cfg=cfg
preset_before=[]
if args_cli.injector_resource:
 preset_cfg=configparser.ConfigParser(interpolation=None);preset_cfg.optionxform=str;preset_cfg.read(args_cli.injector_resource)
for mode in ([1,4,9,4] if args_cli.injector_resource else [1,2,1,8] if args_cli.seed_transactions else [1,2,8] if profile_audit else [1,8]):
 if args_cli.injector_resource:
  if mode==4:cfg=baseline_cfg
  if mode==9:
   preset_before=list(out);out.clear();cfg=preset_cfg
   if args_cli.factory_mask!=0x40:
    w(bp+32,obj+0xd000);w(obj+0xd000,1);w(obj+0xd004,int(baseline_cfg['Iniezione']['TipoIniettoreSoftware']));w(obj+0xd008,invoke(0x4ffd10,eax=obj,edx=1))
   if args_cli.injector_code is not None:
    for feature in [1,18,27]:selector_probes[str(feature)]=invoke(0x4ffd10,eax=obj,edx=feature)
    selector_probes['old_curve4']=r(obj+0x1e6c+4*4);selector_probes['old_curve5']=r(obj+0x1e6c+5*4)
    w(bp+32,obj+0xd000);w(obj+0xd000,1);w(obj+0xd004,args_cli.injector_code);w(obj+0xd008,selector_probes['1'])
  w(bp+24,args_cli.factory_mask if mode==9 else 0xffffffff)
 w(obj+0x37dc,obj+0xc000);w(obj+0xc008,0)
 w(bp+12,mode)
 u.reg_write(UC_X86_REG_EBP,bp)
 u.reg_write(UC_X86_REG_ESP,bp-0x4000)
 try:
  u.emu_start(0x50c369,0x54c87a,count=2000000)
  if reg(UC_X86_REG_EIP)!=0x54c1cc:raise RuntimeError('instruction budget exhausted')
  phase_results.append({'mode':mode,'reached_boundary':True,**({'flag2':r(obj+0x2360)}if profile_audit else{}),**({'flag1':r(obj+0x235c)}if args_cli.map_profile_audit else{})})
  if mode==9 and args_cli.injector_code is not None:
   mode='parameters'
   u.mem_write(obj+0x3d2,b'\x01') # Native setters write only into intercepted transport helpers.
   params=next(row for row in injector_lookup_doc['parameters']if row['code']==args_cli.injector_code)
   w(bp-0xb00,obj+0xe000)
   for i,value in enumerate([params['code']]+params['parameters']):w(obj+0xe000+i*4,value)
   w(0xc2ee28,obj+0xb000);w(obj+0xb000,obj);w(bp-0xafc,obj+0xf000)
   u.reg_write(UC_X86_REG_EBP,bp);u.reg_write(UC_X86_REG_ESP,bp-0x5000);u.reg_write(UC_X86_REG_EBX,bp-0xaf8)
   u.emu_start(0x469bc3,0x469fa9,count=100000)
   if reg(UC_X86_REG_EIP)!=0x469fa9:raise RuntimeError('parameter handler incomplete')
   phase_results.append({'mode':'parameters','reached_boundary':True})
   mode='pressure_dependency'
   w(bp-0x7c,selector_probes['old_curve4']);w(bp-0x78,selector_probes['old_curve5'])
   u.reg_write(UC_X86_REG_EBP,bp);u.reg_write(UC_X86_REG_ESP,bp-0x5000);u.reg_write(UC_X86_REG_EBX,obj+0xf000)
   u.emu_start(0x45eb7c,0x45ec18,count=100000)
   if reg(UC_X86_REG_EIP)!=0x45ec18:raise RuntimeError('pressure dependency handler incomplete')
   phase_results.append({'mode':'pressure_dependency','reached_boundary':True})
 except Exception as e:
  print('\n'.join(last),file=sys.stderr)
  raise RuntimeError(f'phase {mode} failed: {e}') from e
with os.fdopen(os.open(args_cli.output,os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o600),'w') as output_file:json.dump(dict(writes=writes,**(dict(reads=reads,phases=phase_results)if profile_audit else{}),bindings=[dict(section=k[0],key=k[1],**v)for k,v in bindings.items()],skipped=dict(skipped),**(dict(phases=phase_results,preset_before=preset_before,preset_after=out,resource_sha256=hashlib.sha256(args_cli.injector_resource.read_bytes()).hexdigest(),complete_injector_selection=False,factory_mask=args_cli.factory_mask,injector_code=args_cli.injector_code,selector_probes=selector_probes,map_lookups=map_lookups,touched_offsets=sorted(touched),scope='Factory resource mode9 at the recorded factory_mask; selected-type path includes modeled map database and native parameter handler when injector_code is set; ordinary profile pressure-curve dependency executes; broader profile/UI callbacks remain outside this trace') if args_cli.injector_resource else {})),output_file,indent=2)
print('native main writes',len(writes))
