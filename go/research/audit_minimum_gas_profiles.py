#!/usr/bin/env python3
"""Audit native core load/read/write across768 ordinary/partial-petrol/minimum-gas-fallback profiles.
Synthetic files only; the native trace helper intercepts every external call.
Layouts establish compatibility, not firmware write acceptance or vehicle behaviour.
"""
import argparse
from concurrent.futures import ThreadPoolExecutor
import configparser
import hashlib
import json
from pathlib import Path
import subprocess
import sys

p = argparse.ArgumentParser(description=__doc__)
p.add_argument('exe', type=Path)
p.add_argument('--baseline', type=Path, required=True)
p.add_argument('--output-dir', type=Path, required=True)
p.add_argument('--workers', type=int, choices=range(1, 5), default=4)
a = p.parse_args()
a.output_dir.mkdir(exist_ok=False)
root = Path(__file__).resolve().parent


def trace_profile(context):
    base, flag2, enabled, partial, fallback = context
    flag2 = flag2 if partial else flag2 | 0x2000
    flag1 = base | 256 if enabled else base
    parser = configparser.ConfigParser(interpolation=None)
    parser.optionxform = str
    parser.read(a.baseline)
    assert parser['Generale']['Centralina'] == 'MODELLO_2568D'
    for key, value in [('Flag1', flag1), ('Flag2', flag2), ('Flag3', 32768 if fallback else 0), ('Flag4', 0)]:
        parser['Generale'][key] = str(value)
    stem = f'flags-{flag1}-{flag2}-{int(fallback)}'
    ini, output = [a.output_dir / (stem + suffix) for suffix in ['.ini', '.json']]
    with ini.open('w') as f:
        parser.write(f)
    result = subprocess.run([sys.executable, str(root / 'trace_native_restore.py'),
                             str(a.exe), str(ini), '--map-profile-audit', '--output', str(output)],
                            capture_output=True, text=True)
    assert result.returncode == 0, (stem, result.stderr[-3000:])
    trace = json.loads(output.read_bytes())
    assert trace['phases'] == [dict(mode=mode, reached_boundary=True, flag1=flag1, flag2=flag2)
                               for mode in [1, 2, 8]]
    assert [w['values'] for w in trace['writes'] if w['record'] == 3] == [[flag1, flag2]]
    assert [w['values'] for w in trace['writes'] if w['record'] == 192] == [[32768 if fallback else 0,0]]
    profile = dict(flag1=flag1, flag2=flag2, monofuel=enabled, partial_petrol=partial,
                   minimum_gas_fallback=fallback,trace_sha256=hashlib.sha256(output.read_bytes()).hexdigest())
    return profile, trace


contexts = [(flag1, flag2, enabled, partial, fallback) for base in [9344, 1152, 1168, 9856, 1664, 1680]
            for flag1 in [base, base & ~128] for flag2 in [1, 9, 129, 137, 257, 265, 385, 393] for enabled in [False, True] for partial in [True, False] for fallback in [False,True]]
with ThreadPoolExecutor(max_workers=a.workers) as executor:
    results = []
    baseline = None
    for profile, trace in executor.map(trace_profile, contexts):
        if baseline is None:
            baseline = trace
        assert trace['reads'] == baseline['reads'] and trace['bindings'] == baseline['bindings']
        assert len(trace['writes']) == len(baseline['writes'])
        for before, after in zip(baseline['writes'], trace['writes']):
            left, right = [{k:v for k,v in w.items() if k!='last_reads'} for w in [before,after]]
            if left != right:
                assert left['record'] == right['record'] and left['record'] in [3,192], (profile,left,right)
                assert {k:v for k,v in left.items() if k!='values'} == {k:v for k,v in right.items() if k!='values'}
        results.append((profile, None))
        if len(results)%32==0:print('Audited',len(results),'of',len(contexts),'core profiles',flush=True)

assert [len(baseline[key]) for key in ['reads','bindings','writes']] == [395,1784,774]
fingerprint=lambda value:hashlib.sha256(json.dumps(value,sort_keys=True,separators=(',',':')).encode()).hexdigest()
previous=json.loads((root/'partial_petrol_profile_evidence.json').read_bytes())
layouts={key:fingerprint(value)for key,value in [('read_descriptors_sha256',baseline['reads']),('file_bindings_sha256',baseline['bindings']),('write_layouts_sha256',[{k:v for k,v in w.items()if k not in ['last_reads','values']}for w in baseline['writes']])]}
assert all(value==previous[key]for key,value in layouts.items())
report = dict(**layouts,exe_sha256=hashlib.sha256(a.exe.read_bytes()).hexdigest(), scope=__doc__,
              profiles=[profile for profile, _ in results], read_descriptors=395,
              file_bindings=1784, write_calls=774,
              trace_tool_sha256=hashlib.sha256((root / 'trace_native_restore.py').read_bytes()).hexdigest())
(a.output_dir / 'evidence.json').write_text(json.dumps(report, indent=2) + '\n')
print('Verified768 profiles:395 reads,1784 bindings,774 writes; only record3/192 values differ')
