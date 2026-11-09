#!/usr/bin/env python3
"""Retain bounded, synthetic-only injector trace evidence without full memory dumps."""
import argparse,hashlib,json
from pathlib import Path
p=argparse.ArgumentParser(description=__doc__);p.add_argument('trace',type=Path);p.add_argument('--output',type=Path,required=True);a=p.parse_args()
if a.output.exists():p.error('output already exists')
j=json.loads(a.trace.read_text());assert j['injector_code']==42
assert [x['mode']for x in j['phases']]==[1,4,9,'parameters',4]
assert all(x['reached_boundary']for x in j['phases'])
assert [(x['record'],x['index'],x['values'])for x in j['writes'][-2:]]==[(148,1,[42]),(148,0,[42])]
after={(x['section'],x['key']):x['value']for x in j['preset_after']}
assert after['Iniezione','TipoIniettoreSoftware']==42
report={'exe_sha256':'714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433','dll_sha256':'eb7d1200b034f555bbd8e9c3b14d275e20e7d4847b32bfad25efbe806da2ad1e','synthetic_trace_sha256':hashlib.sha256(a.trace.read_bytes()).hexdigest(),'resource_decoded_sha256':j['resource_sha256'],'injector_code':42,'injector_name':'Valtek 30 3ohm','phases':j['phases'],'selector_probes':j['selector_probes'],'map_lookups':j['map_lookups'],'native_parameter_handler':['0x469bc3','0x469fa9'],'native_write_calls':len(j['writes']),'final_injector_writes':[{'record':148,'index':1,'value':42},{'record':148,'index':0,'value':42}],'captured_native_restore_frames':[{'request':'12940116bd','status':83},{'request':'12940016bc','status':83}],'map_cells':{'first':after['MappaCoefficientiK','MappaK0_0'],'extra_row_first':after['MappaCoefficientiK','MappaK12_0']},'verification':'Original native resource/default and electrical/timing routines execute; INI access, transport, database lookup and database reads are explicitly modeled from extracted evidence. No ECU or GUI is accessed.','complete_injector_selection':False,'remaining':['additional conditional pressure-curve handler','full before/after baseline independence and applicability checks','reconcile all reset native and component/metadata file fields','generate and validate production preset drafts for exposed choices']}
a.output.write_text(json.dumps(report,indent=2)+'\n');print('Verified selected-type native parameter trace and both indexed type writes')
