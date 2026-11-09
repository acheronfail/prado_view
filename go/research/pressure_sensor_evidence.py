#!/usr/bin/env python3
"""Trace pressure/MAP selector handlers on isolated synthetic state.
Real calibration/flag setters run; UI, reducer migration and finalisation are
explicit boundaries. Every serial operation is intercepted, never sent.
"""
import argparse, hashlib, json, struct
from pathlib import Path
from unicorn import Uc, UC_ARCH_X86, UC_MODE_32, UC_HOOK_CODE
from unicorn.x86_const import *
from capstone import Cs, CS_ARCH_X86, CS_MODE_32, CS_OP_IMM
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--output',type=Path,required=True);a=p.parse_args()
b=a.exe.read_bytes();sha=hashlib.sha256(b).hexdigest();assert sha=='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
pe=struct.unpack_from('<I',b,60)[0];opt=struct.unpack_from('<H',b,pe+20)[0];sections=[struct.unpack_from('<4I',b,pe+24+opt+i*40+8)for i in range(struct.unpack_from('<H',b,pe+6)[0])]
def code(start,end):
 for _,v,n,r in sections:
  if 0x400000+v<=start<end<=0x400000+v+n:return b[r+start-0x400000-v:r+end-0x400000-v]
 raise ValueError(hex(start))
u=Uc(UC_ARCH_X86,UC_MODE_32)
for start,size in [(0,4096),(0x400000,0x1200000),(0x3000000,0x100000),(0x4000000,0x100000)]:u.mem_map(start,size)
for _,v,n,r0 in sections:u.mem_write(0x400000+v,b[r0:r0+n])
obj=0x3000000;form=obj+0x10000;widget=obj+0x15000;items=obj+0x16000;key=obj+0x17000;scratch=obj+0x18000;sp=0x4080000;stop=obj+0x19000
w=lambda addr,n:u.mem_write(addr,struct.pack('<I',n&0xffffffff))
r=lambda addr:struct.unpack('<I',u.mem_read(addr,4))[0]
w(0xc2ee28,obj+0x14000);w(obj+0x14000,obj);w(0xc30608,obj);w(form+0xbb0,widget);w(widget+0x2e4,items)
for slot in [0xbb4,0xba4,0xbbc,0xba0,0xbb8,0xb9c,0xbac,0xbc4,0xba8,0xbc0,0xc24,0xc20]:w(form+slot,widget)
# Synthetic item indices. Names themselves are verified against constructor bytes.
presets=[('AEB013',0x13cc,-108,542,0),('AEB025',0x13c0,35,826,0),('AEB5P5',0x13c4,30,1152,0),('Valtek Type 97',0x13c8,125,750,2),('AEB030',0x13b4,556,2222,0),('SENSATA 7 bar',0x13b8,-937,2875,5),('SENSATA 3 bar',0x13bc,0,1000,5)]
for idx,(_,slot,_,_,_)in enumerate(presets):w(form+slot,idx)
for address,name in [(0xb5fa24,'AEB030'),(0xb5fa2b,'SENSATA 7 bar'),(0xb5fa39,'SENSATA 3 bar'),(0xb5fa47,'AEB025'),(0xb5fa4e,'Valtek Type 97'),(0xb5fa5d,'AEB013'),(0xb5fa64,'Custom'),(0xb5fa6b,'AEB5P5')]:assert code(address,address+32).split(b'\0')[0].decode()==name
for i in range(256):w(0xc2fccc+4*i,i)
w(0xc2feac,120);u.mem_write(obj+0x3d2,b'\1');u.mem_write(obj+0x20d4,bytes.fromhex('0038340b'));w(obj+0x2358,2560)
md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True;cache={};writes=[];reducers=[];finals=[];ui=[];selection=0;readonly=False;custom=False;stopped=False;boundary=stop;dropdown=[]
pure={0x503844,0x503860,0x500058,0x4fbfe4,0x5052f0,0x5052a4}
string={0x41208c,0x432af4,0x432ab8,0x431ec8,0x431f54,0x432b30}
ui_calls={0xadc010,0x404718,0x732148,0x8c2714,0x8c1a78,0x8becc8}
def hook(u,addr,size,_):
 global stopped
 if addr==boundary:stopped=True;u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic!='call':return
 esp=u.reg_read(UC_X86_REG_ESP);eax=u.reg_read(UC_X86_REG_EAX);edx=u.reg_read(UC_X86_REG_EDX);ecx=u.reg_read(UC_X86_REG_ECX)
 if ins.operands[0].type!=CS_OP_IMM:
  if ins.op_str=='dword ptr [0xb5d240]'or ins.op_str=='dword ptr [0xb5d24c]':u.reg_write(UC_X86_REG_EAX,0)
  elif ins.op_str.endswith('+ 0x14c]'):dropdown.clear()
  elif ins.op_str.endswith('+ 0x3c]'):dropdown.append(edx)
  elif ins.op_str.endswith('+ 0x140]'):u.reg_write(UC_X86_REG_EAX,selection)
  elif addr==0x4712ce:u.reg_write(UC_X86_REG_EAX,8)
  elif ins.op_str.endswith('+ 0x58]'):u.reg_write(UC_X86_REG_EAX,edx)
  elif ins.op_str.endswith('+ 0x60]'):u.reg_write(UC_X86_REG_EAX,edx)
  else:
   assert addr in [0x471958,0x471997,0x471ad2,0x471b02,0x471b0c,0x471c52],(hex(addr),ins.op_str)
  u.reg_write(UC_X86_REG_EIP,addr+size);return
 target=ins.operands[0].imm
 if target in pure:return
 if target==0x758824:u.reg_write(UC_X86_REG_EAX,int(readonly))
 elif target in string:u.reg_write(UC_X86_REG_EAX,scratch)
 elif target==0x4328a0:u.reg_write(UC_X86_REG_EAX,int(custom))
 elif target in ui_calls:ui.append(hex(addr))
 elif target==0x503b50:reducers.append(r(esp+4))
 elif target in [0x503b3c,0x503d54]:u.reg_write(UC_X86_REG_EAX,0)
 elif target==0x4fd5ac:finals.append(True)
 else:
  assert target in [0x550a9c,0x550b1c],(hex(addr),hex(target))
  if target==0x550b1c:
   values=[r(esp)];index=ecx;u.reg_write(UC_X86_REG_ESP,esp+4)
  else:values=list(struct.unpack('<'+'I'*((edx>>12)&15),u.mem_read(ecx,4*((edx>>12)&15))));index=None
  writes.append(dict(record=edx&255,index=index,values=values));u.reg_write(UC_X86_REG_EAX,1)
 u.reg_write(UC_X86_REG_EIP,addr+size)
