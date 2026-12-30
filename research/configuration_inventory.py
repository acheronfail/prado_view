#!/usr/bin/env python3
"""Inventory the installed AEB configuration form without executing the program.

Coverage is an explicit human review in a separate manifest. A control, handler
address, default Visible property or successful read never establishes ECU write
support. Unreviewed declarations remain investigation work, not exclusions.
"""
import argparse
from collections import Counter, defaultdict
import hashlib
import json
from pathlib import Path
import struct

from extract_dfm import extract

EXE_SHA = '714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
INPUTS = {'TCheckBox', 'TNumericEdit', 'TKeyComboBox', 'TRadioButton', 'TTrackBar',
          'TDrawGrid', 'TValueEditEx', 'TStringGrid', 'TComboBox', 'TEdit', 'TMemo',
          'TUpDown', 'TAgasLevUI', 'TAutoCalUI'}
ACTIONS = {'TButton', 'TButtonImage', 'TBitBtn', 'TMenuItem', 'TAction'}
INTERACTIONS = {'OnClick', 'OnDblClick', 'OnKeyPress', 'OnKeyDown', 'OnChange', 'OnSelectCell', 'OnMouseDown', 'OnMouseUp'}
STATUSES = {'implemented', 'partial', 'read_only', 'unreviewed', 'outside_obd'}


