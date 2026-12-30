#!/usr/bin/env python3
"""Probe legacy AutoCal control flow in the hash-checked installed AEB binary.

Executes bounded handler slices with synthetic objects. Every call is intercepted;
no native entrypoint, serial, GUI, OS, sleep or reconnection code executes.
EXE transport calls and DLL serialization are independently probed. Hardware ACK
semantics, errors and capability selection remain unproved.
"""
import argparse
import hashlib
import json
import struct
from pathlib import Path

from capstone import Cs, CS_ARCH_X86, CS_MODE_32, CS_OP_IMM
from unicorn import Uc, UC_ARCH_X86, UC_MODE_32, UC_HOOK_CODE
from unicorn.x86_const import (
    UC_X86_REG_EAX, UC_X86_REG_EBX, UC_X86_REG_ECX, UC_X86_REG_EDX,
    UC_X86_REG_EBP, UC_X86_REG_ESP, UC_X86_REG_EIP, UC_X86_REG_EDI, UC_X86_REG_ESI,
)

p = argparse.ArgumentParser(description=__doc__)
p.add_argument('exe', type=Path)
p.add_argument('--output', type=Path, required=True)
p.add_argument('--dll', type=Path, required=True)
a = p.parse_args()
b = a.exe.read_bytes()
sha = hashlib.sha256(b).hexdigest()
assert sha == '714d5a3c80e8d66eb20cda987a678b6d271496dde37b1f48a14cdc842a5c3433'
pe = struct.unpack_from('<I', b, 60)[0]
opt = struct.unpack_from('<H', b, pe + 20)[0]
sections = [struct.unpack_from('<4I', b, pe + 24 + opt + i * 40 + 8)
            for i in range(struct.unpack_from('<H', b, pe + 6)[0])]

def code(address, length):
    for _, rva, size, raw in sections:
        if 0x400000 + rva <= address and address + length <= 0x400000 + rva + size:
            offset = raw + address - 0x400000 - rva
            return b[offset:offset + length]
    raise ValueError(hex(address))

u = Uc(UC_ARCH_X86, UC_MODE_32)
u.mem_map(0x400000, 0x1200000)
u.mem_map(0x3000000, 0x100000)
u.mem_map(0x4000000, 0x100000)
for _, rva, size, raw in sections:
    u.mem_write(0x400000 + rva, b[raw:raw + size])
obj, ecu, bp = 0x3000000, 0x3010000, 0x4080000

def w(address, value):
    u.mem_write(address, struct.pack('<I', value & 0xffffffff))

def r(address):
    return struct.unpack('<I', u.mem_read(address, 4))[0]

# Synthetic global owner -> ECU -> connection -> transport -> vtable.
w(0xc2ee28, ecu + 0x8000)
w(ecu + 0x8000, ecu)
w(ecu + 0x6c, ecu + 0x1000)
w(ecu + 0x1040, ecu + 0x2000)
w(ecu + 0x2000, ecu + 0x3000)
w(0xc2eeec, ecu + 0x8010)
w(ecu + 0x8010, ecu + 0x4000)
w(obj + 0x4a0, ecu + 0x5000)
w(ecu + 0x5000, ecu + 0x6000)
md = Cs(CS_ARCH_X86, CS_MODE_32)
md.detail = True
cache, events = {}, []
send_ok, boundary, stopped = True, 0, False
helper_mode = False
text_mode = False
fault_mode = False
text_bindings = {}
helper_case = {}
helper_tick = 0
helper_connect_index = 0
helper_ready_index = 0