u.hook_add(UC_HOOK_CODE,hook)
def run(entry,keycode=13,end=stop):
 global stopped,boundary
 boundary=end
 writes.clear();reducers.clear();finals.clear();ui.clear();stopped=False;w(sp,stop);u.mem_write(key,struct.pack('<H',keycode))
 for reg,v in [(UC_X86_REG_ESP,sp),(UC_X86_REG_EAX,form),(UC_X86_REG_ECX,key),(UC_X86_REG_EBX,form),(UC_X86_REG_EBP,sp-0x1000)]:u.reg_write(reg,v)
 u.emu_start(entry,0xffffffff,count=200000);assert stopped,hex(u.reg_read(UC_X86_REG_EIP))
def signed(n):return n-0x100000000 if n>=0x80000000 else n
cases=[]
for f1 in [9344,1152,1168,9344|0x1800]:
 for f2 in [129,137]:
  for selection in range(8):
   for custom in [False,True]:
    initial=[101,501,123,567,111,999]
    for i,n in enumerate(initial):w(obj+0x1e6c+4*i,n)
    w(obj+0x235c,f1);w(obj+0x2360,f2);w(obj+0x1418,128);run(0x471274)
    values=[signed(r(obj+0x1e6c+4*i))for i in range(6)]
    if selection<7:
     name,_,offset,slope,reducer=presets[selection]
     assert values==initial[:2]+[100,500,offset,slope],(selection,values)
     expected=(f1&~0x2010)|(0x10 if selection==0 else 0x2000)
     assert r(obj+0x235c)==expected and reducers==[reducer]
    else:
     name='Custom';assert values==initial[:2]+[100,500]+initial[4:];assert r(obj+0x235c)==f1 and not reducers
    assert r(obj+0x2360)==f2 and len(finals)==1
    assert all(x['record']in [120,3,53]for x in writes)
    cases.append(dict(name=name,custom_input_enabled=custom,before_flags=[f1,f2],after_flags=[r(obj+0x235c),r(obj+0x2360)],before=initial,after=values,reducer_boundaries=list(reducers),writes=list(writes)))
guards=[]
for entry in [0x471274,0x471b30]:
 for keycode,readonly in [(27,False),(13,True)]:
  run(entry,keycode);assert not writes and not reducers and not finals;guards.append([hex(entry),keycode,readonly])
readonly=False
map_cases=[]
for selection in [0,1,2]:
 for i,n in enumerate([101,501,123,567,111,999]):w(obj+0x1e6c+4*i,n)
 run(0x471b30);after=[signed(r(obj+0x1e6c+4*i))for i in range(6)]
 assert after==[101,501,100 if selection==0 else 123,500 if selection==0 else 567,111,999]
 assert not reducers and len(finals)==1
 map_cases.append(dict(selection=selection,after=after,writes=list(writes)))
# Installed personalisation was independently executed against the hash-checked
# DLL; its GetPersData results are false and subclient code is zero.
installed=json.loads((Path(__file__).parent/'level_sensor_choices_evidence.json').read_bytes())
assert installed['exe_sha256']==sha and installed['dll_sha256']=='eb7d1200b034f555bbd8e9c3b14d275e20e7d4847b32bfad25efbe806da2ad1e'
assert installed['installed_personalisation']['subclient_code']==0 and all(not x['result']for x in installed['installed_personalisation']['get_pers_data_results'])
w(form+0x13d0,7);dropdown_cases=[]
for custom in [False,True]:
 run(0x45216d,end=0x4523d7);assert dropdown==[0,1,2]+([7]if custom else[]),dropdown
 dropdown_cases.append(dict(custom_enabled=custom,codes=list(dropdown)))
report=dict(exe_sha256=sha,scope=__doc__,installed_dropdown=dropdown_cases,personalisation_evidence_sha256=hashlib.sha256((Path(__file__).parent/'level_sensor_choices_evidence.json').read_bytes()).hexdigest(),presets=[dict(name=n,offset=o,slope=s,reducer=r)for n,_,o,s,r in presets],cases=cases,map_cases=map_cases,guards=guards,routines={n:dict(start=hex(x),end=hex(y),sha256=hashlib.sha256(code(x,y)).hexdigest())for n,x,y in [('pressure',0x471274,0x471b2e),('map',0x471b30,0x471c69),('calibration',0x503844,0x5038c0),('labels',0x43b990,0x43bc0d),('dropdown',0x45216d,0x4523d7)]})
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print('Verified',len(cases),'pressure routes,',len(map_cases),'MAP routes and',len(guards),'guards; reducer migration retained as explicit boundary')
