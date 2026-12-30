#!/usr/bin/env python3
"""Build value-free core write layouts from a hash-checked native serializer trace.

The trace must come from trace_native_restore.py. Only native descriptors and
file-source matches are retained; calibration values and memory contents are not.
Vehicle wire validation is separate: check-restore-capture and verify_restore_trace.
"""
import argparse,json
from pathlib import Path
p=argparse.ArgumentParser(description=__doc__)
p.add_argument('trace',type=Path);p.add_argument('--output',type=Path,required=True)
a=p.parse_args();trace=json.loads(a.trace.read_text());root=Path(__file__).resolve().parents[1]
native=json.loads((root/'internal/config/native_model2568d.json').read_text())
queries={(s['record'],s['row'],s['column'],s['vector']) for f in native['fields'] for s in f['sources']}
layouts=[];seen=set()
for w in trace['writes']:
 q=(w['record'],w['index'] if w['index'] is not None else -1,w['column'] if w['column'] is not None else -1,w['helper'] in ['0x550a9c','0x550c4c'])
 if q not in queries or q in seen:continue
 seen.add(q);layouts.append(dict(record=q[0],row=q[1],column=q[2],vector=q[3],width=w['width'],count=w['count'],native_at=w['at']))
out=dict(exe_sha256=native['binary_sha256'],identification=native['identification'],timebase=native['timebase'],layouts=layouts)
with a.output.open('x') as f:json.dump(out,f,indent=2);f.write('\n')
print(len(layouts),'value-free native write layouts')
