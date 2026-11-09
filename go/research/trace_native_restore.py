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
parser.add_argument('--defaults-only',action='store_true',help='native default initialization and save only; ignores saved values except map shape')
parser.add_argument('--values-output',type=Path,help='private native values for local comparison; never commit')
parser.add_argument('--transactions',type=Path,help='offline legacy read transactions; starts from native defaults, not saved values')
args_cli=parser.parse_args()
if args_cli.output.exists():parser.error('output already exists')
if args_cli.defaults_only and args_cli.transactions:parser.error('defaults-only cannot load transactions')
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
out=[];reads=[];bindings={};last=[];cache={};mode=1;writes=[];memory_reads=[]
skipped=collections.Counter()
wire={};wire_observations=[];last_status=0
if args_cli.transactions:
 for line in args_cli.transactions.read_text().splitlines():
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
  if args_cli.transactions:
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
  bindings[(section,key)]={'offset':args[1]-obj,'reader':hex(target),'at':hex(a)}
  if v is not None:
   if target==0x4fda34:u.mem_write(args[1],bytes([int(v)&255]))
   else:w(args[1],int(v))
 elif target==0x4fdb40:
  v=cfg.get(string(args[3]),string(args[2]),fallback=None)
  if args_cli.transactions or args_cli.defaults_only:v=None
  if v is not None:u.mem_write(args[1],v.encode('latin1')+b'\0')
 elif target in [0x4fdec4,0x4fde34]:
  out.append(dict(at=hex(a),writer=hex(target),section=string(args[3]),key=string(args[2]),value=int(bool(args[1]&255)) if target==0x4fde34 else args[1]))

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
 elif target in [0x5a89cc,0x507d20,0x4ffd10,0x502534,0x50253c,0xad711c,0x4f60f4,0x505134,0x5c5190,0x507108,0x50905c,0x5052f0,0x4fc004,0x5077ac,0x507eac,0x4f65c0]:
  # Execute the original pure capability predicate; no OS calls.
  return
 elif target is None and ins.op_str=='dword ptr [ebx + 0xcc]':
  if args_cli.transactions:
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
u.hook_add(UC_HOOK_CODE,hook)
phase_results=[]
for mode in [1,8]:
 w(obj+0x37dc,obj+0xc000);w(obj+0xc008,0)
 w(bp+12,mode)
 u.reg_write(UC_X86_REG_EBP,bp)
 u.reg_write(UC_X86_REG_ESP,bp-0x4000)
 try:
  u.emu_start(0x50c369,0x54c87a,count=2000000)
  if reg(UC_X86_REG_EIP)!=0x54c1cc:raise RuntimeError('instruction budget exhausted')
  phase_results.append({'mode':mode,'reached_boundary':True})
 except Exception as e:
  print('\n'.join(last),file=sys.stderr)
  raise RuntimeError(f'phase {mode} failed: {e}') from e
with os.fdopen(os.open(args_cli.output,os.O_WRONLY|os.O_CREAT|os.O_EXCL,0o600),'w') as output_file:json.dump(dict(writes=writes,bindings=[dict(section=k[0],key=k[1],**v)for k,v in bindings.items()],skipped=dict(skipped)),output_file,indent=2)
print('native main writes',len(writes))