def inventory(exe, manifest_path):
    binary = exe.read_bytes()
    if hashlib.sha256(binary).hexdigest() != EXE_SHA:
        raise ValueError('unrecognized AEB executable')
    manifest = json.loads(manifest_path.read_text())
    root = Path(__file__).resolve().parents[1]
    if manifest['exe_sha256'] != EXE_SHA:
        raise ValueError('coverage manifest belongs to a different executable')
    features, refs = {}, {}
    for feature in manifest['features']:
        if feature['status'] not in STATUSES - {'outside_obd', 'unreviewed'}:
            raise ValueError('invalid reviewed status')
        for name in feature['controls']:
            if name in features:
                raise ValueError('duplicate coverage assignment: ' + name)
            features[name] = feature
        for ref in feature['references']:
            path = (root / ref).resolve()
            if not path.is_relative_to(root) or not path.is_file():
                raise ValueError('missing or outside reference: ' + ref)
            refs[ref] = hashlib.sha256(path.read_bytes()).hexdigest()
    pe = struct.unpack_from('<I', binary, 60)[0]
    optional = struct.unpack_from('<H', binary, pe + 20)[0]
    base = struct.unpack_from('<I', binary, pe + 24 + 28)[0]
    sections = []
    for i in range(struct.unpack_from('<H', binary, pe + 6)[0]):
        off = pe + 24 + optional + i * 40
        _, rva, size, raw = struct.unpack_from('<IIII', binary, off + 8)
        flags = struct.unpack_from('<I', binary, off + 36)[0]
        sections.append((base + rva, raw, size, bool(flags & 0x20000000)))

    methods = {}
    def published_method(name):
        if name in methods:
            return
        needle = bytes([len(name)]) + name.encode('ascii')
        start, found = 0, []
        while (at := binary.find(needle, start)) >= 0:
            start = at + 1
            if at < 6:
                continue
            length, target = struct.unpack_from('<HI', binary, at - 6)
            if length != len(name) + 7:
                continue
            for va, raw, size, executable in sections:
                if executable and va <= target < va + size:
                    pos = raw + target - va
                    found.append({'address': hex(target), 'prefix_hex': binary[pos:pos+16].hex()})
        methods[name] = found

    form = next(f for f in extract(exe)['forms'] if f['class'] == 'TFormConfig')
    rows, seen = [], set()
    tabs = []
    def walk(node, ancestors=(), hidden=(), tab=None):
        path = ancestors + (node['name'],)
        props = node['properties']
        if node['class'] == 'TTabSheet':
            tab = node['name']
            tabs.append({'name': tab, 'caption': props.get('Caption', '')})
        if props.get('Visible') is False:
            hidden += ('/'.join(path),)
        if node['class'] in INPUTS | ACTIONS or INTERACTIONS.intersection(props):
            events = {k: v for k, v in props.items() if k.startswith('On') and isinstance(v, str)}
            for event in events.values():
                published_method(event)
            coverage = {'status': 'unreviewed'}
            if any(segment in manifest['obd_path_segments'] for segment in path) or node['name'] in manifest.get('obd_control_names', []):
                coverage = {'status': 'outside_obd', 'reason': 'OBD excluded by the user'}
            if node['name'] in features:
                if coverage['status'] == 'outside_obd':
                    raise ValueError('reviewed control conflicts with OBD exclusion')
                feature = features[node['name']]
                coverage = {k: feature[k] for k in ('id', 'status', 'description', 'references')}
                seen.add(node['name'])
            rows.append({'path': '/'.join(path), 'tab': tab, 'class': node['class'],
                         'kind': 'input_or_grid' if node['class'] in INPUTS else 'action',
                         'name': node['name'], 'caption': props.get('Caption', props.get('EditLabel.Caption', '')),
                         'properties': {k: props[k] for k in ('Value', 'Tag', 'Precision', 'MinValue', 'MaxValue', 'Items.Strings', 'UnitLabel.Caption', 'Action') if k in props},
                         'declared_hidden_paths': list(hidden), 'events': events, 'coverage': coverage})
        for child in node['children']:
            walk(child, path, hidden, tab)
    walk(form)
    missing = set(features) - seen
    if missing:
        raise ValueError('coverage refers to missing controls: ' + ', '.join(sorted(missing)))
    findings = []
    for finding in manifest.get('native_findings', []):
        start, end = int(finding['start'], 16), int(finding['end'], 16)
        match = next(((va, raw) for va, raw, size, executable in sections
                      if executable and va <= start < end <= va + size), None)
        if match is None:
            raise ValueError('native finding outside executable code')
        va, raw = match
        body = binary[raw + start - va:raw + end - va]
        if hashlib.sha256(body).hexdigest() != finding['sha256']:
            raise ValueError('native finding fingerprint changed')
        if start not in {int(candidate['address'], 16) for candidate in methods[finding['event']]}:
            raise ValueError('native finding does not match a published event')
        findings.append(dict(finding, body_hex=body.hex()))
    counts = Counter(row['coverage']['status'] for row in rows)
    by_tab = defaultdict(Counter)
    for row in rows:
        by_tab[row['tab']][row['coverage']['status']] += 1
    return {'exe_sha256': EXE_SHA, 'review_baseline': manifest['review_baseline'],
            'scope': 'Declared input/grid and action classes plus controls with direct interaction events in primary TFormConfig, including hidden ancestors. Embedded frame internals and other forms are not expanded. Counts are declarations, not features, availability, or percentage completion. Published method candidates are retained without assuming global uniqueness or behavior.',
            'coverage_manifest_sha256': hashlib.sha256(manifest_path.read_bytes()).hexdigest(),
            'reference_sha256': dict(sorted(refs.items())), 'counts': dict(sorted(counts.items())),
            'tabs': [dict(tab, counts=dict(sorted(by_tab[tab['name']].items()))) for tab in tabs],
            'outside_tab_counts': dict(sorted(by_tab[None].items())),
            'methods': dict(sorted(methods.items())), 'native_findings': findings, 'controls': rows}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('exe', type=Path)
    parser.add_argument('--coverage', type=Path, default=Path(__file__).with_name('configuration_coverage.json'))
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    report = inventory(args.exe, args.coverage)
    args.output.write_text(json.dumps(report, separators=(',', ':'), ensure_ascii=False) + '\n')
    print('Inventoried', len(report['controls']), 'configuration declarations across', len(report['tabs']), 'tabs:', report['counts'])


if __name__ == '__main__':
    main()
