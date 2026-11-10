#!/usr/bin/env python3
"""Verify map-reset confirmation/data routing with explicit UI/core boundaries.

The primary event's confirmation and data branches execute. Progress-window
setup and final redraw are skipped as documented UI slices. Resource lookup is
modelled from retained DLL evidence; factory-core mode9 is recorded, not executed
here. Original getters and the full-group time-axis setter execute. No entrypoint,
OS, GUI, Wine or serial device executes. Core effects need the separate audit.
"""
scope=__doc__
from pathlib import Path
source=Path(__file__).with_name('injection_strategy_evidence.py').read_text().split('# Resolve the three')[0]
source=source.replace('u.hook_add(UC_HOOK_CODE,hook)','prior=u.hook_add(UC_HOOK_CODE,hook)')
exec(compile(source,str(Path(__file__).with_name('injection_strategy_evidence.py')),'exec'))
u.hook_del(prior)
lookup=json.loads((Path(__file__).with_name('injector_presets_evidence.json')).read_text())['resource_selection_model_0x38']
args_seen=[]
def reset_hook(vm,pc,size,ctx):
 if pc==0x4760f3:vm.reg_write(UC_X86_REG_EIP,0x476277);return
 if pc==0x47644d:vm.reg_write(UC_X86_REG_EIP,0x476615);return
 ins=cache.get(pc)
 if ins is None:ins=next(md.disasm(bytes(vm.mem_read(pc,size)),pc));cache[pc]=ins
 if ins.mnemonic=='call':
  if ins.operands[0].type==CS_OP_IMM:
   target=ins.operands[0].imm
   if target==0x50c138:
    esp=vm.reg_read(UC_X86_REG_ESP);args=list(struct.unpack('<7I',vm.mem_read(esp,28)))
    params=list(struct.unpack('<3I',vm.mem_read(args[6],12)))if args[6]else None
    assert args[0]==obj and args[1]==9 and args[4:6]==[2,1]
    args_seen.append(dict(mode=args[1],mask=args[4],progress=args[5],resource=args[3],parameters=params));vm.reg_write(UC_X86_REG_EIP,pc+size);return
   if target in [0x41208c,0x432dc4,0x404718]:vm.reg_write(UC_X86_REG_EAX,0);vm.reg_write(UC_X86_REG_EIP,pc+size);return
  else:
   if ins.op_str=='dword ptr [0xb5d240]':vm.reg_write(UC_X86_REG_EAX,0);vm.reg_write(UC_X86_REG_EIP,pc+size);return
   if ins.op_str=='dword ptr [0xb5d2ac]':
    esp=vm.reg_read(UC_X86_REG_ESP);args=list(struct.unpack('<6I',vm.mem_read(esp,24)));lookups.append(args)
    assert [args[0]&255,*args[1:4]]==[0x38,0,int(group),injector],args
    vm.reg_write(UC_X86_REG_EAX,lookup[str(injector)]['lpg']);vm.reg_write(UC_X86_REG_EIP,pc+size);return
 return hook(vm,pc,size,ctx)
u.hook_add(UC_HOOK_CODE,reset_hook)
cases=[]
for injector in map(int,lookup):
 for strategy in range(3):
  group=strategy==2
  for reply in [6,7]:
   vm=u;vm.mem_write(sp-0x1000,bytes(0x1000));w(obj+0x235c,9344|(64 if group else 0));w(obj+0x2360,137|(16384 if strategy==1 else 0));w(obj+0x2364,0);w(obj+0x2368,0);w(obj+0x22b8,injector);w(obj+0x1418,128)
   for i in range(12):w(obj+0x868+i*4,1000+i*500)
   initial=[r(obj+offset)for offset in [0x235c,0x2360,0x2364,0x2368]]
   writes.clear();args_seen.clear();lookups.clear();finalizations.clear();run(0x476058,eax=form_addr)
   assert [r(obj+offset)for offset in [0x235c,0x2360,0x2364,0x2368]]==initial
   if reply==7:assert not writes and not args_seen and not lookups and not finalizations
   else:
    assert len(args_seen)==1 and args_seen[0]['parameters']==[1,injector,0]and len(lookups)==1
    assert len([x for x in writes if x['record']==55])==(12 if group else 0) and len(finalizations)==int(group)
   cases.append(dict(injector=injector,strategy=strategy,reply=reply,loads=list(args_seen),axis_writes=[x for x in writes if x['record']==55],finalizations=len(finalizations)))
report=dict(exe_sha256=sha,scope=scope,lookup_evidence_sha256=hashlib.sha256(Path(__file__).with_name('injector_presets_evidence.json').read_bytes()).hexdigest(),cases=cases,routines={})
for name,start,end in [('primary_event',0x476058,0x476626),('progress_helper',0x50ba4d,0x50baac)]:
 raw=bytes(u.mem_read(start,end-start));report['routines'][name]=dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(raw).hexdigest())
a.output.write_text(json.dumps(report,separators=(',',':'))+'\n');print(f'Verified {len(cases)} map-reset routes')
