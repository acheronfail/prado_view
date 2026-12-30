#!/usr/bin/env python3
"""Compare native complete-file traces across recovered petrol operating modes.

Requires48 trace_native_restore.py --map-profile-audit reports generated
from the same synthetic configuration, differing only in Flag1/Flag2. No native
code or device I/O executes in this audit. Component defaults are independently
executed by component_defaults.py --petrol-profile-audit.
"""
import argparse
import hashlib
import json
from pathlib import Path


def fingerprint(value):
    return hashlib.sha256(json.dumps(value, sort_keys=True, separators=(',', ':')).encode()).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('traces', type=Path, nargs=48)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    root = Path(__file__).resolve().parent
    inputs = [(path, json.loads(path.read_bytes())) for path in args.traces]
    baseline = inputs[0][1]
    assert len(baseline['reads']) == 395 and len(baseline['bindings']) == 1784
    assert len(baseline['writes']) == 774
    expected = {(flag | extra, diagnosis) for flag in [9344, 1152, 1168]
                for diagnosis in [1, 9, 129, 137, 257, 265, 385, 393] for extra in [0, 512]}
    seen, profiles = set(), []
    for path, trace in inputs:
        phases = trace['phases']
        flags = (phases[0]['flag1'], phases[0]['flag2'])
        assert flags in expected and flags not in seen
        seen.add(flags)
        assert phases == [dict(mode=mode, reached_boundary=True, flag1=flags[0], flag2=flags[1])
                          for mode in [1, 2, 8]]
        assert trace['reads'] == baseline['reads'], ('read descriptors differ', flags)
        assert trace['bindings'] == baseline['bindings'], ('file bindings differ', flags)
        assert len(trace['writes']) == 774
        for index, (left, right) in enumerate(zip(baseline['writes'], trace['writes'])):
            a = {key: value for key, value in left.items() if key != 'last_reads'}
            b = {key: value for key, value in right.items() if key != 'last_reads'}
            if a == b:
                continue
            assert index == 0 and a['record'] == b['record'] == 3, (flags, index)
            assert {key: value for key, value in a.items() if key != 'values'} == {key: value for key, value in b.items() if key != 'values'}
            assert b['values'] == list(flags)
        profiles.append(dict(flag1=flags[0], flag2=flags[1], sensitivity_enabled=not bool(flags[0] & 512),contribution=bool(flags[1]&128),idle_petrol=bool(flags[1]&256),
                             trace_sha256=hashlib.sha256(path.read_bytes()).hexdigest()))
    assert seen == expected
    components = json.loads((root / 'petrol_modes_component_evidence.json').read_bytes())
    previous = json.loads((root / 'map_component_evidence.json').read_bytes())
    assert components['binary_sha256'] == previous['binary_sha256']
    assert components['component_entries'] == previous['component_entries'] == 553
    assert components['entries_sha256'] == previous['entries_sha256']
    assert not components['observed_flag_word_reads']
    assert {(p['flag1'], p['flag2']) for p in components['profiles']} == expected
    assert all(p['entries_sha256'] == previous['entries_sha256'] for p in components['profiles'])
    report = dict(exe_sha256=components['binary_sha256'],
                  scope='Synthetic complete native core file load/read/write under48 MAP/diagnosis/sensitivity/petrol-mode contexts. Read transports preserve seeded values. Only record3 flag values differ; no application/OS/ECU executes. Component default conversion equivalence is separately established for553 entries; arbitrary metadata and physical behavior are not established.',
                  profiles=profiles, read_descriptors=395, read_descriptors_sha256=fingerprint(baseline['reads']),
                  file_bindings=1784, file_bindings_sha256=fingerprint(baseline['bindings']),
                  write_calls=774, write_layouts_sha256=fingerprint([{k: v for k, v in w.items() if k not in ['last_reads', 'values']} for w in baseline['writes']]),
                  component_entries=553, component_entries_sha256=components['entries_sha256'],
                  trace_tool_sha256=hashlib.sha256((root / 'trace_native_restore.py').read_bytes()).hexdigest(),
                  component_tool_sha256=hashlib.sha256((root / 'component_defaults.py').read_bytes()).hexdigest())
    args.output.write_text(json.dumps(report, indent=2) + '\n')
    print('Verified48 profiles:395 reads,1784 bindings,774 writes;553 identical component entries')


if __name__ == '__main__':
    main()
