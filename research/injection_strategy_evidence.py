#!/usr/bin/env python3
"""Verify native injection-strategy/turbo routing and dependent reset boundaries.
Hash-checked isolated native code, synthetic inputs, intercepted serial writes.
No entrypoint, GUI, import, OS or actual serial operation can execute.
"""
import argparse,hashlib,json,struct
from pathlib import Path
from extract_dfm import extract
from unicorn import Uc,UC_ARCH_X86,UC_MODE_32,UC_HOOK_CODE
from unicorn.x86_const import *
from capstone import Cs,CS_ARCH_X86,CS_MODE_32,CS_OP_IMM
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--output',type=Path,required=True);a=p.parse_args()
b=a.exe.read_bytes();sha=hashlib.sha256(b).hexdigest();assert sha=='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
pe=struct.unpack_from('<I',b,60)[0];opt=struct.unpack_from('<H',b,pe+20)[0]
sections=[struct.unpack_from('<4I',b,pe+24+opt+i*40+8)for i in range(struct.unpack_from('<H',b,pe+6)[0])]
def walk(node):
 yield node
 for child in node.get('children',[]):yield from walk(child)
form=next(f for f in extract(a.exe)['forms']if f['class']=='TFormConfig')

u=Uc(UC_ARCH_X86,UC_MODE_32)
for start,size in [(0,4096),(0x400000,0x1200000),(0x3000000,0x100000),(0x4000000,0x100000)]:u.mem_map(start,size)
for _,v,n,r in sections:u.mem_write(0x400000+v,b[r:r+n])
obj=0x3000000;sp=0x4080000;stop=0x300f000;tramp=0x300e000
md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True;cache={};writes=[];stopped=False
pure={0x500058,0x4ffd10,0x503390,0x501cdc,0x502534,0x4fbfe4,0x5052f0,0x5052a4,0x4f65c0,0x4f6454,0xad711c,0x507eac,0x500f08,0x507b4c,0x500cb0,0x507978}
def w(addr,v):u.mem_write(addr,struct.pack('<I',v&0xffffffff))
def hook(u,addr,size,_):
 global stopped
 if addr==stop:stopped=True;u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic!='call':return
 if addr in [0x45b8da,0x45b987,0x48a3b8,0x48a4f6]:
  u.reg_write(UC_X86_REG_EAX,selection);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if addr==0x45b96b:reverted.append(u.reg_read(UC_X86_REG_EDX));u.reg_write(UC_X86_REG_EIP,addr+size);return
 if addr in [0x43bca0,0x43bcfa,0x43bd54,0x43bdae,0x43be05,0x43be18]:
  displayed.append(u.reg_read(UC_X86_REG_EDX));u.reg_write(UC_X86_REG_EIP,addr+size);return
 if ins.operands[0].type!=CS_OP_IMM:
  if ins.op_str=='dword ptr [0xb5d24c]':u.reg_write(UC_X86_REG_EAX,0)
  elif ins.op_str=='dword ptr [0xb5d248]':u.reg_write(UC_X86_REG_EAX,0)
  elif ins.op_str=='dword ptr [0xb5d2ac]':
   esp=u.reg_read(UC_X86_REG_ESP);lookups.append(list(struct.unpack('<6I',u.mem_read(esp,24))));u.reg_write(UC_X86_REG_EAX,259)
  elif addr==0x45bc83 or addr==0x48a4e1:pass
  else:raise AssertionError((hex(addr),ins.op_str))
  u.reg_write(UC_X86_REG_EIP,addr+size);return
 target=ins.operands[0].imm
 if target==0x50c138:
  esp=u.reg_read(UC_X86_REG_ESP);args=list(struct.unpack('<7I',u.mem_read(esp,28)))
  assert args[0]==obj and args[1]==9 and args[5]==0
  loads.append(dict(mode=args[1],mask=args[4],resource=args[3],parameters=list(struct.unpack('<3I',u.mem_read(args[6],12))),flags=list(struct.unpack('<4I',u.mem_read(obj+0x235c,16)))))
 elif target==0x55086c:
  assert u.reg_read(UC_X86_REG_EDX)&255==148;u.reg_write(UC_X86_REG_EAX,1)
 elif target==0x4046e8:u.reg_write(UC_X86_REG_EAX,0)
 elif target==0xae1edd:u.reg_write(UC_X86_REG_EAX,reply)
 elif target==0x758824:u.reg_write(UC_X86_REG_EAX,int(read_only))
 elif target==0x4fd5ac:finalizations.append(True)
 elif target in [0xadc010,0x732244,0xae1438,0x85d4a4,0x7dfb80,0xb48ec8,0x4484e8,0x44935c,0x449c04,0x44a550,0x44a714,0x44ab68,0x451750,0x45bca4,0x56eaa4]:pass
 elif target in pure:return
 else:

  assert target in [0x550a1c,0x550b1c,0x550a9c],(hex(addr),hex(target))
  esp=u.reg_read(UC_X86_REG_ESP);flags=u.reg_read(UC_X86_REG_EDX)
  value=(list(struct.unpack('<2I',u.mem_read(u.reg_read(UC_X86_REG_ECX),8))) if target==0x550a9c else u.reg_read(UC_X86_REG_ECX)if target==0x550a1c else struct.unpack('<I',u.mem_read(esp,4))[0])
  writes.append({'record':flags&255,'width':2 if flags&512 else 1,'value':value,**({'index':u.reg_read(UC_X86_REG_ECX)}if target==0x550b1c else{})})
  if target==0x550b1c:u.reg_write(UC_X86_REG_ESP,esp+4)
  u.reg_write(UC_X86_REG_EAX,1)
 u.reg_write(UC_X86_REG_EIP,addr+size)
