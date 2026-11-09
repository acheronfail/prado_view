#!/usr/bin/env python3
"""Verify monofuel panel personalization and role routing without real access/login.
Hash-checked isolated native code, synthetic inputs, intercepted serial writes.
No entrypoint, GUI, import, OS or actual serial operation can execute.
"""
import argparse,hashlib,json,struct
from pathlib import Path
from extract_dfm import extract
from unicorn import Uc,UC_ARCH_X86,UC_MODE_32,UC_HOOK_CODE
from unicorn.x86_const import *
from capstone import Cs,CS_ARCH_X86,CS_MODE_32,CS_OP_IMM
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--output',type=Path,required=True);p.add_argument('--dll',type=Path,required=True);a=p.parse_args()
b=a.exe.read_bytes();sha=hashlib.sha256(b).hexdigest();assert sha=='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
pe=struct.unpack_from('<I',b,60)[0];opt=struct.unpack_from('<H',b,pe+20)[0]
sections=[struct.unpack_from('<4I',b,pe+24+opt+i*40+8)for i in range(struct.unpack_from('<H',b,pe+6)[0])]
def walk(node):
 yield node
 for child in node.get('children',[]):yield from walk(child)
form=next(f for f in extract(a.exe)['forms']if f['class']=='TFormConfig')

u=Uc(UC_ARCH_X86,UC_MODE_32)
for start,size in [(0x400000,0x1200000),(0x3000000,0x100000),(0x4000000,0x100000)]:u.mem_map(start,size)
for _,v,n,r in sections:u.mem_write(0x400000+v,b[r:r+n])
obj=0x3000000;sp=0x4080000;stop=0x300f000;tramp=0x300e000
md=Cs(CS_ARCH_X86,CS_MODE_32);md.detail=True;cache={};writes=[];stopped=False;boundary=stop;selected=[];display_values={}
pure={0x453868,0x507810,0x4fbfe4,0x5052f0,0x5052a4,0x4f65c0,0x4f6454,0xad711c,0x507eac,0x500f08,0x507b4c,0x500cb0,0x507978,0x500058,0x4ffd10,0x50a990,0x50905c,0x509760,0x507108}
def w(addr,v):u.mem_write(addr,struct.pack('<I',v&0xffffffff))
def hook(u,addr,size,_):
 global stopped
 if addr in [stop,boundary]:stopped=True;u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic!='call':return
 if addr in [0x45c6d3,0x45c706,0x45c718,0x45c756,0x45c78a,0x45c79c]:
  assert u.reg_read(UC_X86_REG_EDX)&255==1;selected.append(u.reg_read(UC_X86_REG_EAX));u.reg_write(UC_X86_REG_EIP,addr+size);return
 if addr==0x479dcf:u.reg_write(UC_X86_REG_EAX,int(enabled));u.reg_write(UC_X86_REG_EIP,addr+size);return
 if addr in [0x4538ab,0x4538c9,0x4538e7,0x453905,0x453923,0x453941]:u.reg_write(UC_X86_REG_EIP,addr+size);return
 assert ins.operands[0].type==CS_OP_IMM,(hex(addr),ins.op_str)
 target=ins.operands[0].imm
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
old_hook_id=u.hook_add(UC_HOOK_CODE,hook)
u.reg_write(UC_X86_REG_FPCW,0x1272)
u.mem_write(obj+0x3d2,b'\1');u.mem_write(obj+0x20d4,bytes.fromhex('0038340b'));w(obj+0x2358,2560);w(obj+0x235c,0x2480);w(obj+0x2360,0x89)
for i in range(256):w(0xc2fccc+4*i,i)


