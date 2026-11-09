#!/usr/bin/env python3
"""Bounded native petrol-extension handlers and routing, without OS/serial calls.

Real flag setters/getters and capability predicates execute. Checkbox/radio,
visibility, access-role and string boundaries are explicit models. Setting the
Gas radio is retained as a requested UI dependency; its event is not fabricated
as an additional serial write. This is routing evidence, not firmware approval.
"""
scope=__doc__
from pathlib import Path
# Reuse the existing hash-checked isolated transport/numeric harness, stopping
# before any of its unrelated Monofuel sweeps.
source=Path(__file__).with_name('monofuel_evidence.py').read_text().split('mode_cases=[]')[0]
source=source.replace('u.hook_add(UC_HOOK_CODE,hook)','prior=u.hook_add(UC_HOOK_CODE,hook)')
exec(compile(source,str(Path(__file__).with_name('monofuel_evidence.py')),'exec'))
# Decode the primary form's native field table independently of widget captions.
field_table=0xb6bb2c
field_count=struct.unpack('<H',bytes(u.mem_read(field_table,2)))[0]
field_ptr=field_table+6;field_names={}
for _ in range(field_count):
 offset,type_index=struct.unpack('<IH',bytes(u.mem_read(field_ptr,6)))
 length=u.mem_read(field_ptr+6,1)[0]
 name=bytes(u.mem_read(field_ptr+7,length)).decode('ascii');field_ptr+=7+length
 if offset in [0xa40,0xac0,0xb24,0x588,0x888,0x88c]:field_names[hex(offset)]=name
assert field_names=={'0x588':'RadioGasAltiGiri','0x888':'EditTempoBenzina0','0x88c':'EditTempoBenzina2','0xa40':'CheckModificaSequenza','0xac0':'CheckParzializza','0xb24':'CheckGoToPetrolWhenTGasMin'}
u.hook_del(prior)
pure.add(0x5079c0)
checked=False;gas_radio=False;role=False;radio=0;ui=[];clicks=[]
for off in [0xac0,0xa40,0xb24,0x588,0x590,0x58c,0x594,0x598,0x59c,0x5a0,0x5a4,0x5a8,0x5ac,0x5b0,0x5b4,0x5b8,0x888,0x88c]:w(form_addr+off,widget+off)
def extensions_hook(vm,pc,size,context):
 if pc in [0x733ffe,0x73400f]:
  assert r(r(vm.reg_read(UC_X86_REG_EAX))+0x68)==0x731020
  return
 if pc==0x73405f:
  control=vm.reg_read(UC_X86_REG_EBX)
  assert r(control+0x120)==tramp and vm.reg_read(UC_X86_REG_EDX)==control
  clicks.append([vm.reg_read(UC_X86_REG_EAX),control]);vm.reg_write(UC_X86_REG_EIP,pc+size);return
 if pc in [0x47545a,0x47b508]:vm.reg_write(UC_X86_REG_EAX,int(checked));vm.reg_write(UC_X86_REG_EIP,pc+size);return
 if pc in [0x475493,0x45c860]:vm.reg_write(UC_X86_REG_EAX,int(gas_radio));vm.reg_write(UC_X86_REG_EIP,pc+size);return
 if pc in [0x4754a7,0x4754ca,0x45c87b,0x45c899]:
  ui.append([hex(pc),bool(vm.reg_read(UC_X86_REG_EDX)&255)]);vm.reg_write(UC_X86_REG_EIP,pc+size);return
 if pc in [0x47502b,0x4750b3,0x4750c5,0x4750ff]:
  ptr=vm.reg_read(UC_X86_REG_EAX);tag={widget+0x588:0,widget+0x590:1,widget+0x58c:2}[ptr]
  vm.reg_write(UC_X86_REG_EAX,int(radio==tag));vm.reg_write(UC_X86_REG_EIP,pc+size);return
 ins=cache.get(pc)
 if ins is None:ins=next(md.disasm(bytes(vm.mem_read(pc,size)),pc));cache[pc]=ins
 if ins.mnemonic=='call' and ins.operands[0].type==CS_OP_IMM:
  target=ins.operands[0].imm
  if target in [0x731c98,0x73371c]:
   # A UI message notification; no window/message loop exists in this proof.
   if target==0x73371c:vm.reg_write(UC_X86_REG_ESP,vm.reg_read(UC_X86_REG_ESP)+4)
   vm.reg_write(UC_X86_REG_EIP,pc+size);return
  if target in [0x41208c,0x432af4,0x4328a0,0x404718]:
   if target==0x4328a0:vm.reg_write(UC_X86_REG_EAX,int(role))
   else:vm.reg_write(UC_X86_REG_EAX,0)
   vm.reg_write(UC_X86_REG_EIP,pc+size);return
 return hook(vm,pc,size,context)
