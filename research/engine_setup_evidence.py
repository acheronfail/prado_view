#!/usr/bin/env python3
"""Verify the recovered legacy engine controls against the known AEB executable.
Reads code, constants and Delphi form metadata; opens no serial device.
"""
import argparse, hashlib, json, struct
from pathlib import Path
from extract_dfm import extract
p=argparse.ArgumentParser(description=__doc__)
p.add_argument('exe',type=Path);p.add_argument('--output',type=Path,required=True);a=p.parse_args()
b=a.exe.read_bytes();digest=hashlib.sha256(b).hexdigest()
assert digest=='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
pe=struct.unpack_from('<I',b,60)[0];opt=struct.unpack_from('<H',b,pe+20)[0]
sections=[struct.unpack_from('<4I',b,pe+24+opt+i*40+8)for i in range(struct.unpack_from('<H',b,pe+6)[0])]
def offset(address):
 for _,va,size,raw in sections:
  if 0x400000+va<=address<0x400000+va+size:return raw+address-0x400000-va
 raise ValueError(hex(address))
def code(start,end):return b[offset(start):offset(end)]
def walk(n):
 yield n
 for c in n['children']:yield from walk(c)
form=next(f for f in extract(a.exe)['forms']if f['class']=='TFormConfig')
controls={c['name']:c['properties']for c in walk(form)if c['name']in ['ComboAccensione','ComboCilindri','ComboSegnaleGiri']}
expected={3:[1,2,12,0,0,0,0,0],4:[1,2,4,8,0,0,0,0],5:[1,2,12,0,16,32,0,0],6:[1,2,12,0,16,32,192,0],8:[1,2,4,8,16,32,64,128]}
sequences={n:list(struct.unpack_from('<8I',b,offset(0xb90018+(n-2)*32)))for n in expected}
assert sequences==expected
assert struct.unpack_from('<f',b,offset(0x50a968))[0]==1
assert code(0x50729b,0x5072a0)==bytes.fromhex('bf1800b900')
assert code(0x5072d2,0x5072d7)==bytes.fromhex('68b6000000')
assert code(0x50a01d,0x50a026)==bytes.fromhex('81e68000000083e240')
ranges={'cylinder_handler':(0x45c0a8,0x45c282),'rpm_handler':(0x45bfec,0x45c0a8),'strength_handler':(0x453e00,0x453e3c),'cylinder_setter':(0x509fe4,0x50a007),'rpm_setter':(0x50a007,0x50a039),'legacy_sequence_reset':(0x507290,0x5072fe),'strength_setter':(0x504be8,0x504c5c)}
report={'exe_sha256':digest,'controls':controls,'routines':{name:{'start':hex(start),'end':hex(end),'sha256':hashlib.sha256(code(start,end)).hexdigest()}for name,(start,end)in ranges.items()},'cylinder_record':52,'cylinder_encoding':'physical count minus one; only ordinary 3/4/5/6/8 supported','rpm_record':20,'rpm_encoding':{'single_coil':1,'dual_coil':2,'tachometer':'physical cylinder count','tachometer_4':4,'weak_mask':64,'preserved_flag_mask':128},'sequence_record':13,'sequence_table':hex(0xb90018),'sequence_group_masks':sequences,'sequence_outputs':'slot index if corresponding mask is nonzero, otherwise 182','cylinder_dependencies':['update tachometer divider to selected physical count','clear Flag1 bit 0x20 (already clear in supported profile)','reset both legacy sequence rows','clear manufacturer/official flag on mutation'],'scope':'Static native-code and constant evidence. Alternate sequence modes and special encoded cylinder counts are not exposed. Physical harness-to-cylinder order is not inferred.'}
a.output.write_text(json.dumps(report,indent=2)+'\n')
print('Verified engine constants, sequence masks, RPM flags and handler fingerprints')
