#!/usr/bin/env python3
"""Create a public synthetic INI for the isolated native core restore trace.

Uses independently recovered factory defaults plus the known runtime profile.
Contains no saved vehicle values. Never connects to an ECU or starts AEB.
"""
import argparse
import configparser
import gzip
import json
from pathlib import Path

p=argparse.ArgumentParser(description=__doc__)
p.add_argument('--output',type=Path,required=True)
a=p.parse_args()
root=Path(__file__).resolve().parents[1]
native=json.loads((root/'internal/config/native_model2568d.json').read_text())
with gzip.open(root/'internal/config/components_model2568d.json.gz','rt') as f:
    components=json.load(f)
profile=next(x for x in components['profiles'] if x['module']==0)
cfg=configparser.ConfigParser(interpolation=None)
cfg.optionxform=str
for field in native['fields']+profile['fields']:
    section=field['section']
    if section not in cfg:
        cfg[section]={}
    cfg[section][field['key']]=str(field['default'])
cfg['Generale']['Centralina']='MODELLO_2568D'
cfg['Generale']['Flag1']='9344'
cfg['Generale']['Flag2']='137'
cfg['Generale']['DescrizAuto']='SYNTHETIC RESTORE TEST'
with a.output.open('x') as f:
    cfg.write(f)
print('Created synthetic native restore input:',a.output)
