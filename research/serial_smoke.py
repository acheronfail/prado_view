#!/usr/bin/env python3
"""Exercise the native macOS/Linux serial client against a synthetic PTY ECU.

Usage: python3 research/serial_smoke.py /tmp/aeb
No physical serial device is opened. This is not ECU compatibility validation.
"""
import json
import os
import pty
import select
import struct
import subprocess
import sys
import termios
import time


def frame(payload):
    body = bytes([0x53,len(payload)])+payload
    return body+bytes([sum(body)&255])


def exercise(executable,echo,version,calibration=False):
    master,slave = pty.openpty()
    original = termios.tcgetattr(slave)
    main = bytearray(31)
    for offset,value in [(0,2400),(6,2000),(8,1250),(14,1650),(17,650)]:
        struct.pack_into('<H',main,offset,value)
    main[3]=102; main[12]=127; main[16]=215; main[19]=204
    petrol = struct.pack('<20H',*([1250,1300,1350,1400,65535,65535,65535,65535,65535,65535]+[0]*10))
    gas = struct.pack('<20H',*([2000,2050,2100,2150,65535,65535,65535,65535,65535,65535]+[0]*10))
    commands=[]
    if calibration: commands.append((bytes.fromhex('000202'),frame(bytes.fromhex('0038340b'))))
    commands.extend([(bytes.fromhex('01 00 3a 3b'),frame(b'\0')),
                     (bytes.fromhex('00 25 25'),bytes.fromhex('ca0110db') if version==0 else frame(bytes([version])))])
    if calibration:
        for request,payload in [('28032b','80248900'),('2878a0','6400f4016400f40123003a03'),
                                ('08868e','00'),('28c2ea','7fff07ffc103ff7d3f426000000000000000000000000000000000000000')]:
            commands.append((bytes.fromhex(request),frame(bytes.fromhex(payload))))
    commands.append((bytes.fromhex('08 79 81' if version<2 else '09 79 00 82'),frame(struct.pack('<H',2560))))
    for _ in range(2):
        for record,payload in [(1,main),(4,petrol),(5,gas)]:
            body = bytes([0x48,record])
            commands.append((body+bytes([sum(body)&255]),frame(payload)))
    options=['--read-calibration'] if calibration else []
    process = subprocess.Popen([executable,'monitor','--device',os.ttyname(slave),
                                '--echo',echo,'--count','2','--interval','1ms',*options],
                               stdout=subprocess.PIPE,stderr=subprocess.PIPE)
    try:
        for expected,response in commands:
            request = b''
            deadline = time.monotonic()+5
            while len(request)<len(expected):
                if time.monotonic()>deadline:
                    raise AssertionError(f'timeout waiting for {expected.hex()}')
                ready,_,_ = select.select([master],[],[],0.1)
                if ready:
                    chunk = os.read(master,1024)
                    request += chunk
                    if echo=='byte': os.write(master,chunk)
            assert request==expected,(request.hex(),expected.hex())
            if echo=='frame': os.write(master,request)
            # Fragment the response to exercise stream reads.
            for byte in response: os.write(master,bytes([byte]))
        out,err = process.communicate(timeout=5)
        assert process.returncode==0,(out,err)
        snapshots = [json.loads(line) for line in out.splitlines()]
        assert len(snapshots)==2
        for s in snapshots:
            assert s['timebase']==2560
            assert s['main']['rpm']==2400
            assert s['main']['gas_ms']==5.12
            assert s['petrol'][0]['channel']=='A' and s['petrol'][0]['ms']==3.2
            assert s['gas'][4]['ms'] is None
            assert [p['record'] for p in s['packets']]==[1,4,5]
            if calibration:
                assert s['context']['identification_hex']=='0038340b'
                assert s['main']['battery_v']==12
                assert s['main']['reducer_temperature_c']==25
                assert s['main']['gas_temperature_c']==-10
                assert s['main']['calibrated_map_bar']==1.1
        restored = termios.tcgetattr(slave)
        # macOS sets PENDIN when returning from raw to canonical processing.
        restored[3] &= ~termios.PENDIN
        original[3] &= ~termios.PENDIN
        assert restored==original,'termios configuration not restored'
        print(f'PASS: native PTY, {echo} echo, protocol {version}, typed monitor'+(', calibration' if calibration else ''))
    finally:
        if process.poll() is None: process.kill();process.wait()
        os.close(master)
        os.close(slave)


if __name__=='__main__':
    if sys.platform not in ('darwin','linux'): raise SystemExit('This test requires macOS or Linux PTYs.')
    for mode in ['byte','frame','none']:
        for version in [1,2]: exercise(sys.argv[1],mode,version)
        exercise(sys.argv[1],mode,0,calibration=True)
