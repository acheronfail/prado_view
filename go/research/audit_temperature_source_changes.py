#!/usr/bin/env python3
"""Execute32 synthetic native temperature-source migrations with intercepted I/O.
The parent500058 runs through existing scalar/indexed conversion functions.
New engine-input custom curve installation runs natively; legacy curve selection
and component dispatch use the explicitly scoped existing research model.
This records conversion dependencies, not firmware, wiring or GUI applicability.
"""
import argparse,collections,hashlib,json,subprocess,sys
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--profiles',type=Path,required=True);p.add_argument('--output-dir',type=Path,required=True);p.add_argument('--output',type=Path,required=True);a=p.parse_args();a.output_dir.mkdir(exist_ok=False)
root=Path(__file__).parent;binding=a.profiles/'flags-9344-137.json'
contexts=[(kind,bits,enabled)for kind in ['gas-changeover','engine-input']for bits in range(8)for enabled in [0,1]]
def run(context):
 kind,bits,enabled=context;baseline=a.profiles/f'flags-9344-{136|bits}.ini';output=a.output_dir/f'{kind}-{bits}-{enabled}.json'
 result=subprocess.run([sys.executable,str(root/'trace_sensor_change.py'),str(a.exe),'--bindings',str(binding),'--baseline',str(baseline),'--kind',kind,'--code',str(enabled),'--output',str(output)],capture_output=True,text=True)
 assert result.returncode==0,(context,result.stderr[-1200:]);x=json.loads(output.read_bytes());mask=2 if kind=='gas-changeover'else 4;after=((136|bits)&~mask)|(mask if enabled else 0)
 flags=[w for w in x['writes']if w['record']==3];assert len(flags)==1 and flags[0]['values']==[9344,after]
 counts=dict(collections.Counter(w['record']for w in x['writes']))
 expected={3:1,53:1,117:1,81:4,92:10,47:9}if kind=='gas-changeover'else {3:1,53:1,15:1,195:1,144:1,102:1,81:4,42:10,158:9,231:4,104:2}
 assert counts==expected,(context,counts)
 if kind=='engine-input':
  alias=[w for w in x['writes']if w['record']==158];assert len(alias)==9 and all(w['width']==1 and not w['signed']for w in alias)
  assert not any(f['section']=='Iniezione'and f['key'].startswith('CorrSecondaBancata')for f in x['changed_fields'])
 return dict(kind=kind,before_flag2=136|bits,requested=bool(enabled),after_flag2=after,baseline_sha256=x['baseline_sha256'],trace_sha256=hashlib.sha256(output.read_bytes()).hexdigest(),writes_by_record=counts,changed_fields=[f['section']+'.'+f['key']for f in x['changed_fields']],component_callbacks=x['component_callbacks'])
with ThreadPoolExecutor(max_workers=4)as pool:cases=list(pool.map(run,contexts))
report=dict(exe_sha256=hashlib.sha256(a.exe.read_bytes()).hexdigest(),scope=__doc__,trace_tool_sha256=hashlib.sha256((root/'trace_sensor_change.py').read_bytes()).hexdigest(),binding_trace_sha256=hashlib.sha256(binding.read_bytes()).hexdigest(),cases=cases,legacy158='Nine unsigned legacy axis writes occur while the serialized twelve signed bank correction fields do not change. Never replay these as bank correction edits; use file-backed mappings and resolve orchestration independently.')
a.output.write_text(json.dumps(report,indent=2)+'\n');print('Verified32 complete native source migrations:26 gas-changeover or35 engine-input writes per case; retained record158 alias distinction')