u.hook_add(UC_HOOK_CODE,hook)
u.reg_write(UC_X86_REG_FPCW,0x1272)
u.mem_write(obj+0x3d2,b'\1');u.mem_write(obj+0x20d4,bytes.fromhex('0038340b'));w(obj+0x2358,2560);w(obj+0x235c,0x2480);w(obj+0x2360,0x89)
for i in range(256):w(0xc2fccc+4*i,i)


form_addr=obj+0x10000;widget=obj+0x12000;key=obj+0x14000
w(form_addr+0x448,widget);w(form_addr+0x1174,99);w(form_addr+0x3f4,widget);w(form_addr+0x3e0,widget);w(obj+0x8c8,12);w(obj+0x22b8,42)
for address in [0xc2ee28,0xc2eee8,0xc2eeec]:w(address,obj+0x13000)
w(obj+0x13000,obj);u.mem_write(key,b'\r\0')
loads=[];lookups=[];finalizations=[];displayed=[];reverted=[];reply=6;selection=0;read_only=False
def r(addr):return struct.unpack('<I',u.mem_read(addr,4))[0]
def run(entry,eax=0,edx=0,ecx=0,ebx=0,end=stop):
 global stopped
 stopped=False;w(sp,stop)
 for reg,value in [(UC_X86_REG_ESP,sp),(UC_X86_REG_EAX,eax),(UC_X86_REG_EDX,edx),(UC_X86_REG_ECX,ecx),(UC_X86_REG_EBX,ebx)]:u.reg_write(reg,value)
 u.emu_start(entry,end,count=200000);assert u.reg_read(UC_X86_REG_EIP)==end,(hex(u.reg_read(UC_X86_REG_EIP)),hex(end))
# Resolve the three native bool fields before constructing the strategy matrix.
masks={};locations={}
for name,setter,getter,enum,offset in [('full_group',0x500058,0x4ffd10,18,0x2360),('sequential_mj',0x500058,0x4ffd10,24,0x2360),('group_mj',0x500f08,0x500cb0,22,0x2364),('turbo',0x500058,0x4ffd10,16,0x2360)]:
 for off in [0x235c,0x2360,0x2364,0x2368]:w(obj+off,0)
 run(setter,eax=obj,edx=enum,ecx=1);active=[o for o in [0x235c,0x2360,0x2364,0x2368]if r(obj+o)];assert len(active)==1,(name,active);offset=active[0];mask=r(obj+offset);assert mask and mask&(mask-1)==0;locations[name]=offset
 run(getter,eax=obj,edx=enum);assert u.reg_read(UC_X86_REG_EAX)==1
 masks[name]=mask
