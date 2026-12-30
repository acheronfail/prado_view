#!/usr/bin/env python3
"""Recover AEB's injector-map database and compatibility index as static data.
No executable code runs and no vehicle files are read.
"""
import argparse,configparser,hashlib,json,struct,xml.etree.ElementTree as ET
from pathlib import Path
p=argparse.ArgumentParser(description=__doc__);p.add_argument('exe',type=Path);p.add_argument('--output',required=True,type=Path);a=p.parse_args()
if a.output.exists():p.error('output already exists')
b=a.exe.read_bytes();digest=hashlib.sha256(b).hexdigest()
assert digest=='714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
pe=struct.unpack_from('<I',b,60)[0];o=pe+24;s=o+struct.unpack_from('<H',b,pe+20)[0];sections=[struct.unpack_from('<4I',b,s+i*40+8)for i in range(struct.unpack_from('<H',b,pe+6)[0])]
def offset(rva):
 for _,v,n,r in sections:
  if v<=rva<v+n:return r+rva-v
 raise ValueError(hex(rva))
base=offset(struct.unpack_from('<I',b,o+112)[0]);resources={}
def walk(at,path):
 nn,ni=struct.unpack_from('<2H',b,base+at+12)
 for i in range(nn+ni):
  ident,target=struct.unpack_from('<2I',b,base+at+16+i*8)
  if ident&0x80000000:
   pos=base+(ident&0x7fffffff);n=struct.unpack_from('<H',b,pos)[0];ident=b[pos+2:pos+2+n*2].decode('utf-16le')
  if target&0x80000000:walk(target&0x7fffffff,path+[ident])
  elif path[0]==10 and path[1]in ['INJ_DB_KMAP','XML_DB_INJ_INDEX']:
   r,n,_,_=struct.unpack_from('<4I',b,base+target);assert path[1]not in resources;resources[path[1]]=b[offset(r):offset(r)+n]
walk(0,[])
cfg=configparser.ConfigParser(interpolation=None);cfg.optionxform=str;cfg.read_string(resources['INJ_DB_KMAP'].decode('cp1252'))
index=ET.fromstring(resources['XML_DB_INJ_INDEX']);maps=[]
for node in list(index.find('map_list'))+list(index.find('map_default')):
 name=node.attrib['m_name'];assert name in cfg
 grid=[]
 for row in range(13):
  entries=[cfg[name].get(f'MappaK{row}_{col}')for col in range(12)]
  if row==12 and all(x is None for x in entries):break
  assert all(x is not None and 0<=int(x)<=255 for x in entries)
  grid.append([int(x)for x in entries])
 assert len(cfg[name])==len(grid)*12
 maps.append({'name':name,'fuel':node.attrib['fuel'].lower(),'injector_codes':[int(c.attrib['id_inj'])for c in node.findall('compatible_inj/inj')],'rows':grid})
assert len(maps)==8
report={'exe_sha256':digest,'resource_sha256':{k:hashlib.sha256(v).hexdigest()for k,v in resources.items()},'index_lookup':'0x420664','map_loader':'0x4202f0','preset_custom_map':'0x5512b0','orientation':'13 stored rows by 12 RPM columns; most database maps specify only the 12 displayed rows','missing_row':'Native INI loader passes -1 as its missing-key default (42040e). Follow the caller sentinel handling before implementing preset application; do not assume zero or preservation.','maps':maps,'scope':'Extracted factory maps and compatibility index only. Full injector selection also resets resource defaults, applies electrical parameters and dependent settings.'}
a.output.write_text(json.dumps(report,indent=2)+'\n');print('Verified',len(maps),'factory maps and their injector/fuel compatibility index')
