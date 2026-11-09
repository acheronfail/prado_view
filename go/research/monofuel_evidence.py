#!/usr/bin/env python3
"""Verify monofuel mode, priming and native stand-alone starting limits.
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
pure={0x505a08,0x505a38,0x503a10,0x5039f8,0x50799c,0x4fbfe4,0x5052f0,0x5052a4,0x4f65c0,0x4f6454,0xad711c,0x507eac,0x500f08,0x507b4c,0x500cb0,0x507978,0x500058,0x4ffd10,0x50a990,0x50905c,0x509760,0x507108}
def w(addr,v):u.mem_write(addr,struct.pack('<I',v&0xffffffff))
def hook(u,addr,size,_):
 global stopped
 if addr in [stop,boundary]:stopped=True;u.emu_stop();return
 ins=cache.get(addr)
 if ins is None:ins=next(md.disasm(bytes(u.mem_read(addr,size)),addr));cache[addr]=ins
 if ins.mnemonic!='call':return
 if addr in [0x45c6d3,0x45c706,0x45c718,0x45c756,0x45c78a,0x45c79c]:
  assert u.reg_read(UC_X86_REG_EDX)&255==1;selected.append(u.reg_read(UC_X86_REG_EAX));u.reg_write(UC_X86_REG_EIP,addr+size);return
 if addr in [0x450fd3,0x450fe6]:u.reg_write(UC_X86_REG_EAX,mode);u.reg_write(UC_X86_REG_EIP,addr+size);return
 assert ins.operands[0].type==CS_OP_IMM,(hex(addr),ins.op_str)
 target=ins.operands[0].imm
 if target==0x8c1a5c:u.reg_write(UC_X86_REG_EAX,requested);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target==0x8c1a78:shown.append(u.reg_read(UC_X86_REG_EDX));u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target==0x758824:u.reg_write(UC_X86_REG_EAX,int(readonly));u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target in [0xadc010,0x8dacf4,0x4046e8,0x732244,0xae1438]:u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target==0xae1edd:u.reg_write(UC_X86_REG_EAX,reply);u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target in [0x732148,0x8c2714]:
  ptr=u.reg_read(UC_X86_REG_EAX);value=bool(u.reg_read(UC_X86_REG_EDX)&255);visibility[ptr]=value;u.mem_write(ptr+0x69,bytes([int(value)]));u.reg_write(UC_X86_REG_EIP,addr+size);return
 if target==0x8c1b24:
  u.mem_write(number_ptr,struct.pack('<d',numeric));program=b'\xdd\x05'+struct.pack('<I',number_ptr)
  program+=b'\xe9'+struct.pack('<i',addr+size-(number_bridge+len(program)+5));u.mem_write(number_bridge,program);u.ctl_remove_cache(number_bridge,number_bridge+len(program));u.reg_write(UC_X86_REG_EIP,number_bridge);return
 if target==0x8c1c70:
  esp=u.reg_read(UC_X86_REG_ESP);displayed.append(struct.unpack('<d',u.mem_read(esp,8))[0]);u.reg_write(UC_X86_REG_ESP,esp+8);u.reg_write(UC_X86_REG_EIP,addr+size);return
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
form_addr=obj+0x10000;widget=obj+0x11000;key=obj+0x12000;shown=[]
w(form_addr+0x10a8,widget);w(form_addr+0x45c,widget);u.mem_write(key,b'\r\0')
def r(addr):return struct.unpack('<I',u.mem_read(addr,4))[0]
def run(entry,args=b'',eax=0,edx=0,ecx=0,end=stop,ebx=0,esi=0):
 global stopped,boundary
 boundary=end;stopped=False;writes.clear();shown.clear();w(sp,stop);u.mem_write(sp+4,args)
 for reg,value in [(UC_X86_REG_ESP,sp),(UC_X86_REG_EAX,eax),(UC_X86_REG_EDX,edx),(UC_X86_REG_ECX,ecx),(UC_X86_REG_EBX,ebx),(UC_X86_REG_ESI,esi)]:u.reg_write(reg,value)
 u.emu_start(entry,stop+1,count=100000);assert stopped

number_ptr=tramp+0x2000;number_bridge=tramp+0x2100;displayed=[];visibility={};readonly=False;reply=6;requested=0;numeric=0
controls={n['name']:n['properties']for n in walk(form)}
for off in [0xacc,0xb00,0x4ac,0x4a8]:w(form_addr+off,widget+off)
mode_cases=[]
for base in [9344,1152,1168,9856,1664,1680]:
 for f1 in [base,base&~128]:
  for f2 in [1,9,129,137,257,265,385,393]:
   for initial in [0,1500,1501]:
    for previous in [0,1700]:
     for mode in range(4):
      for reply in [6,7]:
       source=f1 if mode==3 else f1|256
       w(obj+0x235c,source);w(obj+0x2360,f2);w(obj+0x2364,0xa5a5);w(obj+0x2368,0x5a5a);w(obj+0x1418,128);w(obj+0x2524,initial);w(obj+0x5b0,previous)
       run(0x450f90,eax=form_addr,edx=widget,ecx=key,end=0x451072)
       expected_flag=f1|256 if mode==3 else f1
       expected_speed=initial if mode==3 else 0 if mode==2 else((previous or initial or 1600)&~1)|mode
       assert [r(obj+o)for o in [0x235c,0x2360,0x2364,0x2368]]==[expected_flag,f2,0xa5a5,0x5a5a]
       assert r(obj+0x2524)==expected_speed
       assert [x for x in writes if x['record']==3]==[dict(record=3,width=2,value=[expected_flag,f2])]
       assert [x for x in writes if x['record']==16]==([]if mode==3 else[dict(record=16,width=2,value=expected_speed)])
       assert all(x['record']in[3,16,53]for x in writes)
       mode_cases.append([source,f2,initial,previous,mode,reply,expected_flag,expected_speed])
# Read-only and non-Enter paths are inert, including the special mode.
readonly=True;run(0x450f90,eax=form_addr,edx=widget,ecx=key);assert not writes
readonly=False;u.mem_write(key,b'x\0');run(0x450f90,eax=form_addr,edx=widget,ecx=key);assert not writes;u.mem_write(key,b'\r\0')
radiocases=[]
for tag in [0,1,2]:
 w(widget+0xc,tag);visibility.clear();run(0x47b4c0,eax=form_addr,edx=widget)
 assert not writes and visibility=={widget+0xacc:tag==0,widget+0xb00:tag==1};radiocases.append([tag,visibility[widget+0xacc],visibility[widget+0xb00]])
# Native display gate for priming; no capability query occurs in this slice.
priming_gates=[]
for flag in [9344,9344|256]:
 w(obj+0x235c,flag);visibility.clear();run(0x451324,ebx=form_addr,esi=0xc2ee28,end=0x451350)
 assert visibility[widget+0x4ac]==bool(flag&256)and visibility[widget+0x4a8]==bool(flag&256)
 priming_gates.append([flag,bool(flag&256)])
priming=[];words=[]
for record,index,values in [(110,-1,[i/50 for i in range(241)]),(105,0,[0,1,65534,65535]),(105,1,[0,1,65534,65535]),(105,2,[i/100 for i in range(4001)]),(105,3,[i/100 for i in range(4001)])]:
 results=[]
 for numeric in values:
  for i,n in enumerate([111,222,333,444]):w(obj+0x26f8+i*4,n)
  w(obj+0x2534,77);w(obj+0x235c,9344|256);w(obj+0x2360,137);w(obj+0x1418,128);w(widget+0x304,record);w(widget+0x308,index);displayed.clear()
  run(0x44dd4c,eax=form_addr,edx=widget,ecx=key)
  changed=[x for x in writes if x['record']!=53]
  raw=r(obj+(0x2534 if record==110 else 0x26f8+index*4))
  assert changed==[dict(record=record,width=1 if record==110 else 2,value=raw,**({'index':index}if index>=0 else{}))],(record,index,numeric,changed)
  assert len(displayed)==1
  if record==105:
   assert [r(obj+0x26f8+i*4)for i in range(4)]==[raw if i==index else n for i,n in enumerate([111,222,333,444])]
   if index<2:assert raw==numeric and displayed[0]==numeric
  else:assert raw==round(numeric*50)and [r(obj+0x26f8+i*4)for i in range(4)]==[111,222,333,444]
  results.append([numeric,raw,displayed[0]])
 if record==110:priming=results
 else:words.append(dict(index=index,values=results))
filters=[]
for record,offset,values in [(48,0x2708,list(range(8001))),(98,0x2710,[i/100 for i in range(5001)]),(108,0x2714,list(range(11)))]:
 rows=[]
 for numeric in values:
  for off,n in [(0x2708,111),(0x270c,222),(0x2710,333),(0x2714,44)]:w(obj+off,n)
  w(obj+0x1418,128);w(widget+0x304,record);w(widget+0x308,0xffffffff);displayed.clear()
  run(0x44dd4c,eax=form_addr,edx=widget,ecx=key)
  raw=r(obj+offset)
  assert [x for x in writes if x['record']!=53]==[dict(record=record,width=1 if record==108 else 2,value=raw)]
  for off,n in [(0x2708,111),(0x270c,222),(0x2710,333),(0x2714,44)]:
   if off!=offset:assert r(obj+off)==n
  assert len(displayed)==1;rows.append([numeric,raw,displayed[0]])
 filters.append(dict(record=record,values=rows))
curves=json.loads((Path(__file__).resolve().parents[1]/'internal/temperature/sensor_curves.json').read_text())['curves'];temperatures=[]
reference={}
for gas,gas_name in enumerate(['default','gas1','gas2']):
 for reducer,name in enumerate(['default','reducer1','reducer2_38','reducer3','reducer4','reducer5','reducer6']):
  w(obj+0x20e8,reducer|(gas<<5))
  # Populate BOTH native curve families. A wrong-family conversion must fail
  # the independence check, rather than silently consuming an all-zero table.
  for curve,count,base,step,table in [(curves[name],0xc3060c,0xc30610,0xc30614,0xb8f240),(curves[gas_name],0xc30620,0xc30624,0xc30628,0xb8f308)]:
   w(count,len(curve['adc']));w(base,curve['base_c']);w(step,curve['step_c'])
   for i,value in enumerate(curve['adc']):w(table+i*4,value)
  for index in [0,1]:
   rows=[];w(widget+0xc,index)
   for requested in range(-40,121):
    w(obj+0x194c,111);w(obj+0x1950,222);w(obj+0x1418,128)
    run(0x476e40,eax=form_addr,edx=widget,ecx=key)
    raw=r(obj+0x194c+index*4)
    assert [x for x in writes if x['record']!=53]==[dict(record=104,width=1,value=raw,index=index)]
    assert r(obj+0x194c+(1-index)*4)==(222 if index==0 else 111)
    assert len(shown)==1;rows.append([requested,raw,shown[0]if shown[0]<0x80000000 else shown[0]-0x100000000])
   assert rows[40][1]!=0 and len({row[1]for row in rows})>20
   if gas in reference:assert rows==reference[gas]
   else:reference[gas]=rows
   temperatures.append(dict(reducer=reducer,gas=gas,index=index,values=rows))
# Separate maintenance action: reset used starts, not the213 allowance.
# Stop before its string formatting/display; only the complete write phase runs.
w(obj+0x1418,128);run(0x47bef0,eax=form_addr,end=0x47bf1a)
counter_writes=writes.copy()
assert [x['record']for x in counter_writes if x['record']!=53]==[78]
def code(start,end):
 for _,v,n,r0 in sections:
  if 0x400000+v<=start<end<=0x400000+v+n:return b[r0+start-0x400000-v:r0+end-0x400000-v]
 raise ValueError(hex(start))
assert code(0x4348af,0x4348bf)==bytes.fromhex('8b8a180b0000c7810403000030000000')
assert code(0x4348c1,0x4348d1)==bytes.fromhex('8b90140b0000c7820403000062000000')
assert code(0x4348d3,0x4348e3)==bytes.fromhex('8b81100b0000c780040300006c000000')
assert code(0x4348e5,0x4348fd)==bytes.fromhex('8b82ec0a000033d2c7800403000069000000899008030000')
assert code(0xb5fa9b,0xb5faa4)==b'Monofuel\0'
ranges={'counter_reset_write':(0x47bef0,0x47bf1a),'panel_gate_refresh':(0x44f0cd,0x44f161),'panel_gate_after_mode':(0x4513bf,0x45149f),'combo_write':(0x450f90,0x451072),'monofuel_list_append':(0x43f328,0x43f37e),'radio_panels':(0x47b4c0,0x47b4f3),'temperature_handler':(0x476e40,0x476e90),'temperature_get_set':(0x505a08,0x505a9e),'numeric_handler':(0x44dd4c,0x44de33),'word_bindings':(0x4348af,0x434951),'priming_gate':(0x451324,0x451350)}
report=dict(exe_sha256=sha,scope='Native special ComboCambio write branch including informational dialog, stopped before shared UI refresh; complete RadioMonofuelClick (panel navigation only), numeric priming/105 handlers and dedicated104 temperature handlers through real helpers. Widget/resource/dialog/visibility boundaries modelled; all transport intercepted. Both curve families are populated across21 selections;104 follows the gas curve independently of reducer selection; no ECU model/firmware capability or physical starting semantics are inferred. App/OS/serial never execute.',mode_columns=['source_flag1','flag2','source_speed','cached_speed','selection','dialog_reply','result_flag1','result_speed'],mode_cases=mode_cases,radio_columns=['tag','standalone_panel','filter_panel'],radio_cases=radiocases,applicability_limitations='Panel refresh routes through dynamic GetKeyPass/application-role helpers; complete routing is not executed here. Positive parameter reads and compatible layouts are not proof of fitted hardware operation.',priming_gate_columns=['flag1','visible'],priming_gates=priming_gates,emergency_counter_reset=dict(record=78,entry='0x47bef0',end='0x47bf1a',scope='Bounded write phase only, before counter-label formatting. Separate from the saved213 allowance.',writes=counter_writes),priming=dict(record=110,minimum=0,maximum=4.8,step=.02,values=priming),words=dict(record=105,profiles=words),filters=filters,temperatures=dict(record=104,minimum=-40,maximum=120,step=1,profiles=temperatures),controls={k:controls[k]for k in ['EditCicchetto','EditTempoMinMonofuel','EditTempoMaxMonofuel','EditIniettateMinMonofuel','EditIniettateMaxMonofuel','EditTempMinMonofuel','EditTempMaxMonofuel','EditAttivitaFiltro','EditTempoFiltro','EditGiriFiltro']},routines={k:dict(start=hex(a),end=hex(z),sha256=hashlib.sha256(code(a,z)).hexdigest())for k,(a,z)in ranges.items()})
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print('Verified',len(mode_cases),'mode paths,',len(priming)+sum(len(p['values'])for p in words)+sum(len(p['values'])for p in filters)+sum(len(p['values'])for p in temperatures),'parameter edits and panel-only navigation')