print('native flags',masks,{k:hex(v)for k,v in locations.items()})
cases=[]
for flag2 in [1,137,0xffff]:
 for flag3 in [0,0xa5a5]:
  for selection in range(5):
   for reply in [6,7]:
    for off,val in [(0x235c,0x2480),(0x2360,flag2),(0x2364,flag3),(0x2368,0xabcd),(0x1418,128)]:w(obj+off,val)
    writes.clear();loads.clear();lookups.clear();finalizations.clear();reverted.clear()
    run(0x45b89c,eax=form_addr,ecx=key)
    flags=[r(obj+off)for off in [0x235c,0x2360,0x2364,0x2368]]
    if reply==7:assert not writes and not loads and reverted==[99]
    else:
     want1=0x2480|(masks['full_group']if selection in [2,4]else 0)
     want2=(flag2&~masks['sequential_mj'])|(masks['sequential_mj']if selection==1 else 0)
     want4=(0xabcd&~masks['group_mj'])|(masks['group_mj']if selection in [3,4]else 0)
     assert flags==[want1,want2,flag3,want4],(selection,flags)
     assert len(loads)==1 and loads[0]['mask']==2
     assert len(lookups)==1
     assert len([x for x in writes if x['record']==55])==(12 if selection in [2,4]else 0)
     assert len(finalizations)==(1 if selection in [2,4]else 0)
    cases.append(dict(before=[flag2,flag3],selection=selection,reply=reply,after=flags,loads=list(loads),lookups=list(lookups),writes=list(writes),finalizations=len(finalizations)))
guards=[]
for keycode,previous,read_only in [(27,99,False),(13,0,False),(13,99,True)]:
 selection=0;reply=6;w(form_addr+0x1174,previous);u.mem_write(key,struct.pack('<H',keycode));writes.clear();loads.clear()
 run(0x45b89c,eax=form_addr,ecx=key);assert not writes and not loads
 guards.append([keycode,previous,read_only])
read_only=False
read_cases=[]
for combo in range(8):
 w(obj+0x235c,0x2480|(masks['full_group']if combo&1 else 0));w(obj+0x2360,137|(masks['sequential_mj']if combo&2 else 0));w(obj+0x2368,masks['group_mj']if combo&4 else 0)
 displayed.clear();run(0x43bc54,ebx=form_addr,end=0x43be1e);assert len(displayed)==1
 read_cases.append([combo,displayed[0]if displayed[0]<0x80000000 else -1])
turbo=[]
for selection in [0,1]:
 for reply in [6,7]:
  w(obj+0x2360,137);w(obj+0x2364,0xa5a5);writes.clear();loads.clear();lookups.clear();finalizations.clear()
  run(0x48a328,eax=form_addr,edx=widget)
  assert r(obj+0x2360)==(137|masks['turbo']if reply==6 and selection else 137)
  assert len(loads)==(1 if reply==6 else 0)
  if loads:assert loads[0]['mask']==128
  turbo.append(dict(enabled=bool(selection),reply=reply,flag2=r(obj+0x2360),loads=list(loads),writes=list(writes)))
def code(start,end):
 for _,v,n,r0 in sections:
  if 0x400000+v<=start<end<=0x400000+v+n:return b[r0+start-0x400000-v:r0+end-0x400000-v]
 raise ValueError(hex(start))
report=dict(exe_sha256=sha,scope='Complete strategy/turbo handlers and strategy display branch. Synthetic UI/dialog/resource lookup boundaries, every serial call intercepted. Native flag getters/setters and dependent petrol-axis reset execute. Configuration mode9 and finalisation are recorded boundaries, not executed: this does not prove complete presets or write readiness.',guards=guards,masks=masks,locations={k:hex(v)for k,v in locations.items()},cases=cases,read_cases=read_cases,turbo=turbo,routines={name:dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(code(start,end)).hexdigest())for name,(start,end)in {'strategy':(0x45b89c,0x45bca3),'turbo':(0x48a328,0x48a524),'display':(0x43bc54,0x43be1e),'axis_setter':(0x501cdc,0x501da4)}.items()})
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print('Verified',len(cases),'strategy routes,',len(read_cases),'read combinations and',len(turbo),'turbo routes; masks',masks)
