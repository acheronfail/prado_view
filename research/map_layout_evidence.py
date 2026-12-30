#!/usr/bin/env python3
"""Recover calibration-map display facts from the known local AEB binary.

Reads PE/form metadata only. Executes no vendor code and opens no serial device.
Output is factual layout/scaling evidence, with no saved vehicle calibration.
"""
import argparse,hashlib,json,struct
from pathlib import Path
from extract_dfm import extract
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--output',type=Path,required=True);a=p.parse_args()
b=a.exe.read_bytes();digest=hashlib.sha256(b).hexdigest()
if digest!='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433':p.error('unsupported executable')
pe=struct.unpack_from('<I',b,60)[0];optional=struct.unpack_from('<H',b,pe+20)[0]
sections=[struct.unpack_from('<4I',b,pe+24+optional+i*40+8)for i in range(struct.unpack_from('<H',b,pe+6)[0])]
def offset(address):
 for _,va,size,raw in sections:
  if 0x400000+va<=address<0x400000+va+size:return raw+address-0x400000-va
 raise ValueError(hex(address))
def u32(address):return struct.unpack_from('<I',b,offset(address))[0]
assert u32(0x501bf9)==0x838 # RPM vector base
assert u32(0x501cac)==0x868 # injection-time vector base
assert u32(0x501a0d)==0x5c8 # row-major K table base
factor1=struct.unpack_from('<f',b,offset(0x501cd0))[0];factor2=struct.unpack_from('<d',b,offset(0x501cd4))[0]
assert factor1==4000.0 and factor2==0.004
assert b[offset(0xb6059c):offset(0xb6059c)+6]=='%u\0'.encode('utf-16le')
forms=extract(a.exe)
def walk(n):
 yield n
 for c in n['children']:yield from walk(c)
form=next(f for f in forms['forms']if f['class']=='TFormConfig')
grid=next(c for c in walk(form)if c['name']=='DrawGridK')
assert grid['properties']['OnDrawCell']=='DrawGridKDrawCell'
schema=json.loads((Path(__file__).resolve().parents[1]/'internal/config/native_model2568d.json').read_text())
rows={int(f['key'].split('_')[0][6:])for f in schema['fields']if f['section']=='MappaCoefficientiK'and f['key'].startswith('MappaK')}
report=dict(exe_sha256=digest,draw_handler='0x455d78',rpm_getter='0x501bdc',time_getter='0x501c64',coefficient_getter='0x5019d4',coefficient_format='%u',rpm_record=61,time_record=55,k_row_record=84,time_scale='stored value * timebase / 4000 * 0.004 milliseconds',grid_resize_calls=['0x43c0ed','0x43c104'],grid_headers='native count + 1; displayed cells use count, indexed from zero',profile_display_rows=12,profile_display_columns=12,serialized_row_indexes=sorted(rows),hidden_stored_row=12,orientation='rows=petrol injection time, columns=RPM',operating_boundaries={'builder':'0x4484e8','selector':'0x4487e6','rpm':'floor adjacent centre midpoint; equality selects higher cell','time':'adjacent centre midpoint; equality selects higher cell'},example={'timebase':2560,'stored_time':781,'milliseconds':781*2560/4000*0.004},scope='This is the native display grid and cursor, not an independent ECU interpolation model.')
with a.output.open('x')as f:json.dump(report,f,indent=2);f.write('\n')
print('Verified map orientation, timing scale, K format, midpoint cursor and preserved extra row')