w(0xc30608,obj);w(0xc2ee28,obj+0x13000);w(obj+0x13000,obj)
form_addr=obj+0x10000;widget=obj+0x11000;visibility={}
for off in [0xbf4,0x1134,0x1124,0x1130,0x1128,0x112c,0xbd4,0xdbc,0x1074,0x1078,0x1088,0x1080,0x1084,0x107c]:w(form_addr+off,widget+off)
def r(addr):return struct.unpack('<I',u.mem_read(addr,4))[0]
def run(entry,args=b'',eax=0,edx=0,ecx=0,end=stop,ebx=0):
 global stopped,boundary
 boundary=end;stopped=False;writes.clear();w(sp,stop);u.mem_write(sp+4,args)
 for reg,value in [(UC_X86_REG_ESP,sp),(UC_X86_REG_EAX,eax),(UC_X86_REG_EDX,edx),(UC_X86_REG_ECX,ecx),(UC_X86_REG_EBX,ebx)]:u.reg_write(reg,value)
 u.emu_start(entry,stop+1,count=100000);assert stopped

# Additional calls are intercepted at explicit UI/string boundaries. Real indexed
# getters/setters and the application-role substring comparison execute natively.
u.hook_del(old_hook_id)
u.mem_map(0,4096)
pure.update([0x50a990,0x50905c,0x432a40,0x432af4,0x4328a0,0xadfd00,0x5885c0])
request=tramp+0x2000;returned=request+16;bridge=tramp+0x3000;scratch=tramp+0x4000
bounds=[];numeric=0.0
controls={n["name"]:n["properties"]for n in walk(form)}
for name,index,lo,hi in [("EditPiccoRiscaldamento",0,0,10000),("EditPeriodoRiscaldamento",1,21,25)]:
 props=controls[name];assert props["DataIndex"]==index and props.get("MinValue",0)==lo and props["MaxValue"]==hi and props["Precision"]==1
for slot in [0xbcc,0xbdc,0xbd8]:w(form_addr+slot,widget+slot)
pure.update([0x432ab8,0x503390])
# Decode the fixed application-role identifiers with the native431d08 recurrence.
# These are internal role tokens, not a captured password or ECU parameter.
def fixed_role(address):
 raw=bytes(u.mem_read(address,8));out=bytearray([raw[0]^207])
 for value in raw[1:]:out.append(value^out[-1])
 return bytes(out)
roles=[fixed_role(x)for x in [0xb5d21c,0xb5d224,0xb5d22c]]
def ansi(address,value):w(address,len(value));u.mem_write(address+4,value+b'\0');return address+4
role_ptrs=[ansi(scratch+64*i,x)for i,x in enumerate(roles)]
w(0xc304d0,role_ptrs[0]);w(0xc304d4,role_ptrs[1]);w(0xc304d8,role_ptrs[2]);w(0xc304dc,0)
def jump(code,next_address):
 code+=b'\xe9'+struct.pack('<i',next_address-(bridge+len(code)+5));u.mem_write(bridge,code);u.ctl_remove_cache(bridge,bridge+len(code));u.reg_write(UC_X86_REG_EIP,bridge)