def helper_call(address, ins):
    global helper_tick, helper_connect_index, helper_ready_index
    esp = u.reg_read(UC_X86_REG_ESP)
    if address in [0x50b7fe, 0x50b82e, 0x50b890]:
        events.append(dict(kind='protocol_slot', slot={0x50b7fe: '0x8c', 0x50b82e: '0x60', 0x50b890: '0x64'}[address]))
    elif address in [0x50b83d, 0x50b865]:
        sequence = helper_case['connect']
        value = sequence[min(helper_connect_index, len(sequence)-1)]
        helper_connect_index += 1
        events.append(dict(kind='connect_attempt', accepted=value))
        u.reg_write(UC_X86_REG_EAX, int(value))
    else:
        assert ins.operands[0].type == CS_OP_IMM, (hex(address), ins.op_str)
        target = ins.operands[0].imm
        if target == 0x50b8d0:
            return  # Execute the readiness loop itself, all nested I/O trapped.
        if target == 0xb48ec8:
            delay = r(esp)
            helper_tick += delay
            events.append(dict(kind='sleep', milliseconds=delay))
            u.reg_write(UC_X86_REG_ESP, esp+4)
        elif target == 0xb48d06:
            u.reg_write(UC_X86_REG_EAX, helper_tick)
        elif target == 0x55086c:
            sequence = helper_case['ready']
            value = sequence[min(helper_ready_index, len(sequence)-1)]
            helper_ready_index += 1
            events.append(dict(kind='readiness_read', descriptor=u.reg_read(UC_X86_REG_EDX), value=value))
            w(u.reg_read(UC_X86_REG_ECX), value)
        elif target == 0x7dfb80:
            enabled = u.reg_read(UC_X86_REG_EDX) & 255
            u.mem_write(u.reg_read(UC_X86_REG_EAX)+0x50, bytes([enabled]))
            events.append(dict(kind='timer', enabled=bool(enabled)))
        else:
            raise AssertionError((hex(address), hex(target)))
    u.reg_write(UC_X86_REG_EIP, address+ins.size)

def hook(u, address, size, _):
    global stopped
    if address == boundary:
        stopped = True
        u.emu_stop()
        return
    ins = cache.get(address)
    if ins is None:
        ins = next(md.disasm(bytes(u.mem_read(address, size)), address))
        cache[address] = ins
    if ins.mnemonic != 'call':
        return
    if helper_mode:
        helper_call(address, ins)
        return
    if text_mode or fault_mode:
        assert ins.operands[0].type == CS_OP_IMM, (hex(address), ins.op_str)
        target = ins.operands[0].imm
        esp = u.reg_read(UC_X86_REG_ESP)
        if target == 0x4046e8:
            u.reg_write(UC_X86_REG_EAX, r(esp))
        elif target == 0x8d795c and text_mode:
            index = r(esp+8)
            w(r(esp), index)
            events.append(dict(kind='language_lookup', index=index))
        elif target == 0xae145c:
            if text_mode:
                destination, source = r(esp), r(esp+4)
                w(destination, r(source))
                text_bindings[destination-obj] = r(source)
        elif target == 0xae148c and fault_mode:
            offset = r(esp+8)-obj
            assert offset in text_bindings
            events.append(dict(kind='fault_message', offset=hex(offset), index=text_bindings[offset]))
        elif target == 0xae1438:
            pass
        else:
            raise AssertionError((hex(address), hex(target)))
        u.reg_write(UC_X86_REG_EIP, address+size)
        return
    esp = u.reg_read(UC_X86_REG_ESP)
    if address in [0x4e24c7, 0x4e25f0, 0x4dfc3e]:
        count = r(esp)
        assert count == 2
        events.append(dict(kind='transport', operation=u.reg_read(UC_X86_REG_EDX),
                           buffer=bytes(u.mem_read(u.reg_read(UC_X86_REG_ECX), count)).hex(),
                           outgoing_length=r(r(esp + 4)), reply_capacity=count))
        u.reg_write(UC_X86_REG_ESP, esp + 8)
        u.reg_write(UC_X86_REG_EAX, int(send_ok))
    elif address in [0x4e2598, 0x4e265f, 0x4dfbf5, 0x4dfcb2, 0x4dfcf6]:
        pass  # UI enable method, deliberately not executed.
    else:
        assert ins.operands[0].type == CS_OP_IMM, (hex(address), ins.op_str)
        target = ins.operands[0].imm
        assert target in [0x79dbdc, 0x732148, 0x8b9a0c, 0x85d4a4,
                          0xb48ec8, 0x50b7e8, 0x54e274, 0x4fc004, 0x732298,
                          0x50c138], (hex(address), hex(target))
        if target == 0xb48ec8:
            events.append(dict(kind='sleep', milliseconds=r(esp)))
            u.reg_write(UC_X86_REG_ESP, esp + 4)  # stdcall Sleep
        elif target == 0x50b7e8:
            events.append(dict(kind='reconnect_helper', timeout=r(esp + 4)))
        elif target == 0x50c138:
            events.append(dict(kind='configuration_helper', arguments=[r(esp + i * 4) for i in range(7)]))
        elif target == 0x4fc004:
            events.append(dict(kind='clear_internal_flag_helper'))
        elif target == 0x79dbdc:
            events.append(dict(kind='progress', value=u.reg_read(UC_X86_REG_EDX)))
        u.reg_write(UC_X86_REG_EAX, 1)
    u.reg_write(UC_X86_REG_EIP, address + size)