u.hook_add(UC_HOOK_CODE,extensions_hook)
minimum=[];partial=[];gate=[];routing=[]
for f3 in [0,1,12,0x304f,0x8000,0xffff]:
 for f4 in [0,0xa5a5]:
  for readonly in [False,True]:
   for checked in [False,True]:
    for fuel in [0,0x800,0x1000,0x1800]:
     w(obj+0x235c,9344|fuel);w(obj+0x2360,137);w(obj+0x2364,f3);w(obj+0x2368,f4);w(obj+0x1418,128)
     u.mem_write(form_addr+0x1190,bytes([readonly]));run(0x47b4f4,eax=form_addr)
     expected=f3 if readonly else f3|0x8000 if checked else f3&~0x8000
     assert [r(obj+off)for off in [0x235c,0x2360,0x2364,0x2368]]==[9344|fuel,137,expected,f4]
     assert ([x for x in writes if x['record']!=53]==[]if readonly else [x for x in writes if x['record']!=53]==[dict(record=192,width=2,value=[expected,f4])])
     assert all(x['record']in[192,53]for x in writes)
     minimum.append([f3,f4,readonly,checked,fuel,expected])
for f2 in [1,137,393,0x2089,0xffff]:
 for checked in [False,True]:
  for readonly in [False,True]:
   for gas_radio in [False,True]:
    for model in [0x34,0x35]:
     w(obj+0x235c,9344);w(obj+0x2360,f2);w(obj+0x1418,128);u.mem_write(obj+0x20d5,bytes([model]));u.mem_write(form_addr+0x1190,bytes([readonly]));ui.clear()
     run(0x475430,eax=form_addr,end=0x4754d0)
     expected=f2 if readonly else f2&~0x2000 if checked else f2|0x2000
     assert r(obj+0x2360)==expected and r(obj+0x235c)==9344
     assert ([x for x in writes if x['record']!=53]==[]if readonly else [x for x in writes if x['record']!=53]==[dict(record=3,width=2,value=[9344,expected])])
     force=not readonly and bool(expected&0x2000)and not gas_radio
     assert ui==([[hex(0x4754a7),True]]if force else[])+[[hex(0x4754ca),model!=0x35]]
     partial.append([f2,checked,readonly,gas_radio,model,expected,force])
for available in [False,True]:
 for bits in [0,1,2,3,255]:
  for gas_radio in [False,True]:
   for enabled in [False,True]:
    u.mem_write(obj+0x2440,bytes([available]));w(obj+0x23e8,bits);w(obj+0x2364,0x8000 if enabled else 0);ui.clear();visibility.clear()
    u.reg_write(UC_X86_REG_EDI,form_addr);run(0x45c83c,end=0x45c89f,esi=0xc2ee28)
    assert not writes and visibility=={widget+0xb24:False}
    can=available and bool(bits&2)and not gas_radio
    assert ui==[[hex(0x45c87b),can],[hex(0x45c899),enabled]]
    gate.append([available,bits,gas_radio,enabled,False,can])
