#!/usr/bin/env python3
"""Export the native-verified research reset model for the audited application flow."""
import argparse
import hashlib
import json
from pathlib import Path

root = Path(__file__).resolve().parents[1]
p = argparse.ArgumentParser(description=__doc__)
p.add_argument('--output', type=Path, required=True)
a = p.parse_args()
raw = (root / 'research/strategy_presets_model2568d.json').read_bytes()
evidence = json.loads((root / 'research/strategy_presets_matrix_evidence.json').read_bytes())
assert hashlib.sha256(raw).hexdigest() == evidence['model_sha256']
model = json.loads(raw)
assert len(model['presets']) == 30 and len(model['full_group_axis_raw']) == 12
assert all(len(model['common']) + len(x['values']) == 338 for x in model['presets'])
model['scope'] = 'Verified native strategy reset constants; application enforces applicability and reviewed transactions.'
model['source_sha256'] = hashlib.sha256(raw).hexdigest()
a.output.write_text(json.dumps(model, separators=(',', ':')) + '\n')
print('Exported 30 verified strategy reset presets')
