#!/usr/bin/env python3
"""Inventory native AEB read-helper call sites and their local code setup.

This is a conservative static aid, not a decompiler. Unresolved/indirect
arguments stay unresolved. Instruction excerpts allow independent verification.
"""
import argparse
import collections
import hashlib
import json
import re
import subprocess
from pathlib import Path

HELPERS={0x55086c:'scalar_or_vector',0x5508ec:'element_or_matrix_row',0x550980:'matrix_element'}
BASE,END=0xc2fccc,0xc304cc

def table_index(address):
    if BASE<=address<END and (address-BASE)%4==0:
        return ((address-BASE)//4)%256
    return None

def inventory(binary):
    disassembly=subprocess.check_output(['objdump','-d','--x86-asm-syntax=intel',binary],text=True)
    history=collections.deque(maxlen=18)
    registers={}
    calls=[]
    for line in disassembly.splitlines():
        m=re.match(r'\s*([0-9a-f]+):.*?\t(.*)',line)
        if not m:continue
        addr=int(m[1],16)
        ins=m[2].split(' <')[0].strip()
        call=re.fullmatch(r'call\s+(0x[0-9a-f]+)',ins)
        if call:
            target=int(call[1],16)
            if target in HELPERS:
                code=registers.get('edx')
                partial=None
                # These helpers sometimes OR a runtime array length (shifted
                # by 12) with a fixed record table entry. The count does not
                # affect ID/width/signed/array flags. Preserve its uncertainty.
                if code is None and any(re.fullmatch(r'shl\s+edx, 0xc',s) for _,s in history):
                    for _,s in history:
                        source=re.fullmatch(r'or\s+edx, dword ptr \[(0x[0-9a-f]+)\]',s)
                        if source:
                            partial=table_index(int(source[1],16))
                        flags=re.fullmatch(r'or\s+edx, (0x[0-9a-f]+)',s)
                        if flags and partial is not None:
                            partial |= int(flags[1],16)
                calls.append({'address':hex(addr),'operation':HELPERS[target],
                              'encoded_code':code,'known_code_bits':partial,
                              'record_low_byte':(code if code is not None else partial)&255 if code is not None or partial is not None else None,
                              'setup':[f'{a:x} {s}' for a,s in history]})
            for reg in ['eax','ecx','edx']:registers.pop(reg,None)
        else:
            op=re.fullmatch(r'mov\s+(e[a-z]{2}), (0x[0-9a-f]+|e[a-z]{2}|dword ptr \[0x[0-9a-f]+\])',ins)
            if op:
                dst,src=op.groups()
                if src.startswith('0x'):registers[dst]=int(src,16)
                elif src in registers:registers[dst]=registers[src]
                elif src.startswith('dword'):
                    a=int(re.search('0x[0-9a-f]+',src)[0],16)
                    if table_index(a) is not None:registers[dst]=table_index(a)
                    else:registers.pop(dst,None)
                else:registers.pop(dst,None)
            else:
                op=re.fullmatch(r'(or|and|add)\s+(e[a-z]{2}), (0x[0-9a-f]+)',ins)
                if op and op[2] in registers:
                    typ,reg,value=op[1],op[2],int(op[3],16)
                    registers[reg]={'or':lambda x:x|value,'and':lambda x:x&value,'add':lambda x:x+value}[typ](registers[reg])
                elif re.match(r'(mov|lea|xor|pop|sub|inc|dec|shl|shr|sar|imul)\s+(e[a-z]{2})',ins):
                    dst=re.match(r'\w+\s+(e[a-z]{2})',ins)[1]
                    registers.pop(dst,None)
        # Control-flow boundaries prevent values leaking between branches or
        # functions. Branch merging needs a real CFG/decompiler, not a guess.
        if re.match(r'(j\w+|ret)\b',ins):registers.clear()
        history.append((addr,ins))
    return {'binary_sha256':hashlib.sha256(Path(binary).read_bytes()).hexdigest(),
            'method':'direct read-helper call sites, local constant propagation only',
            'calls':calls}

if __name__=='__main__':
    p=argparse.ArgumentParser(description=__doc__);p.add_argument('binary');p.add_argument('--output',required=True)
    p.add_argument('--compact',action='store_true',help='omit instruction excerpts, add parameter metadata')
    a=p.parse_args()
    result=inventory(a.binary)
    if a.compact:
        for c in result['calls']:
            c.pop('setup')
            code=c['encoded_code']
            bits=code if code is not None else c['known_code_bits']
            if bits is not None:
                c.update(serial_code=(bits&255)+(255 if bits&0x10000000 else 0),
                         vector=bool(bits&0x100),width=2 if bits&0x200 else 1,
                         signed=bool(bits&0x400),
                         declared_count=(code>>12)&255 if code is not None else None)
    Path(a.output).write_text(json.dumps(result,indent=2)+'\n')
    print(f"{len(result['calls'])} direct helper calls; {sum(c['encoded_code'] is not None for c in result['calls'])} locally resolved codes")