u.hook_add(UC_HOOK_CODE, hook)

def run(start, end):
    global boundary, stopped
    boundary, stopped = end, False
    u.reg_write(UC_X86_REG_EBP, bp)
    u.reg_write(UC_X86_REG_ESP, bp - 0x400)
    u.reg_write(UC_X86_REG_EBX, obj)
    u.emu_start(start, end + 1, count=10000)
    assert stopped, hex(u.reg_read(UC_X86_REG_EIP))

controls = []
for state in [0, 1, 2]:
    for send_ok in [False, True]:
        w(obj + 0x6a8, state)
        events.clear()
        # Failure branches into message construction: stop before that code.
        run(0x4e2484, 0x4e24d1 if state != 1 and not send_ok else 0x4e269e)
        after = r(obj + 0x6a8)
        expected_op = 0x15 if state == 1 else 0x13
        assert events[0] == dict(kind='transport', operation=expected_op,
                                 buffer='3030', outgoing_length=0, reply_capacity=2)
        assert after == (0 if state == 1 else 1 if send_ok else state)
        if state == 1:
            assert dict(kind='sleep', milliseconds=3000) in events
            assert dict(kind='reconnect_helper', timeout=20000) in events
            assert dict(kind='clear_internal_flag_helper') in events
        controls.append(dict(before_state=state, transport_ok=send_ok,
                             after_state=after, events=list(events)))

# Execute the complete legacy completion branch, with all its helper calls
# intercepted. AEB ignores finalise failure here; this is not verified success.
completion = []
w(obj, ecu + 0x7000)
for send_ok in [False, True]:
    w(obj + 0x6a8, 1)
    events.clear()
    run(0x4dfbd0, 0x4dfd06)
    assert r(obj + 0x6a8) == 2
    assert [e['value'] for e in events if e['kind'] == 'progress'] == [95, 100]
    transport = next(e for e in events if e['kind'] == 'transport')
    assert transport['operation'] == 0x12 and transport['outgoing_length'] == 1
    assert transport['buffer'].startswith('00')
    assert [e['milliseconds'] for e in events if e['kind'] == 'sleep'] == [3000, 1000]
    assert next(e for e in events if e['kind'] == 'configuration_helper')['arguments'][1] == 2
    completion.append(dict(finalise_transport_ok=send_ok, after_state=2, events=list(events)))

# Execute the native language binding slice with integer tokens in place of
# allocated UnicodeStrings, then independently execute every generic error mask.
# Localization/formatting helpers are modeled, not executed; branch code is real.
text_mode = True
u.reg_write(UC_X86_REG_EDI, 0xc2ee28)
u.reg_write(UC_X86_REG_ESI, 0x3030000)
events.clear()
run(0x4e533c, 0x4e5725)
text_mode = False
expected_bindings = {0x754:406, 0x758:407, 0x75c:408, 0x760:409,
                     0x764:410, 0x768:411, 0x76c:469, 0x770:470,
                     0x774:549, 0x7b0:902, 0x7b4:903}
