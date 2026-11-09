#!/usr/bin/env python3
"""Audit native core file load/read/write with valve preactivation on and off.
Synthetic input only; trace_native_restore.py intercepts all external calls.
This verifies layouts, not firmware support or physical valve operation.
"""
import argparse, configparser, hashlib, json, subprocess, sys
from pathlib import Path

p = argparse.ArgumentParser(description=__doc__)
p.add_argument('exe', type=Path)
p.add_argument('--baseline', type=Path, required=True)
p.add_argument('--output-dir', type=Path, required=True)
a = p.parse_args()
a.output_dir.mkdir(exist_ok=False)
root = Path(__file__).resolve().parent
traces, profiles = [], []
for base in [9344, 1152, 1168, 9856, 1664, 1680]:
    for enabled in [True, False]:
        c = configparser.ConfigParser(interpolation=None)
        c.optionxform = str
        c.read(a.baseline)
        assert c['Generale']['Centralina'] == 'MODELLO_2568D'
        flag1 = base if enabled else base & ~128
        for key, value in [('Flag1', flag1), ('Flag2', 137), ('Flag3', 0), ('Flag4', 0)]:
            c['Generale'][key] = str(value)
        stem = f'flag1-{flag1}'
        ini, dest = [a.output_dir / (stem + suffix) for suffix in ['.ini', '.json']]
        with ini.open('w') as f:
            c.write(f)
        result = subprocess.run([sys.executable, str(root / 'trace_native_restore.py'),
                                 str(a.exe), str(ini), '--map-profile-audit', '--output', str(dest)],
                                capture_output=True, text=True)
        assert result.returncode == 0, result.stderr[-5000:]
        trace = json.loads(dest.read_bytes())
        assert trace['phases'] == [dict(mode=mode, reached_boundary=True, flag1=flag1, flag2=137)
                                   for mode in [1, 2, 8]]
        assert [w['values'] for w in trace['writes'] if w['record'] == 3] == [[flag1, 137]]
        traces.append(trace)
        profiles.append(dict(flag1=flag1, flag2=137, enabled=enabled,
                             trace_sha256=hashlib.sha256(dest.read_bytes()).hexdigest()))
        print('Traced', stem, flush=True)
first = traces[0]
assert [len(first[k]) for k in ['reads', 'bindings', 'writes']] == [395, 1784, 774]
for profile, trace in zip(profiles, traces):
    assert trace['reads'] == first['reads'] and trace['bindings'] == first['bindings']
    assert len(trace['writes']) == len(first['writes'])
    for before, after in zip(first['writes'], trace['writes']):
        x, y = [{k: v for k, v in w.items() if k != 'last_reads'} for w in [before, after]]
        if x != y:
            assert x['record'] == y['record'] == 3
            assert {k: v for k, v in x.items() if k != 'values'} == {k: v for k, v in y.items() if k != 'values'}
report = dict(exe_sha256=hashlib.sha256(a.exe.read_bytes()).hexdigest(), scope=__doc__,
              profiles=profiles, read_descriptors=395, file_bindings=1784, write_calls=774,
              trace_tool_sha256=hashlib.sha256((root / 'trace_native_restore.py').read_bytes()).hexdigest())
(a.output_dir / 'evidence.json').write_text(json.dumps(report, indent=2) + '\n')
print('Verified twelve profiles: only record3 values differ')
