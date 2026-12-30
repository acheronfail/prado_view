#!/usr/bin/env python3
"""Compare an isolated core trace and unchanged-file AEB capture without publishing values.

Reads private trace/transactions/decoded INI; output contains only counts, file
field names and record IDs. The native trace must use --seed-transactions.
"""
import argparse,collections,configparser,json
from pathlib import Path
p=argparse.ArgumentParser(description=__doc__)
p.add_argument('--trace',type=Path,required=True);p.add_argument('--transactions',type=Path,required=True)
p.add_argument('--decoded',type=Path,required=True);p.add_argument('--output',type=Path,required=True)
a=p.parse_args();trace=json.loads(a.trace.read_text());transactions=[json.loads(s)for s in a.transactions.read_text().splitlines()]
config=configparser.ConfigParser(interpolation=None);config.optionxform=str;config.read(a.decoded)
root=Path(__file__).resolve().parents[1];native=json.loads((root/'internal/config/native_model2568d.json').read_text())
start=next(i for i,t in enumerate(transactions)if t['request_hex'].startswith('14cc00000000'))
begin=next(i for i in range(start,len(transactions))if transactions[i]['request_hex']=='01110012')
end=next(i for i in range(begin+1,len(transactions))if transactions[i]['request_hex']=='01120013')
actual=[t for t in transactions[begin+1:end]if int(t['request_hex'][:2],16)&0xf0 in [0x10,0x30]]

def frame(w):
 data=[]
 if w['index']is not None:data.append(w['index'])
 if w['column']is not None:data.append(w['column'])
 for v in w['values']:data+=list((v&((1<<(8*w['width']))-1)).to_bytes(w['width'],'little'))
 op=0x30 if w['helper']in ['0x550a9c','0x550c4c']else 0x10
 if len(data)<=6:op|=len(data)
 else:op|=7;data=[len(data)+1]+data
 body=bytes([op,w['record']]+data);return (body+bytes([sum(body)&255])).hex()

by=collections.defaultdict(list)
for t in actual:by[t['request_hex']].append(t)
allowed={};matched=0;at=0;unmatched=collections.Counter()
for w in trace['writes']:
 if w['record']>=255:continue
 request=frame(w)
 found=next((j for j in range(at,len(actual))if actual[j]['request_hex']==request),None)
 if found is None:unmatched[(w['record'],w['helper'])]+=1
 else:matched+=1;at=found+1
 if by[request]and by[request][0]['status']==83:
  key=(w['record'],w['index']if w['index']is not None else -1,w['column']if w['column']is not None else -1,w['helper']in ['0x550a9c','0x550c4c'])
  allowed[key]=w
fields=0;mismatches=[]
for f in native['fields']:
 source=next((s for s in reversed(f['sources'])if (s['record'],s['row'],s['column'],s['vector'])in allowed),None)
 if source is None:continue
 w=allowed[(source['record'],source['row'],source['column'],source['vector'])]
 if source['element']>=len(w['values']):raise ValueError('source is outside captured payload')
 raw=w['values'][source['element']]
 if source['signed']and raw&(1<<(source['width']*8-1)):raw=(raw&((1<<(source['width']*8))-1))-(1<<(source['width']*8))
 if f['boolean']:raw=int(bool(raw&255))
 if int(config[f['section']][f['key']])!=raw:mismatches.append(f['section']+'.'+f['key'])
 else:fields+=1
if mismatches:raise ValueError('native/capture mismatches at '+', '.join(mismatches))
report=dict(exe_sha256=native['binary_sha256'],ordered_exact_core_frames=matched,acknowledged_native_queries=len(allowed),file_fields_equal_to_acknowledged_native_values=fields,mismatches=mismatches,unmatched_core_calls=[dict(record=k[0],helper=k[1],count=v)for k,v in unmatched.items()],scope='Unchanged-file trace/capture agreement. Unmatched metadata/date require live state; unsupported matrix loops elide remaining columns. No runtime values are published.')
with a.output.open('x')as f:json.dump(report,f,indent=2);f.write('\n')
print(matched,'ordered core frames;',fields,'file fields match acknowledged values; zero mismatches')
