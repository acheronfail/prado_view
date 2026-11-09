#!/usr/bin/env python3
"""Extract factory injector facts from the hash-checked Resources.dll.

Executes only three pure resource lookup functions in an isolated x86 emulator.
DLL entrypoint, imports, initializers, GUI and serial calls never execute.
Factory resources are decoded only into the requested output directory, not the
repository. The JSON contains interoperability constants, not vehicle settings.
Requires the existing isolated Unicorn/Capstone research environment.
"""
import argparse, hashlib, json, struct
from pathlib import Path
from unicorn import Uc, UC_ARCH_X86, UC_MODE_32, UC_HOOK_CODE
from unicorn.x86_const import *
from capstone import Cs, CS_ARCH_X86, CS_MODE_32
p=argparse.ArgumentParser(description=__doc__);p.add_argument('dll',type=Path);p.add_argument('--output',type=Path,required=True);p.add_argument('--resources-dir',type=Path,required=True);a=p.parse_args()
if a.output.exists():p.error('output already exists')
b=a.dll.read_bytes();digest=hashlib.sha256(b).hexdigest()
assert digest=='eb7d1200b034f555bbd8e9c3b14d275e20e7d4847b32bfad25efbe806da2ad1e'
pe=struct.unpack_from('<I',b,60)[0];o=pe+24;s=o+struct.unpack_from('<H',b,pe+20)[0]
sections=[struct.unpack_from('<4I',b,s+i*40+8)for i in range(struct.unpack_from('<H',b,pe+6)[0])]
def offset(address):
 for _,v,n,r in sections:
  if 0x400000+v<=address<0x400000+v+n:return r+address-0x400000-v
 raise ValueError(hex(address))
def zstring(data,at):return data[at:data.index(0,at)].decode('cp1252')
u=Uc(UC_ARCH_X86,UC_MODE_32);u.mem_map(0x400000,(max(v+n for _,v,n,_ in sections)+4095)&~4095);u.mem_map(0x3000000,0x10000)
for _,v,n,r in sections:u.mem_write(0x400000+v,b[r:r+n])
md=Cs(CS_ARCH_X86,CS_MODE_32)
def guard(u,address,size,_):
 if not (0x4020cc<=address<0x402234 or 0x402234<=address<0x40257c or 0x402b44<=address<0x402bcc):raise RuntimeError('unapproved code '+hex(address))
 ins=next(md.disasm(bytes(u.mem_read(address,size)),address))
 if ins.mnemonic=='call':raise RuntimeError('resource lookup attempted call')
u.hook_add(UC_HOOK_CODE,guard)
def call(start,args):
 sp=0x3008000;u.mem_write(sp,struct.pack('<'+str(len(args)+1)+'I',0x3001000,*args));u.reg_write(UC_X86_REG_ESP,sp)
 u.emu_start(start,0x3001000,count=10000)
 if u.reg_read(UC_X86_REG_EIP)!=0x3001000:raise RuntimeError('lookup instruction limit')
 return u.reg_read(UC_X86_REG_EAX)
def name(code):
 ptr=call(0x402234,[code]);data=bytes(u.mem_read(ptr,128));return zstring(data,0)
brand=zstring(b,offset(0x5071be));choices=[]
for index in range(30):
 code=call(0x4020cc,[0x5071be,index])&255
 if code==255:break
 choices.append({'code':code,'name':name(code)})
assert call(0x4020cc,[0x5071be,30])&255==255
params=[]
for index in range(75):
 row=list(struct.unpack_from('<12i',b,offset(0x5073d8)+index*48));params.append({'code':row[0],'name':name(row[0]),'parameters':row[1:]})
a.resources_dir.mkdir(parents=True,exist_ok=True)
base=offset(0x400000+struct.unpack_from('<I',b,o+112)[0]);resources=[]
source=b[offset(0x50717e):offset(0x50717e)+17];key=[source[0]]
for c in source[1:]:
 v=(c+key[-1])&255
 if v==0:break
 key.append(v)
def decode(data):
 assert data.startswith(b'ENCRYPTED_MLTP_FILE\r\n');data=data[21:];i=0;normal=True;hist=[0,0,0];counter=0;out=bytearray()
 def read():
  nonlocal i
  v=data[i]^((key[i%len(key)]<<(i%5))&255);i+=1;return v
 while i<len(data):
  v=read()
  if not normal:v^=hist[2]^counter;counter=(counter-1)&255
  out.append(v)
  if hist==[80,114,116]and v==48 and normal:normal=False
  if hist[2]==13 and v==10 and not normal:normal=True;hist[2]=read();v=read()
  hist=[hist[1],hist[2],v]
 return bytes(out)
def walk(at,path):
 nn,ni=struct.unpack_from('<2H',b,base+at+12)
 for i in range(nn+ni):
  ident,target=struct.unpack_from('<2I',b,base+at+16+i*8)
  if ident&0x80000000:
   pos=base+(ident&0x7fffffff);n=struct.unpack_from('<H',b,pos)[0];ident=b[pos+2:pos+2+n*2].decode('utf-16le')
  if target&0x80000000:walk(target&0x7fffffff,path+[ident])
  elif path[0]==256:
   r,n,_,_=struct.unpack_from('<4I',b,base+target);raw=b[offset(0x400000+r):offset(0x400000+r)+n];
   if not raw.startswith(b'ENCRYPTED_MLTP_FILE\r\n'):continue
   plain=decode(raw)
   dest=a.resources_dir/('resource-'+str(path[1])+'.ini')
   with dest.open('xb')as f:f.write(plain)
   resources.append({'id':path[1],'language':ident,'bytes':n,'sha256':hashlib.sha256(raw).hexdigest(),'decoded_sha256':hashlib.sha256(plain).hexdigest()})
walk(0,[])
selection={}
for c in choices:
 selection[str(c['code'])]={'lpg':call(0x402b44,[0x38,0,0,c['code'],0,0]),'cng':call(0x402b44,[0x38,1,0,c['code'],0,0])}
report={'dll_sha256':digest,'brand':brand,'lookup_scope':'pure lookups only; not preset application or vehicle validation','native_functions':{'choices':'0x4020cc','names':'0x402234','resource':'0x402b44','parameter_table':'0x5073d8'},'choices':choices,'resource_selection_model_0x38':selection,'parameters':params,'resources':resources,'application':'AEB handler 45e314 sets software type, calls native configuration mode9 with mask0x40 and custom injection parameters, then applies the GetInjParam block and additional dependent settings. Lookup extraction alone is not sufficient to implement the selector.'}
a.output.write_text(json.dumps(report,indent=2,ensure_ascii=False)+'\n');print('Recovered',len(choices),'choices,',len(params),'parameter blocks and',len(resources),'factory resources')
