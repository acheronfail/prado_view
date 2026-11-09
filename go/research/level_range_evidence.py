#!/usr/bin/env python3
"""Verify level endpoint capture, guards and FIND calculation.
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
for start,size in [(0,0x1000),(0x400000,0x1200000),(0x3000000,0x100000),(0x4000000,0x100000)]:u.mem_map(start,size)
for _,v,n,r in sections:u.mem_write(0x400000+v,b[r:r+n])
obj=0x3000000;sp=0x4080000;stop=0x300f000;tramp=0x300e000
md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True;cache={};writes=[];stopped=False;boundary=stop;selected=[];display_values={}
pure={0x450d54,0x5c5190,0x8d2464,0x8c8ddc,0xad6dbc,0x8c9c88,0x8c7e64,0xad6eac,0xad70e4,0x5038dc,0x503984,0x503958,0x50760c,0x5070d8,0x50790c,0x453868,0x507810,0x4fbfe4,0x5052f0,0x5052a4,0x4f65c0,0x4f6454,0xad711c,0x507eac,0x500f08,0x507b4c,0x500cb0,0x507978,0x500058,0x4ffd10,0x50a990,0x50905c,0x509760,0x507108}
def w(addr,v):u.mem_write(addr,struct.pack('<I',v&0xffffffff))
def hook(u,addr,size,_):
 global stopped
 if addr in [stop,boundary]:stopped=True;u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic!='call':return
 if addr in [0x47b78a,0x47b8ee]:u.reg_write(UC_X86_REG_EAX,int(connected));u.reg_write(UC_X86_REG_EIP,addr+size);return
 if addr in [0x45c6d3,0x45c706,0x45c718,0x45c756,0x45c78a,0x45c79c]:
  assert u.reg_read(UC_X86_REG_EDX)&255==1;selected.append(u.reg_read(UC_X86_REG_EAX));u.reg_write(UC_X86_REG_EIP,addr+size);return
 if addr in [0x479a4d,0x479a6e,0x479c84,0x479c4f]:u.reg_write(UC_X86_REG_EAX,int(enabled));u.reg_write(UC_X86_REG_EIP,addr+size);return
 if addr==0x479c64:
  assert u.reg_read(UC_X86_REG_EDX)==int(not enabled);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if addr in [0x4538ab,0x4538c9,0x4538e7,0x453905,0x453923,0x453941]:u.reg_write(UC_X86_REG_EIP,addr+size);return
 assert ins.operands[0].type==CS_OP_IMM,(hex(addr),ins.op_str)
 target=ins.operands[0].imm
 if target==0x8c1a78:display_values[u.reg_read(UC_X86_REG_EAX)]=u.reg_read(UC_X86_REG_EDX);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target in [0x5a4c74,0x732298]:u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target==0xae11b4:
  esp=u.reg_read(UC_X86_REG_ESP);out=r(esp);w(out,r(esp+4));u.reg_write(UC_X86_REG_EAX,out);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target==0x4046e8:
  # Resource lookup returns null text; caller owns both pushed stack slots.
  u.reg_write(UC_X86_REG_EAX,0);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target==0x732244:u.reg_write(UC_X86_REG_EAX,0);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target==0xae1edd:u.reg_write(UC_X86_REG_EAX,reply);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target==0xae1438:u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target==0x4fd5ac:finalisations.append(True);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target==0x8c1a5c:u.reg_write(UC_X86_REG_EAX,display_values[u.reg_read(UC_X86_REG_EAX)]);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target==0x56eaa4:u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target in [0x732148,0x8c2714]:visibility[u.reg_read(UC_X86_REG_EAX)]=bool(u.reg_read(UC_X86_REG_EDX)&255);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target in [0xadc010,0x8dacf4]:u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target in pure or target==0x507e88:return
 assert target in [0x550a1c,0x550b1c,0x550a9c],(hex(addr),hex(target))
 esp=u.reg_read(UC_X86_REG_ESP);flags=u.reg_read(UC_X86_REG_EDX)
 value=(list(struct.unpack('<2I',u.mem_read(u.reg_read(UC_X86_REG_ECX),8))) if target==0x550a9c else u.reg_read(UC_X86_REG_ECX)if target==0x550a1c else struct.unpack('<I',u.mem_read(esp,4))[0])
 writes.append({'record':flags&255,'width':2 if flags&512 else 1,'value':value,**({'index':u.reg_read(UC_X86_REG_ECX)}if target==0x550b1c else {})})
 if target==0x550b1c:u.reg_write(UC_X86_REG_ESP,esp+4)
 u.reg_write(UC_X86_REG_EAX,1);u.reg_write(UC_X86_REG_EIP,addr+size)
u.hook_add(UC_HOOK_CODE,hook)
u.reg_write(UC_X86_REG_FPCW,0x1272)
u.mem_write(obj+0x3d2,b'\1');u.mem_write(obj+0x20d4,bytes.fromhex('0038340b'));w(obj+0x2358,2560);w(obj+0x235c,0x2480);w(obj+0x2360,0x89)
for i in range(256):w(0xc2fccc+4*i,i)


w(0xc30608,obj);w(0xc2ee28,obj+0x13000);w(obj+0x13000,obj)
form_addr=obj+0x10000;widget=obj+0x11000;visibility={}
for off in [0xb74,0xb78,0xb7c,0xb80,0x8bc,0x8c0,0xbf4,0x1134,0x1124,0x1130,0x1128,0x112c,0xbd4,0xdbc,0x1074,0x1078,0x1088,0x1080,0x1084,0x107c]:w(form_addr+off,widget+off)
def r(addr):return struct.unpack('<I',u.mem_read(addr,4))[0]
def run(entry,args=b'',eax=0,edx=0,ecx=0,end=stop,ebx=0):
 global stopped,boundary
 boundary=end;stopped=False;writes.clear();w(sp,stop);u.mem_write(sp+4,args)
 for reg,value in [(UC_X86_REG_ESP,sp),(UC_X86_REG_EAX,eax),(UC_X86_REG_EDX,edx),(UC_X86_REG_ECX,ecx),(UC_X86_REG_EBX,ebx)]:u.reg_write(reg,value)
 u.emu_start(entry,stop+1,count=100000);assert stopped
reply=6;finalisations=[];connected=True
for off in [0xb6c,0xb70]:w(form_addr+off,widget+off)
packet=obj+0x18000;w(obj+0x9c,packet);w(packet+0x5c,65535);w(packet+0x60,2);w(packet+0x7c,0)
w(0xc2fccc+18*4,530)
captures=[];capture_shapes={}
for connected in [False,True]:
 for status in [0,16]:
  for rpm in [0,900]:
   for sample in [0,1,127,255]:
    for baseline in [0,0x12ab,65535]:
     for name,entry in [('empty',0x47b764),('full',0x47b8c8)]:
      w(form_addr+0x17f8,status);w(form_addr+0x14cc,sample);w(packet+0x158,rpm);w(obj+0x25ec,baseline);w(obj+0x1418,128)
      run(entry,eax=form_addr)
      accepted=connected and not status&16 and rpm!=0
      expected=((baseline&0xff00)|sample)if name=='empty'else((baseline&255)|(sample<<8))
      assert r(obj+0x25ec)==(expected if accepted else baseline)
      assert [v for v in writes if v['record']!=53]==([dict(record=18,width=2,value=expected)]if accepted else[])
      if accepted:capture_shapes.setdefault(name,[dict(record=v['record'],width=v['width'])for v in writes])
      captures.append([name,connected,status,rpm,sample,baseline,accepted,expected if accepted else baseline])
# TAebPacketData.GetInt's ttNone conversion ignores the unused voltage callback.
# Verify the full unsigned-byte domain with the actual GetInt/conversion path.
packet_values=[]
w(packet+0x5c,255);w(packet+0x60,1)
for value in range(256):
 w(packet+0x158,value);run(0x8d2464,eax=packet);actual=u.reg_read(UC_X86_REG_EAX);assert actual==value;packet_values.append(actual)
find=[]
for inverted in [False,True]:
 pairs=[(255,255-span)if inverted else(0,span)for span in range(1,256)]
 pairs += [(220,20),(20,220),(100,100),(255,0),(0,255),(18,13),(13,18),(180,40),(40,180)]
 for empty,full in pairs:
  w(obj+0x5ac,131 if inverted else 4);w(obj+0x25ec,empty|(full<<8));w(obj+0x1418,128);finalisations.clear();display_values.clear()
  for i,n in enumerate([11,22,33,44]):w(obj+0x5b8+i*4,n)
  run(0x47ba2c,eax=form_addr)
  directional=empty>full if inverted else empty<full
  points=[display_values.get(widget+off)for off in [0xb74,0xb78,0xb7c,0xb80]]if directional else[]
  accepted=directional and all((a>b if inverted else a<b)for a,b in zip(points,points[1:]))
  raw=[255-n if inverted else n for n in points]if accepted else[]
  expected=[dict(record=37,width=1,value=n,index=i)for i,n in enumerate(raw)]
  if directional:expected.append(dict(record=18,width=2,value=0))
  assert [v for v in writes if v['record']!=53]==expected,(inverted,empty,full,points,writes)
  assert bool(finalisations)==accepted
  assert r(obj+0x25ec)==(0 if directional else empty|(full<<8))
  find.append([inverted,empty,full,points,accepted,directional])
def code(start,end):
 for _,v,n,r0 in sections:
  if 0x400000+v<=start<end<=0x400000+v+n:return b[r0+start-0x400000-v:r0+end-0x400000-v]
 raise ValueError(hex(start))
constants=list(struct.unpack('<5f',code(0x47bdfc,0x47be10)));assert constants==[5.,4.,3.,2.,1.]

components={c['name']:c for f in extract(a.exe)['forms']for c in walk(f)}
assert components['Livello']['properties']['Offset']==13 and components['Livello']['properties']['DataMask']==255
assert components['FlagStatus1']['properties']['Offset']==11 and components['Giri']['properties']['DataLength']==2
for name,offset in [('Giri',0x9c),('FlagStatus1',0x164),('Livello',0x168)]:
 needle=bytes([len(name)])+name.encode();matches=[];start=0
 while (position:=b.find(needle,start))>=0:
  start=position+1
  if position>=6 and struct.unpack_from('<IH',b,position-6)==(offset,3):matches.append(position)
 assert len(matches)==1,(name,matches)
report=dict(exe_sha256=sha,scope='Complete native MIN/MAX handlers with native18 getter/setter and synthetic transport/main cache; complete FIND through native Confirm, threshold setters and18 clear. Transport/UI/formatting/dialog calls intercepted; finalisation4fd5ac recorded boundary. Native packet GetInt with metadata ttNone verified over byte domain. No application/OS/serial executes.',capture_write_shapes=capture_shapes,capture_columns=['operation','connected','status','rpm','sample','before18','accepted','after18'],captures=captures,packet_get_int=packet_values,find_columns=['inverted','empty','full','displayed_thresholds','thresholds_written','references_cleared'],find=find,constants=constants,packet_metadata=dict(rpm=dict(field_offset=156,packet_offset=0,width=2),status=dict(field_offset=356,packet_offset=11,width=1),level=dict(field_offset=360,packet_offset=13,width=1)),reference_record=18,reference_file_bound=False,routines={name:dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(code(start,end)).hexdigest())for name,(start,end)in {'empty':(0x47b764,0x47b8c5),'full':(0x47b8c8,0x47ba2c),'find':(0x47ba2c,0x47bdfa),'packet_get_int':(0x8d2464,0x8d2488),'packet_cache_binding':(0x44ae7b,0x44ae90),'level_cache_binding':(0x44afcb,0x44afe0),'reference_read':(0x51452c,0x514552),'reference_write':(0x51462c,0x514656)}.items()})
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print('Verified',len(captures),'endpoint capture cases,256 packet values and',len(find),'native FIND cases')