for radio in [0,1,2]:
 for role in [False,True]:
  visibility.clear();u.reg_write(UC_X86_REG_EDI,sp-0x8000)
  run(0x475023,end=0x4751f4,ebx=form_addr,esi=0xc2ee28)
  assert not writes
  assert visibility[widget+0x594]==(radio!=0)
  assert visibility[widget+0x888]==(radio!=0 and role)and visibility[widget+0x88c]==(radio!=0 and role)
  routing.append([radio,role,visibility[widget+0x888],visibility[widget+0x88c]])
# Resolve TRadioButton's actual VMT and dynamic Click dispatch. No native window,
# parent/sibling controls, action links or message loop are constructed.
pure.update([0x75d7c0,0x73c0d8,0x73c1ac,0x75d704,0x5858c0,0x585890,0x733fec])
assert controls['RadioGasAltiGiri']['OnClick']=='RadioGasAltiGiriClick'
assert bytes(u.mem_read(0x74f382,13))==b'\x0cTRadioButton'
assert r(0x74f1d8-88)==0x74f1d8 and r(0x74f1d8+0x144)==0x75d7c0
control=obj+0x40000;w(control,0x74f1d8);w(control+0x120,tramp);w(control+0x124,form_addr)
setter=[]
for initial in [False,True]:
 for wanted in [False,True]:
  for suppress in [False,True]:
   for bound in [False,True]:
    clicks.clear();u.mem_write(control+0x2b1,bytes([initial]));u.mem_write(control+0x2a8,bytes([suppress]));w(control+0x120,tramp if bound else 0)
    run(0x75d7c0,eax=control,edx=int(wanted))
    expected=initial!=wanted and wanted and not suppress and bound
    assert clicks==([[form_addr,control]]if expected else[])and bool(u.mem_read(control+0x2b1,1)[0])==wanted and not writes
    setter.append([initial,wanted,suppress,bound,expected])
def code(lo,hi):
 for _,v,n,r0 in sections:
  if 0x400000+v<=lo<hi<=0x400000+v+n:return b[r0+lo-0x400000-v:r0+hi-0x400000-v]
 raise ValueError(hex(lo))
lang=json.JSONDecoder().raw_decode(b[b.index(b'{\r\n    "LBL"'):].decode('utf8',errors='replace'))[0]['LBL']
report=dict(exe_sha256=sha,scope=scope,form_fields=field_names,form_field_table_sha256=hashlib.sha256(bytes(u.mem_read(field_table,field_ptr-field_table))).hexdigest(),radio_setter_columns=['initial_checked','wanted_checked','click_suppressed','handler_bound','calls_onclick'],radio_setter=setter,radio_vmt='0x74f1d8',radio_click='0x733fec',minimum_columns=['flag3','flag4','readonly','checked','fuel_bits','result_flag3'],minimum_cases=minimum,partial_columns=['flag2','checked','readonly','gas_radio_checked','model_byte','result_flag2','requests_gas_radio_check'],partial_cases=partial,minimum_gate_columns=['capability_available','capability_byte8','advance_sequence_checked','saved_flag','visible','enabled'],minimum_gate=gate,timing_routing_columns=['high_mode_tag','modelled_access','time0_enabled','time2_enabled'],timing_routing=routing,labels=[{k:lang[i][k]for k in ['id','eng','ita']}for i in [762]],routines={name:dict(start=hex(lo),end=hex(hi),sha256=hashlib.sha256(code(lo,hi)).hexdigest())for name,lo,hi in [('minimum_handler',0x47b4f4,0x47b524),('minimum_gate',0x45c83c,0x45c89f),('partial_handler',0x475430,0x4754d0),('timing_ui',0x475023,0x4751f4),('radio_checked',0x75d7c0,0x75d882),('radio_click',0x733fec,0x734068)]})
a.output.write_text(json.dumps(report,indent=2)+'\n');print('Verified',len(minimum),'minimum-time branches,',len(partial),'partial-petrol branches,',len(gate),'capability contexts and',len(routing),'timing-access contexts and',len(setter),'real radio-property dispatch cases')
