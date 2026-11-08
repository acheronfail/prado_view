#!/usr/bin/env python3
"""Extract Delphi binary form metadata from a local PE without executing it."""
import argparse
import hashlib
import json
import math
import struct
from pathlib import Path


class Reader:
    def __init__(self, data, offset):
        self.data, self.pos = data, offset

    def take(self, n):
        if n < 0 or n > len(self.data) - self.pos:
            raise ValueError(f"invalid length {n} at {self.pos:x}")
        v = self.data[self.pos:self.pos+n]
        self.pos += n
        return v

    def num(self, fmt):
        return struct.unpack(fmt, self.take(struct.calcsize(fmt)))[0]

    def string(self):
        return self.take(self.num('<B')).decode('cp1252')

    def value(self):
        kind = self.num('<B')
        if kind in (0, 13): return None
        if kind == 1:
            values = []
            while self.data[self.pos] != 0: values.append(self.value())
            self.pos += 1
            return values
        if kind in (2,3,4,15,16,17,19,21):
            v = self.num({2:'<b',3:'<h',4:'<i',15:'<f',16:'<q',17:'<d',19:'<q',21:'<d'}[kind])
            return v / 10000 if kind == 16 else v
        if kind == 5:
            mantissa, exponent = struct.unpack('<QH', self.take(10))
            sign = -1 if exponent & 0x8000 else 1
            exp = exponent & 0x7fff
            if exp == 0x7fff: return str(sign * math.inf)
            return sign * math.ldexp(mantissa / 2**63, (exp or 1)-16383)
        if kind in (6,7): return self.string()
        if kind in (8,9): return kind == 9
        if kind == 10:
            b = self.take(self.num('<I'))
            return {'binary_bytes':len(b)}
        if kind == 11:
            values = []
            while True:
                s = self.string()
                if not s: return values
                values.append(s)
        if kind in (12,18,20):
            length = self.num('<I')
            return self.take(length*(2 if kind == 18 else 1)).decode('utf-16le' if kind == 18 else ('utf-8' if kind == 20 else 'cp1252'))
        if kind == 14:
            values = []
            while self.data[self.pos] != 0:
                if self.num('<B') != 1: raise ValueError('collection item is not a list')
                values.append(self.properties())
            self.pos += 1
            return values
        raise ValueError(f'unknown value type {kind} at {self.pos-1:x}')

    def properties(self):
        props = {}
        while True:
            name = self.string()
            if not name: return props
            props[name] = self.value()

    def component(self):
        offset = self.pos
        if self.data[self.pos] & 0xf0 == 0xf0:
            flags = self.num('<B') & 0xf
            if flags & 2: self.value()
        cls = self.string()
        name = self.string()
        props = self.properties()
        children = []
        while self.data[self.pos] != 0: children.append(self.component())
        self.pos += 1
        return {'class':cls,'name':name,'file_offset':hex(offset),'properties':props,'children':children}


def extract(path):
    data = Path(path).read_bytes()
    forms, errors, ignored = [], [], []
    offset = 0
    while True:
        offset = data.find(b'TPF0', offset)
        if offset < 0: break
        try:
            component = Reader(data,offset+4).component()
            if component['class']:
                forms.append(component)
            else:
                # The runtime also embeds the literal signature followed by
                # zero bytes. It is a string constant, not an empty form.
                ignored.append(hex(offset))
        except (ValueError,IndexError,UnicodeError,struct.error) as e: errors.append({'offset':hex(offset),'error':str(e)})
        offset += 4
    return {'sha256':hashlib.sha256(data).hexdigest(),'forms':forms,'errors':errors,
            'ignored_signatures':ignored}


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('binary')
    parser.add_argument('--output',help='full parsed form metadata JSON')
    parser.add_argument('--catalog',help='only protocol/data field metadata JSON')
    args = parser.parse_args()
    result = extract(args.binary)
    if not args.output and not args.catalog:
        parser.error('provide --output and/or --catalog')
    if args.output:
        Path(args.output).write_text(json.dumps(result,indent=2,ensure_ascii=False)+'\n')
    if args.catalog:
        keep = {'DataLength','DataMask','SerialCode','Signed','Transformation',
                'MeasureUnit','Precision','ReadOnly','TimeInterval','Offset',
                'Active','Coeffs','OnConvertToUser','OnConvertToEcu','Type',
                'RowIndex','ColIndex','ArrayDimension','FileSection','FileKeyName',
                'RowCount','ColCount','DefaultValue','OldReadFileMode',
                'ValueMin','ValueMax','OnGetData','OnSetData','StoreUserValue'}
        def walk(component):
            yield component
            for child in component['children']:
                yield from walk(child)
        rows = []
        for form in result['forms']:
            for c in walk(form):
                if c['class'] in {'TAebNumber','TAebVector','TAebMatrix','TAebPacketData'}:
                    rows.append({'form':form['name'],'name':c['name'],
                                 'class':c['class'],'file_offset':c['file_offset'],
                                 'properties':{k:v for k,v in c['properties'].items() if k in keep}})
        Path(args.catalog).write_text(json.dumps({'binary_sha256':result['sha256'],
                                                'components':rows},indent=2)+'\n')
    print(f"{len(result['forms'])} forms, {len(result['errors'])} parse errors")