def parameters_hook(vm,addr,size,_):
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(vm.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic=='call'and ins.operands[0].type==CS_OP_IMM:
  target=ins.operands[0].imm;esp=vm.reg_read(UC_X86_REG_ESP)
  if target==0x431ec8:
   def z(ptr):return b'' if not ptr else bytes(vm.mem_read(ptr,128)).split(b'\0')[0]
   value=z(r(r(esp+4)))+z(r(r(esp+8)));ptr=ansi(scratch+0x500,value);w(r(esp),ptr);vm.reg_write(UC_X86_REG_EAX,r(esp));vm.reg_write(UC_X86_REG_EIP,addr+size);return
  if target==0x732148:
   ptr=vm.reg_read(UC_X86_REG_EAX);visible=bool(vm.reg_read(UC_X86_REG_EDX)&255);visibility[ptr]=visible;vm.mem_write(ptr+0x69,bytes([int(visible)]));vm.reg_write(UC_X86_REG_EIP,addr+size);return
  if target==0x55086c:
   assert vm.reg_read(UC_X86_REG_EDX)&255==148;vm.reg_write(UC_X86_REG_EAX,1);vm.reg_write(UC_X86_REG_EIP,addr+size);return
  if target==0x8c1b24:
   u.mem_write(request,struct.pack('<d',numeric));jump(b'\xdd\x05'+struct.pack('<I',request),addr+size);return
  if target==0x8c1c70:
   vm.mem_write(returned,bytes(vm.mem_read(esp,8)));vm.reg_write(UC_X86_REG_ESP,esp+8);vm.reg_write(UC_X86_REG_EIP,addr+size);return
  if target==0x8c1dbc:
   bounds.append([vm.reg_read(UC_X86_REG_EDX),struct.unpack('<d',vm.mem_read(esp,8))[0]]);vm.reg_write(UC_X86_REG_ESP,esp+8);vm.reg_write(UC_X86_REG_EIP,addr+size);return
  if target==0x41208c:
   ptr=r(esp);w(ptr,0);vm.reg_write(UC_X86_REG_EAX,ptr);vm.reg_write(UC_X86_REG_EIP,addr+size);return
  if target==0xadfbc4:
   w(r(esp),r(r(esp+4)));vm.reg_write(UC_X86_REG_EIP,addr+size);return
  if target==0xadf9d8:
   # Native helper uppercases/copies the string. Our role inputs are uppercase.
   w(r(esp),r(r(esp+4)));vm.reg_write(UC_X86_REG_EIP,addr+size);return
  if target==0x404718:vm.reg_write(UC_X86_REG_EIP,addr+size);return
 return hook(vm,addr,size,_)
prior_hook_id=u.hook_add(UC_HOOK_CODE,parameters_hook)

dll=a.dll.read_bytes();dll_sha=hashlib.sha256(dll).hexdigest();assert dll_sha=='eb7d1200b034f555bbd8e9c3b14d275e20e7d4847b32bfad25efbe806da2ad1e'
dpe=struct.unpack_from('<I',dll,60)[0];dopt=struct.unpack_from('<H',dll,dpe+20)[0]
dsections=[struct.unpack_from('<4I',dll,dpe+24+dopt+i*40+8)for i in range(struct.unpack_from('<H',dll,dpe+6)[0])]
v=Uc(UC_ARCH_X86,UC_MODE_32);v.mem_map(0x400000,0x1200000);v.mem_map(0x3000000,0x10000)
for _,address,count,offset in dsections:v.mem_write(0x400000+address,dll[offset:offset+count])
def dll_code(start,end):
 for _,address,count,offset in dsections:
  if 0x400000+address<=start<end<=0x400000+address+count:return dll[offset+start-0x400000-address:offset+end-0x400000-address]
 raise ValueError(hex(start))
# DLL startup is not executed. Populate its runtime personalization buffer
# with an explicit synthetic marker; actual product/access values are not used.
needle=b'NATIVE_PROOF';v.mem_write(0x5071a8,needle+b'\0')
assert bytes(u.mem_read(0xb5d478+0xae,13)).split(b'\0')[0]==b'_GetPersData'
def dll_hook(vm,pc,size,_):
 if pc==0x300f000:vm.emu_stop();return
 ins=next(md.disasm(bytes(vm.mem_read(pc,size)),pc))
 if ins.mnemonic=='call':assert ins.operands[0].type==CS_OP_IMM and ins.operands[0].imm==0x422944
v.hook_add(UC_HOOK_CODE,dll_hook)
def personalization(value):
 v.mem_write(0x3001000,value+b'\0');v.mem_write(0x3008000,struct.pack('<II',0x300f000,0x3001000));v.reg_write(UC_X86_REG_ESP,0x3008000)
 v.emu_start(0x4017e4,0x300f001,count=10000);assert v.reg_read(UC_X86_REG_EIP)==0x300f000
 result=bool(v.reg_read(UC_X86_REG_EAX));assert result==(needle in value);return result
products=[b'',b'unrelated',needle,b'prefix'+needle+b'suffix'];product_cases=[]
for i,value in enumerate(products):product_cases.append([i,personalization(value)])
def z(ptr):return b''if not ptr else bytes(u.mem_read(ptr,128)).split(b'\0')[0]
def panel_hook(vm,pc,size,context):
 if pc==0x44f0ff:
  value=z(r(vm.reg_read(UC_X86_REG_ESP)));vm.reg_write(UC_X86_REG_EAX,int(personalization(value)));vm.reg_write(UC_X86_REG_EIP,pc+size);return
 return parameters_hook(vm,pc,size,context)
u.hook_del(prior_hook_id);u.hook_add(UC_HOOK_CODE,panel_hook);pure.add(0x432cd4)
for off in [0xacc,0xb1c,0xb20]:w(form_addr+off,widget+off)
refresh=[]
for product,value in enumerate(products):
 w(0xc3050c,ansi(scratch+0x900,value))
 for enabled in [False,True]:
  for initial in [False,True]:
   for off in [0xacc,0xb1c,0xb20]:u.mem_write(widget+off+0x69,bytes([initial]))
   w(obj+0x235c,9344|(256 if enabled else 0));visibility.clear();u.reg_write(UC_X86_REG_EBP,sp-0x8000);u.reg_write(UC_X86_REG_ESI,0xc2ee28)
   run(0x44f0cd,ebx=form_addr,end=0x44f161)
   admitted=personalization(value);assert visibility==({widget+off:enabled for off in [0xacc,0xb1c,0xb20]}if admitted else{})
   assert all(bool(u.mem_read(widget+off+0x69,1)[0])==(enabled if admitted else initial)for off in [0xacc,0xb1c,0xb20]);assert not writes
   refresh.append([product,enabled,initial,admitted,enabled if admitted else initial])
after=[]
for role,token in enumerate(roles):
 for prefix in [b'',b'SUFFIX']:
  for prefixed in [False,True]:
   w(0xc304dc,ansi(scratch+0xa00,prefix));w(0xc304cc,ansi(scratch+0xb00,token+(prefix if prefixed else b'')))
   for enabled in [False,True]:
    w(obj+0x235c,9344|(256 if enabled else 0));visibility.clear();u.reg_write(UC_X86_REG_EBP,sp-0x8000);u.reg_write(UC_X86_REG_ESI,0xc2ee28)
    run(0x4513bf,ebx=form_addr,end=0x45149f)
    expected=enabled and role==2
    assert visibility=={widget+off:expected for off in [0xacc,0xb1c,0xb20]},(role,prefix,prefixed,enabled,visibility);assert not writes
    after.append([role,bool(prefix),prefixed,enabled,expected])
def code(start,end):
 for _,address,count,offset in sections:
  if 0x400000+address<=start<end<=0x400000+address+count:return b[offset+start-0x400000-address:offset+end-0x400000-address]
 raise ValueError(hex(start))
report=dict(exe_sha256=sha,dll_sha256=dll_sha,scope='Complete bounded monofuel panel refresh44f0cd..44f161 and after-mode4513bf..45149f. Real native role predicate executes with synthetic internal role/suffix contexts; string/widget/exception scaffolding explicitly modelled. Real Resources.dll _GetPersData4017e4 and substring422944 execute in an independent emulator; no host library/native OS/ECU/login calls. DLL runtime personalization marker is synthetic; DLL startup is not executed. Actual product/role tokens omitted. No firmware capability is inferred from UI personalization.',import_slot=dict(address='0xb5d240',name='_GetPersData',loader='0x433615..0x433629',name_offset='0xb5d526'),dll_product_needle_sha256=hashlib.sha256(needle).hexdigest(),dll_cases=product_cases,refresh_columns=['product_case','monofuel','initial_visible','personalization_match','result_visible'],refresh=refresh,after_columns=['role_index','suffix_present','current_role_has_suffix','monofuel','visible'],after_mode=after,routines={name:dict(start=hex(lo),end=hex(hi),sha256=hashlib.sha256((dll_code if name.startswith('dll')else code)(lo,hi)).hexdigest())for name,lo,hi in [('refresh',0x44f0cd,0x44f161),('after_mode',0x4513bf,0x45149f),('import_loader',0x433615,0x433629),('dll_product',0x4017e4,0x4017fe),('dll_substring',0x422944,0x422995)]})
a.output.write_text(json.dumps(report,indent=2)+'\n');print('Verified',len(refresh),'personalization/flag refresh cases and',len(after),'role/flag panel cases; no ECU calls')
