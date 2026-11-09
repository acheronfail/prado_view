#!/usr/bin/env python3
"""Audit sensor-parent writes against the complete configuration schema.
Reports ordinary dependencies and writes whose native storage does not have a
matching serialized field. This is read-only offline analysis, not ECU access.
"""
import argparse,hashlib,json
from pathlib import Path
p=argparse.ArgumentParser(description=__doc__);p.add_argument('--output',type=Path,required=True);a=p.parse_args()
root=Path(__file__).resolve().parents[1]
matrix=json.loads((root/'research/sensor_change_matrix_evidence.json').read_bytes())
schema=json.loads((root/'internal/config/native_model2568d.json').read_bytes())
bindings=json.loads((root/'research/config_schema_evidence.json').read_bytes())
assert matrix['exe_sha256']==bindings['binary_sha256']==schema['binary_sha256']
lookup={(f['section'],f['key']):f for f in schema['fields']}
known={}
for case in matrix['cases']:
 assert case['kind']in ['reducer','gas']
 expected=(case['old_selector']&224|case['code'])if case['kind']=='reducer'else(case['old_selector']&31|case['code']<<5)
 selector=[w for w in case['writes']if w['record']==134]
 assert len(selector)==1 and selector[0]['value']==expected
 records=known.setdefault(case['kind'],set());records.update(w['record']for w in case['writes'])
 for field in case['changed_fields']:
  assert (field['section'],field['key'])in lookup
# The legacy gas-axis helper uses object1ae4, whereas serialized record158
# uses object2684. Do not equate two buffers solely because the wire ID matches.
serial158=[f for f in schema['fields']if any(s['record']==158 for s in f['sources'])]
assert len(serial158)==12 and all(f['section']=='Iniezione'and f['key'].startswith('CorrSecondaBancata')for f in serial158)
assert all(any(s['record']==158 and s['width']==1 and s['signed'] and s['count']==12 for s in f['sources'])for f in serial158)
record158bindings=[f['file_read_binding']['offset']for f in bindings['native_fields']if f['section']=='Iniezione'and f['key'].startswith('CorrSecondaBancata')]
assert min(record158bindings)==0x2684 and max(record158bindings)==0x26b0
assert all(not(f.get('file_read_binding')and 0x1ae4<=f['file_read_binding']['offset']<=0x1b04)for f in bindings['native_fields'])
gas_cases=[c for c in matrix['cases']if c['kind']=='gas'];assert len(gas_cases)==63
for c in gas_cases:
 legacy=[w for w in c['writes']if w['record']==158]
 assert len(legacy)==9 and [w['index']for w in legacy]==list(range(9))
 assert all(w['width']==1 and not w['signed']for w in legacy)
 assert legacy[0]['value']==0 and legacy[8]['value']==255
capture=json.loads((root/'research/restore_capture_evidence.json').read_bytes())
ack158=next(r for r in capture['bulk_loads'][0]['records']if r['record']==158)
assert ack158['acknowledged']>0
report={'exe_sha256':matrix['exe_sha256'],'matrix_sha256':hashlib.sha256((root/'research/sensor_change_matrix_evidence.json').read_bytes()).hexdigest(),'cases':len(matrix['cases']),'core_records':{k:sorted(v)for k,v in known.items()},'components':{'reducer':{'name':'PreInj_temperaturaGas','record':241,'index':11,'field_offset':'0x228','file_key':'PRERISCALDAMENTO_ADVANCED.TemperaturaGas11','modeled_native_callbacks':['0x551170','0x551144'],'serial_orchestration_verified':False},'gas':{'name':'RifTempRitardoCambio','record':261,'count':6,'field_offset':'0xd8','serial_orchestration_verified':False}},'unresolved_legacy_write':{'record':158,'native_axis_helper':'0x5069d0','native_axis_buffer':'0x1ae4','native_indices':[0,1,2,3,4,5,6,7,8],'native_signed':False,'serialized_buffer':'0x2684','serialized_field':'Iniezione.CorrSecondaBancata0..11','serialized_count':12,'serialized_signed':True,'observed_bulk_load_acknowledged':ack158['acknowledged'],'conclusion':'The gas sensor parent emits nine unsigned axis-shaped writes to a record also used for twelve signed bank corrections in the established serializer. No matching serialized field for the legacy axis buffer is established. Do not map these writes onto bank correction values by record ID alone; resolve the active native path or use an independently verified configuration-based migration that preserves bank corrections.'},'production_status':'Sensor writes remain disabled. Core transition arithmetic is recorded, component orchestration and legacy-record conflict require resolution before extending profile/restore gates.'}
a.output.write_text(json.dumps(report,indent=2)+'\n');print('Audited',len(matrix['cases']),'native transitions; isolated legacy record158 storage conflict')
