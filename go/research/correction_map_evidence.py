#!/usr/bin/env python3
"""Verify correction-map display, without executing entrypoint, UI or transport.
Runs original getters and the RPM heading arithmetic using synthetic caches.
Paint/string routines are inspected, not executed. This proves displayed stored
integers and axes, not ECU fuelling effects, edit bounds or live cursor behaviour.
"""
scope=__doc__
from pathlib import Path
source=Path(__file__).with_name('monofuel_evidence.py').read_text().split('mode_cases=[]')[0]
exec(compile(source,str(Path(__file__).with_name('monofuel_evidence.py')),'exec'))
pure.update([0x501bdc,0x50253c,0x502534,0x501c64])
grid=controls['DrawGridAdatta'];assert grid['ColCount']==7 and grid['RowCount']==13
assert controls['RadioAdatta']['Caption']=='Mappa correzioni'
schema_path=Path(__file__).resolve().parents[1]/'internal/config/native_model2568d.json'
schema=json.loads(schema_path.read_text());fields=[f for f in schema['fields']if any(s['record']==235 for s in f['sources'])]
assert len(fields)==72
for row in range(12):
 for col in range(6):
  f=next(f for f in fields if f['section']=='Sez0005'and f['key']==f'Prt0003{row}_{col}')
  assert f['sources']==[dict(record=235,row=row,column=-1,vector=True,element=col,width=1,signed=True,count=6)]
# Exact signed formatting path: cache getter -> 44d0d0 -> "%i".
assert bytes(u.mem_read(0xb605a2,6))=='%i\0'.encode('utf-16le')
assert bytes(u.mem_read(0x48baa6,5))==b'\xe8'+struct.pack('<i',0x50272c-0x48baab)
assert bytes(u.mem_read(0x48bab0,5))==b'\xe8'+struct.pack('<i',0x44d0d0-0x48bab5)
assert bytes(u.mem_read(0x44d0f1,5))==b'\x68'+struct.pack('<I',0xb605a2)
readbacks=[]
for raw in range(256):
 signed=raw if raw<128 else raw-256
 for row in range(12):
  for col in range(6):
   w(obj+0xfd4+row*24+col*4,signed);before=bytes(u.mem_read(obj,0x8000))
   run(0x50272c,eax=obj,edx=row,ecx=col)
   actual=struct.unpack('<i',struct.pack('<I',u.reg_read(UC_X86_REG_EAX)))[0]
   assert actual==signed and not writes and bytes(u.mem_read(obj,0x8000))==before
 readbacks.append([raw,actual])
w(obj+0x8c8,12);w(obj+0x8cc,12)
headings=[];frame=obj+0x60000
for axis in [[500*(i+1)for i in range(12)],[201+i*301 for i in range(12)],[1+i*2 for i in range(12)]]:
 for i,n in enumerate(axis):w(obj+0x838+i*4,n)
 out=[]
 for c in range(6):
  w(frame-0x40,c+1);u.reg_write(UC_X86_REG_EBP,frame)
  run(0x48b765,ebx=form_addr,end=0x48b791)
  actual=u.reg_read(UC_X86_REG_EDX);assert actual==(axis[c*2]+axis[c*2+1])//2 and not writes;out.append(actual)
 headings.append(dict(axis=axis,headings=out))
result=obj+0x51000;bridge=result+0x100
program=b'\xb8'+struct.pack('<I',obj)+b'\xe8'+struct.pack('<i',0x501c64-(bridge+10))+b'\xdd\x1d'+struct.pack('<I',result)+b'\xc3'
u.mem_write(bridge,program)
times=[]
for i,n in enumerate([0,1,200,781,977,1172,1367,1758,2344,3125,6250,7031]):
 w(obj+0x868+i*4,n);run(bridge,edx=i)
 actual=struct.unpack('<d',u.mem_read(result,8))[0];assert abs(actual-n*0.00256)<1e-10 and not writes;times.append([n,actual])
report=dict(exe_sha256=sha,scope=scope,schema_sha256=hashlib.sha256(schema_path.read_bytes()).hexdigest(),record=235,section='Sez0005',key_pattern='Prt0003{row}_{column}',rows=12,columns=6,signed_readbacks=readbacks,getter_cases=256*72,rpm_cases=headings,time_cases=times,routines={})
for name,start,end in [('grid_paint',0x48b670,0x48bce0),('getter',0x50272c,0x50274a),('signed_format',0x44d0d0,0x44d113),('rpm_header',0x48b765,0x48b791),('time_header',0x48b7cd,0x48b808)]:
 raw=bytes(u.mem_read(start,end-start));report['routines'][name]=dict(start=hex(start),end=hex(end),sha256=hashlib.sha256(raw).hexdigest())
a.output.write_text(json.dumps(report,indent=2)+'\n');print('Verified 18432 signed getter cases, 18 paired RPM headings and 12 native time readbacks')
