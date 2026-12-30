#!/usr/bin/env python3
"""Build the native-field Go schema from separate factory and binding traces.

No saved car values are accepted: the defaults report must be defaults_only and
have phases [1,4], and the separate value list must have exactly those field keys.
Run trace_config_schema.py --defaults-only --values-output ... first. Pass that
trace, its value list, and a separate --transactions binding trace to this tool.
The output covers only native fields; it is not a complete ECU export schema yet.
"""
import argparse,json,hashlib
from pathlib import Path

p=argparse.ArgumentParser(description=__doc__)
p.add_argument('factory_trace',type=Path)
p.add_argument('factory_values',type=Path)
p.add_argument('binding_trace',type=Path)
p.add_argument('--output',required=True,type=Path)
a=p.parse_args()
factory=json.loads(a.factory_trace.read_text())
bindings=json.loads(a.binding_trace.read_text())
values=json.loads(a.factory_values.read_text())
expected='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
if any(x.get('binary_sha256')!=expected for x in [factory,bindings]):p.error('unsupported binary build')
if not factory.get('defaults_only') or [x['mode'] for x in factory['phases']]!=[1,4] or factory.get('read_calls'):
 p.error('factory input must be an isolated defaults-only trace')
if factory.get('values_sha256')!=hashlib.sha256(a.factory_values.read_bytes()).hexdigest():p.error('factory values are not bound to this isolated trace')
if any(not x['reached_boundary'] for x in factory['phases']):p.error('factory trace incomplete')
lookup={(v['section'],v['key']):v for v in values}
if set(lookup)!={(v['section'],v['key']) for v in factory['native_fields']}:p.error('factory values differ from trace fields')
fields=[]
for field in bindings['native_fields']:
 key=(field['section'],field['key']);entry=lookup[key]
 value=entry['value']
 if isinstance(value,int) and value>=0x80000000:value-=0x100000000
 sources=[]
 for c in field.get('candidate_reads',[]):
  code=c['code'];serial=(code&255)+(255 if code&0x10000000 else 0)
  source=dict(record=serial,row=c['index'] if c['index'] is not None else -1,
              column=c.get('column') if c.get('column') is not None else -1,
              vector=bool(code&0x100) and c['helper']!='0x550980',
              element=c['element'],width=2 if code&0x200 else 1,signed=bool(code&0x400),
              count=((code>>12)&255) if code&0x100 and c['helper']!='0x550980' else 1)
  if source not in sources:sources.append(source)
 fields.append(dict(section=key[0],key=key[1],default=str(value),
                    boolean=entry['writer']=='0x4fde34',sources=sources))
result=dict(binary_sha256=expected,identification='0038340b',timebase=2560,
            scope='native fields only; component and metadata assembly incomplete',fields=fields)
with a.output.open('x') as f:json.dump(result,f,indent=2);f.write('\n')
print(f'{len(fields)} native fields; {sum(bool(f["sources"]) for f in fields)} have read candidates; defaults from isolated initialization')