assert text_bindings == expected_bindings
language_start = b.index(b'{\r\n    "LBL"')
language, _ = json.JSONDecoder().raw_decode(b[language_start:].decode('utf8', errors='replace'))
fault_messages = []
for mask, offset in [(4,0x758),(8,0x75c),(2,0x760),(1,0x764),
                     (16,0x768),(32,0x76c),(64,0x770)]:
    index = text_bindings[offset]
    label = language['LBL'][index]
    fault_messages.append(dict(mask=mask, field_offset=hex(offset),
                               language_index=index, key=label['id'], english=label['eng']))
fault_cases = []
fault_mode = True
for mask in range(256):
    u.mem_write(bp-0x14f, bytes([mask]))
    events.clear()
    run(0x4e070f, 0x4e09ee)
    indexes = [event['index'] for event in events]
    assert indexes == [v['language_index'] for v in fault_messages if mask & v['mask']]
    fault_cases.append(dict(mask=mask, language_indexes=indexes))
fault_mode = False

# Two independently available capability predicates in the advanced UI path.
# These only establish their input bits, not the full choice of workflow.
capabilities = []
for address, mask in [(0x507abc, 8), (0x507b04, 64)]:
    for available in [False, True]:
        for bit in [False, True]:
            u.mem_write(ecu + 0x2440, bytes([int(available)]))
            w(ecu + 0x23ec, mask if bit else 0)
            w(bp - 0x400, 0x300f000)
            w(bp - 0x3fc, ecu)
            boundary, stopped = 0x300f000, False
            u.reg_write(UC_X86_REG_ESP, bp - 0x400)
            u.emu_start(address, boundary + 1, count=100)
            assert stopped
            actual = bool(u.reg_read(UC_X86_REG_EAX))
            assert actual == (available and bit)
            capabilities.append(dict(method=hex(address), available=available,
                                     mask=mask, bit=bit, result=actual))

# Execute the nested reconnect/readiness helpers with mocked protocol and time.
# The refresh-named helper is only a local flag reset, proved independently.
reconnect_cases = []
helper_mode = True
w(ecu + 0x68, ecu + 0x7000)
w(0xc2fcd4, 2)
for helper_case in [
        dict(name='immediate', connect=[True], ready=[172], timer=False, expected=True),
        dict(name='delayed_connect', connect=[False, False, True], ready=[172], timer=True, expected=True),
        dict(name='delayed_ready', connect=[True], ready=[0, 0, 172], timer=True, expected=True),
        dict(name='never_connect', connect=[False], ready=[172], timer=True, expected=False),
        dict(name='never_ready', connect=[True], ready=[0], timer=False, expected=False)]:
    helper_tick, helper_connect_index, helper_ready_index = 0, 0, 0
    events.clear()
    u.mem_write(ecu + 0x7050, bytes([int(helper_case['timer'])]))
    sp = bp - 0x400
    w(sp, 0x300f000)
    w(sp+4, ecu)
    w(sp+8, 20000)
    boundary, stopped = 0x300f000, False
    u.reg_write(UC_X86_REG_ESP, sp)
    u.emu_start(0x50b7e8, boundary+1, count=50000)
    assert stopped
    result = bool(u.reg_read(UC_X86_REG_EAX) & 255)
    assert result == helper_case['expected']
    assert bool(u.mem_read(ecu + 0x7050, 1)[0]) == helper_case['timer']
    assert helper_tick == (20800 if helper_case['name']=='never_connect' else
                           30800 if helper_case['name']=='never_ready' else
                           1800 if helper_case['name'] in ['delayed_connect','delayed_ready'] else 800)
    reconnect_cases.append(dict(**helper_case, result=result, elapsed_ms=helper_tick, events=list(events)))
