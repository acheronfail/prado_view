#!/usr/bin/env python3
"""Locate published VCL diagnosis event methods without executing the PE.

Match DFM event names against size/address/shortstring method-table entries.
Return all valid candidates rather than assuming globally unique event names.
"""
import argparse
import hashlib
import json
import struct
from collections import Counter
from pathlib import Path

from extract_dfm import extract


def discover(path):
    b = Path(path).read_bytes()
    pe = struct.unpack_from('<I', b, 60)[0]
    count, optional = struct.unpack_from('<H', b, pe+6)[0], struct.unpack_from('<H', b, pe+20)[0]
    base = struct.unpack_from('<I', b, pe+24+28)[0]
    sections = []
    for i in range(count):
        off = pe+24+optional+i*40
        _, rva, size, raw = struct.unpack_from('<IIII', b, off+8)
        flags = struct.unpack_from('<I', b, off+36)[0]
        sections.append((base+rva, raw, size, bool(flags & 0x20000000)))

    def address(offset):
        return next((va+offset-raw for va, raw, size, _ in sections if raw <= offset < raw+size), None)

    def executable(va):
        return any(start <= va < start+size and code for start, _, size, code in sections)

    def file_offset(va):
        return next(raw+va-start for start, raw, size, _ in sections if start <= va < start+size)

    forms = extract(path)
    # The extractor returns metadata, including each form's children/properties.
    form = next(f for f in forms['forms'] if f['class'] == 'TFormDiagnosi')
    events = {}

    def walk(node):
        for prop, value in node['properties'].items():
            if prop.startswith('On') and isinstance(value, str):
                events.setdefault(value, []).append(node['name']+'.'+prop)
        for child in node['children']:
            walk(child)
    walk(form)
    result = {}
    for name, uses in sorted(events.items()):
        needle = bytes([len(name)])+name.encode('ascii')
        start, candidates = 0, []
        while (offset := b.find(needle, start)) >= 0:
            start = offset+1
            if offset < 6:
                continue
            length, target = struct.unpack_from('<HI', b, offset-6)
            if length == len(name)+7 and executable(target):
                candidates.append({'entry_va': hex(address(offset-6)), 'method_va': hex(target)})
        result[name] = {'events': uses, 'candidates': candidates}
    output = {'sha256': hashlib.sha256(b).hexdigest(), 'form': form['class'], 'methods': result}
    masks = {}
    def channel_masks(node):
        if node['name'].startswith('ImageOff') and len(node['name']) == len('ImageOffA'):
            masks[node['name'][-1]] = node['properties'].get('Tag', 0)
        for child in node['children']:
            channel_masks(child)
    channel_masks(form)
    output['gas_substitution_masks'] = masks
    # These numeric language indexes are established by the normal-layout
    # constructor in this exact release, not a generic label numbering scheme.
    if output['sha256'] == '714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433':
        entry = 0x4ffd20 + 27*4
        target = struct.unpack_from('<I', b, file_offset(entry))[0]
        code = b[file_offset(target):file_offset(target)+7]
        if code[:2] != b'\xf6\x80':
            raise ValueError('unexpected feature predicate instruction')
        output['injector_control_feature'] = {'index': 27, 'jump_entry_va': hex(entry), 'target_va': hex(target), 'object_byte_offset': hex(struct.unpack_from('<I', code, 2)[0]), 'mask': code[6]}
        # Decode the enum dispatch from its actual two-level jump table, not
        # from adjacent method addresses or a guessed enum/record equivalence.
        case = b[file_offset(0x509792+0x4e)]
        clear_target = struct.unpack_from('<I',b,file_offset(0x50988a+case*4))[0]
        output['fault_clear'] = {
            'handler_va':'0x4a91f0',
            'handler_prefix_hex':b[file_offset(0x4a91f0):file_offset(0x4a91f0)+24].hex(),
            'vector_helper_va':'0x505724', 'element_write_helper_va':'0x550b1c',
            'normal_record':(0xc2fd40-0xc2fccc)//4,
            'alternate_record':(0xc2fdb0-0xc2fccc)//4,
            'element_indexes':[0,1,2,3,4], 'value':0,
            'reread_after_each_element':True,
            'trailing_enum':78, 'enum_dispatch_case':case,
            'enum_target_va':hex(clear_target),
            'trailing_record':(0xc2fe04-0xc2fccc)//4,
            'trailing_record_width_bytes':1,
            'runtime_table_initializer_va':'0x432874',
            'operating_time_reset_handler_va':'0x4a9290',
            'hardware_validated':False,
        }

        # The installed form publishes editing events, but all seven bodies are
        # return-only stubs. Do not infer writable controls from DFM names alone.
        inert = {
            'ListDiagnosiClick': (0x4aafbc, 'c3'),
            'ListDiagnosiSelectItem': (0x4aafc0, '558bec5dc20400'),
            'ListDiagnosiKeyPress': (0x4aafa8, 'c3'),
            'ListDiagnosiKeyDown': (0x4aafac, '558bec5dc20400'),
            'ComboAzioneChange': (0x4aafd0, 'c3'),
            'ComboAzioneEnter': (0x4aafd4, 'c3'),
            'ComboAzioneKeyDown': (0x4aafc8, '558bec5dc20400'),
        }
        handlers = []
        for name, (va, expected) in inert.items():
            binding = result[name]
            if len(binding['candidates']) != 1 or int(binding['candidates'][0]['method_va'], 16) != va:
                raise ValueError('unexpected per-fault event binding: '+name)
            body = b[file_offset(va):file_offset(va)+len(bytes.fromhex(expected))]
            if body.hex() != expected:
                raise ValueError('per-fault handler is no longer inert: '+name)
            handlers.append({'name':name, 'events':binding['events'], 'method_va':hex(va),
                'body_hex':body.hex(), 'sha256':hashlib.sha256(body).hexdigest(),
                'behaviour':'return-only stub; no calls, branches or ECU/configuration access'})
        output['per_fault_editing'] = {
            'scope':'Published list/response events of this exact installed build; no claim about other builds or product profiles.',
            'finding':'All seven bound per-fault editor handlers are inert. No individual detection/response write workflow is established.',
            'handlers':handlers,
        }

        start = b.index(b'{\r\n    "LBL"')
        language, _ = json.JSONDecoder().raw_decode(b[start:].decode('utf-8', errors='replace'))
        indexes = list(range(233, 242))+list(range(799, 807))+list(range(1024, 1027))
        output['normal_fault_labels'] = [{'bit': i, 'language_index': index, 'key': language['LBL'][index]['id'], 'english': language['LBL'][index]['eng']} for i, index in enumerate(indexes)]
    return output


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('exe')
    parser.add_argument('--output', type=Path)
    parser.add_argument('--editing-only', action='store_true', help='emit only the installed per-fault binding/stub audit')
    parser.add_argument('--capture', type=Path, help='optional verified-transactions.jsonl from the official app')
    args = parser.parse_args()
    evidence = discover(args.exe)
    if args.capture:
        rows = [json.loads(line) for line in args.capture.read_text().splitlines()]
        reads = {}
        for request in ['000202', '08151d', '28032b', '08acb4', '084e56']:
            counts = Counter(row['payload_hex'] for row in rows if row['request_hex'] == request and row['status'] == 0x53)
            reads[request] = dict(counts)
        evidence['captured_control_reads'] = reads
        evidence['captured_other_command12_empty_acks'] = sum(row['request_hex'].startswith('1235') and row['response_hex'] == '530053' for row in rows)
        evidence['captured_fault_clear_write_count'] = sum(row['request_hex'].startswith(('121d', '131d', '114e', '124e')) for row in rows)
        evidence['captured_injector_mask_write_count'] = sum(row['request_hex'].startswith('12ac') for row in rows)
    if args.editing_only:
        evidence = {'sha256':evidence['sha256'], 'form':evidence['form'], **evidence['per_fault_editing']}
    result = json.dumps(evidence, indent=2)+'\n'
    if args.output:
        args.output.write_text(result)
    else:
        print(result, end='')
