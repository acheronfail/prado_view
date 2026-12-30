#!/usr/bin/env python3
"""Retain hash-checked static camshaft routes and minimal captured availability.
No executable code, application, serial or OS interaction executes. The capture
is read offline; only response lengths/hashes and derived support are retained.
"""
import argparse,hashlib,json,struct
from pathlib import Path
from extract_dfm import extract
p=argparse.ArgumentParser(description=__doc__)
p.add_argument('exe',type=Path);p.add_argument('transactions',type=Path);p.add_argument('--output',type=Path,required=True);a=p.parse_args()
b=a.exe.read_bytes();sha=hashlib.sha256(b).hexdigest();assert sha=='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
pe=struct.unpack_from('<I',b,60)[0];opt=struct.unpack_from('<H',b,pe+20)[0]
sections=[struct.unpack_from('<4I',b,pe+24+opt+i*40+8)for i in range(struct.unpack_from('<H',b,pe+6)[0])]
def code(start,end):
 for _,va,size,raw in sections:
  if 0x400000+va<=start<end<=0x400000+va+size:return b[raw+start-0x400000-va:raw+end-0x400000-va]
 raise ValueError(hex(start))
def walk(n):
 yield n
 for c in n.get('children',[]):yield from walk(c)
component=next(c for f in extract(a.exe)['forms']for c in walk(f)if c['name']=='CamshaftTeeth')
props=component['properties'];assert props['SerialCode']==249 and props['DataMask']==255 and props['Coeffs']==[1.,0.,0.,1.] and props['FileSection']=='Accensione-Cambio' and props['FileKeyName']=='CamshaftTeeth'
assert code(0x507c7b,0x507c82)==bytes.fromhex('f680f423000008')
assert code(0x48a004,0x48a00a)==bytes.fromhex('8b8134020000')
assert code(0x504d4d,0x504d59)==bytes.fromhex('8bb74c25000081e67fffffff')
retained=[];seen={};raw_capture=a.transactions.read_bytes()
for line in raw_capture.splitlines():
 x=json.loads(line);request=x['request_hex']
 if request not in ['08f901','28c2ea']or request in seen:continue
 raw=bytes.fromhex(x['response_hex']);payload=bytes.fromhex(x['payload_hex'])
 assert len(raw)==len(payload)+3 and raw[1]==len(payload)and raw[2:-1]==payload and sum(raw[:-1])&255==raw[-1]and raw[0]==x['status']
 seen[request]=(raw[0],payload)
 retained.append(dict(time=x['time'],request_hex=request,status=raw[0],payload_bytes=len(payload),payload_sha256=hashlib.sha256(payload).hexdigest()))
assert set(seen)=={'08f901','28c2ea'}and seen['28c2ea'][0]==83 and len(seen['28c2ea'][1])==30
assert seen['08f901']==(202,bytes([16]))
report=dict(exe_sha256=sha,scope='Static native handler/component/getter/setter/capability evidence plus offline retained fitted availability. No native execution proof of the complete coupled workflow; no editor is claimed.',component=dict(record=249,section=props['FileSection'],key=props['FileKeyName'],width=1,mask=255,coeffs=props['Coeffs']),coupling=dict(enable_teeth=4,disable_teeth=0,rpm_record=20,signal_type_mask=128,enable_action='Native504d28(true) clears bit128 for model38; preserves other20 bits.',disable_action='If CheckSegnaleGiri is checked, delegates to479ec4, including504d28 and finalisation. Other models have extra reset branches; not inferred from model38.',capability=dict(record=194,byte=11,mask=8,requires_available=True)),capture=dict(source_sha256=hashlib.sha256(raw_capture).hexdigest(),camshaft_advertised=bool(seen['28c2ea'][1][11]&8),tooth_count_available=False,transactions=retained),routines={name:dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(code(start,end)).hexdigest())for name,(start,end)in {'checkbox':(0x489f94,0x48a082),'signal_checkbox':(0x479ec4,0x47a0c3),'signal_getter':(0x504d18,0x504d28),'signal_setter':(0x504d28,0x504d94),'capability':(0x507c6c,0x507c8e),'model_predicate':(0x55080c,0x55086c)}.items()})
a.output.write_text(json.dumps(report,indent=2)+'\n');print('Verified249 binding and static coupled RPM routes; retained fitted capability false and canonical unavailable249 response')