helper_mode = False
for before in [0, 1, 255]:
    u.mem_write(ecu + 0x37e0, bytes([before]))
    w(bp - 0x400, 0x300f000)
    w(bp - 0x3fc, ecu)
    boundary, stopped = 0x300f000, False
    u.reg_write(UC_X86_REG_ESP, bp - 0x400)
    u.emu_start(0x4fc004, boundary+1, count=100)
    assert stopped and u.mem_read(ecu + 0x37e0, 1) == b'\0'

# Native normal-stage progress calculation; terminal stage12 is a separate
# branch (95%, finalise, reconnect, refresh, 100%), not this normal path.
progress = []
for stage in range(12):
    u.mem_write(bp - 0x150, bytes([stage]))
    events.clear()
    run(0x4e06b5, 0x4e06dc)
    assert events == [dict(kind='progress', value=stage * 100 // 13)]
    progress.append(dict(stage=stage, percent=events[0]['value']))

targets = list(struct.unpack('<13I', code(0x4dfa38, 52)))
assert targets == [0x4dfa6c, 0x4dfa6c, 0x4dfa82, 0x4dfad8,
                   *([0x4dfb8e] * 6), 0x4dfba4, 0x4dfbba, 0x4dfbd0]
# The eligibility helper refreshes the ten-byte vector217 cache. Native enum
# 217/row0 reads cache0; FormShow tests its low bit before selecting advanced UI.
assert (0xc30030 - 0xc2fccc) // 4 == 217
assert code(0x54e2a9, 6) == bytes.fromhex('8b153000c300')
assert code(0x54e2af, 6) == bytes.fromhex('81ca00a10000')
assert code(0x509648, 7) == bytes.fromhex('8b94b380270000')
assert code(0x4dd8e1, 2) == bytes.fromhex('a801')
# Check the poll selector, buffer length, error check and finalise selector.
assert code(0x4df8bd, 2) == b'\x6a\x05'
assert code(0x4df8cd, 5) == bytes.fromhex('ba14000000')
assert code(0x4dfa14, 7) == bytes.fromhex('80bdb1feffff00')
assert code(0x4dfc2f, 5) == bytes.fromhex('ba12000000')
assert code(0x4dfbe1, 5) == bytes.fromhex('ba5f000000')
assert code(0x4dfc94, 5) == bytes.fromhex('ba64000000')

ranges = {'basic_handler_slice': (0x4e2484, 0x4e269e),
          'status_poll_and_dispatch': (0x4df862, 0x4dfa38),
          'completion': (0x4dfbd0, 0x4dfd06),
          'normal_progress': (0x4e06b5, 0x4e06dc),
          'advanced_predicate': (0x507abc, 0x507ade),
          'stage3_detail_predicate': (0x507b04, 0x507b26),
          'reconnect_helper': (0x50b7e8, 0x50b8cd),
          'readiness_helper': (0x50b8d0, 0x50b93d),
          'clear_internal_flag_helper': (0x4fc004, 0x4fc013),
          'language_bindings': (0x4e533c, 0x4e5725),
          'generic_fault_dispatch': (0x4e070f, 0x4e09ee)}
# Independently execute the protocol DLL serializer slice. The pointer on the
# stack is IN/OUT length; the other stack argument is reply capacity. Thus the
# ASCII '00' initialization above is not an outgoing payload for start/poll/stop.
db = a.dll.read_bytes()
dsha = hashlib.sha256(db).hexdigest()
assert dsha == '6bb0792f5b0e97ef6a8ad7dbdaad86b208a59bfa34bcc9234da0b0fe7354f55b'
dp = struct.unpack_from('<I', db, 60)[0]
do = struct.unpack_from('<H', db, dp + 20)[0]
ds = [struct.unpack_from('<4I', db, dp + 24 + do + i * 40 + 8)
      for i in range(struct.unpack_from('<H', db, dp + 6)[0])]
du = Uc(UC_ARCH_X86, UC_MODE_32)
du.mem_map(0x400000, 0x500000)
du.mem_map(0x3000000, 0x100000)
du.mem_map(0x4000000, 0x100000)
for _, rva, size, raw in ds:
    du.mem_write(0x400000 + rva, db[raw:raw + size])
def dw(address, value):
    du.mem_write(address, struct.pack('<I', value))
def dr(address):
    return struct.unpack('<I', du.mem_read(address, 4))[0]
assert dr(0x7e2e40 + 0x90) == 0x418368
serialized, wire_cases = [], []
def dll_hook(du, address, size, _):
    if address == 0x41844d:
        du.emu_stop()
        return
    ins = next(md.disasm(bytes(du.mem_read(address, size)), address))
    if ins.mnemonic != 'call':
        return
    assert ins.operands[0].type == CS_OP_IMM
    target = ins.operands[0].imm
    assert target in [0x416aa4, 0x416e7c, 0x416ac8], (hex(address), hex(target))
    value = du.reg_read(UC_X86_REG_EDX)
    if target == 0x416e7c:
        serialized.extend(struct.pack('<H', value & 65535))
    elif target == 0x416ac8:
        serialized.append(value & 255)
    du.reg_write(UC_X86_REG_EIP, address + size)
du.hook_add(UC_HOOK_CODE, dll_hook)
for name, operation, payload, capacity, expected in [
        ('start', 0x13, b'', 2, '0013'),
        ('poll', 0x14, b'', 5, '0014'),
        ('stop', 0x15, b'', 2, '0015'),
        ('finalise', 0x12, b'\0', 2, '011200')]:
    serialized.clear()
    dw(bp - 0x34, operation)
    dw(bp - 0x38, obj + 0x100)
    dw(bp - 0x30, obj)
    dw(bp + 12, obj + 0x200)
    dw(bp + 8, capacity)
    dw(obj + 0x200, len(payload))
    du.mem_write(obj + 0x100, payload or b'00')
    du.reg_write(UC_X86_REG_EBP, bp)
    du.reg_write(UC_X86_REG_ESP, bp - 0x400)
    du.emu_start(0x4183c8, 0x41844e, count=1000)
    assert du.reg_read(UC_X86_REG_EIP) == 0x41844d
    assert bytes(serialized).hex() == expected
    wire_cases.append(dict(action=name, body=expected,
                           frame=(bytes(serialized) + bytes([sum(serialized) & 255])).hex(),
                           reply_capacity=capacity))

result = dict(exe_sha256=sha, protocol_dll_sha256=dsha, scope=__doc__,
              serializer=dict(vmt='0x7e2e40', slot='0x90', method='0x418368',
                              executed_slice=['0x4183c8', '0x41844d']),
              wire_cases=wire_cases,
              routines={name: dict(start=hex(start), end=hex(end),
                                   sha256=hashlib.sha256(code(start, end-start)).hexdigest())
                        for name, (start, end) in ranges.items()},
              control_cases=controls, completion_cases=completion, capability_cases=capabilities,
              reconnect_cases=reconnect_cases, clear_internal_flag_offset="0x37e0",
              fault_messages=fault_messages, fault_cases=fault_cases,
              advanced_runtime_mode=dict(record=217,vector=True,count=10,index=0,mask=1,cache_offset="0x2780",scope="Static native read descriptor, cache getter and checkbox routing; physical availability pending"),
              normal_progress=progress,
              status_stage_targets=[hex(v) for v in targets],
              unresolved=['Actual reply lengths and start/stop reply semantics',
                          'Advanced calibration branch and capability selection',
                          'Product-specific nozzle fault routing and connection-loss cleanup',
                          'Configuration mode2 reads and resulting ECU settings'])
with a.output.open('x') as f:
    json.dump(result, f, indent=2)
    f.write('\n')
print(f'Verified {len(controls)} control, {len(completion)} completion, {len(capabilities)} capability, {len(progress)} progress and {len(wire_cases)} serializer and {len(fault_cases)} fault-mask cases; no ECU access')
