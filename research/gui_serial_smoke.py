#!/usr/bin/env python3
"""End-to-end GUI server -> real serial transport -> PTY ECU, never a car."""
import json
import os
import pty
import select
import signal
import struct
import subprocess
import sys
import tempfile
import termios
import threading
import time
import urllib.request
from pathlib import Path


def frame(payload):
    b=bytes([0x53,len(payload)])+payload
    return b+bytes([sum(b)&255])


def run(binary):
    master,slave=pty.openpty()
    original=termios.tcgetattr(slave)
    with tempfile.TemporaryDirectory(prefix='pradoview-serial-test-') as folder:
        process=subprocess.Popen([binary,'gui','--no-open','--data-dir',folder,'--device',os.ttyname(slave)],stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True)
        stream=None
        try:
            line=process.stdout.readline().strip()
            assert line.startswith('Prado View: '),line
            base=line.removeprefix('Prado View: ')
            process.stdout.readline()
            def api(path,body=None):
                data=None if body is None else (body if isinstance(body,bytes) else json.dumps(body).encode())
                req=urllib.request.Request(base+'api/'+path,data=data,headers={'Content-Type':'application/json'})
                with urllib.request.urlopen(req,timeout=5) as response:
                    b=response.read()
                    return json.loads(b) if b else None
            commands=[('000202',frame(bytes.fromhex('0038340b'))),('01003a3b',frame(b'')),('002525',bytes.fromhex('ca0110db')),
                      ('087981',frame(bytes.fromhex('000a'))),('28032b',frame(bytes.fromhex('80248900'))),
                      ('2878a0',frame(bytes.fromhex('6400f4016400f40123003a03'))),('08868e',frame(b'\0')),
                      ('28c2ea',frame(bytes.fromhex('7fff07ffc103ff7d3f426000000000000000000000000000000000000000'))),('08151d',frame(bytes.fromhex('02')))]
            commands.append(('287ba3',frame(struct.pack('<15H',*(739+i*51 for i in range(15))))))
            main=bytearray(30)
            for offset,value in [(0,2400),(6,2000),(8,1250),(14,1180),(17,650)]:struct.pack_into('<H',main,offset,value)
            main[11]=0x90;main[12]=127;main[16]=113;main[19]=204
            petrol=struct.pack('<8H',1250,1270,1290,65535,1310,1330,1350,65535)
            gas=struct.pack('<8H',2000,2020,2040,65535,2060,2080,2100,65535)
            for sample_index in range(4):
                for request,payload in [('480149',main),('48044c',petrol),('48054d',gas)]:commands.append((request,frame(payload)))
                if sample_index==0:
                    commands.extend([('281d45',frame(bytes.fromhex('1300000000'))),('082028',frame(bytes.fromhex('20'))),('082129',frame(bytes.fromhex('04'))),('08acb4',frame(bytes.fromhex('0000')))])
                    commands.extend([('083b43',frame(bytes.fromhex('730f'))),('0956005f',frame(bytes.fromhex('8000'))),('083c44',frame(bytes.fromhex('570a'))),('09560261',frame(bytes.fromhex('f503')))])
                    commands.append(('084e56',frame(b'\0')))
            commands.append(('480149',bytes.fromhex('530000'))) # checksum failure must stop the session
            errors=[]
            def emulate():
                try:
                    for text,response in commands:
                        expected=bytes.fromhex(text);request=b'';deadline=time.monotonic()+6
                        while len(request)<len(expected):
                            assert time.monotonic()<deadline,('request timeout',text)
                            ready,_,_=select.select([master],[],[],.1)
                            if ready:request+=os.read(master,1024)
                        assert request==expected,(request.hex(),text)
                        os.write(master,request)
                        for b in response:os.write(master,bytes([b]))
                except BaseException as e:errors.append(e)
            peer=threading.Thread(target=emulate,daemon=True);peer.start()
            stream=urllib.request.urlopen(base+'api/events',timeout=7)
            api('connect',{'source':'serial','device':os.ttyname(slave)})
            samples=[];event=''
            while True:
                line=stream.readline().decode().strip()
                if line.startswith('event: '):event=line[7:]
                if line.startswith('data: '):
                    body=json.loads(line[6:])
                    if event=='sample':samples.append(body)
                    if event=='state' and body['status']=='error':break
            peer.join(timeout=2)
            assert not peer.is_alive() and not errors,errors
            assert len(samples)==4,len(samples)
            assert samples[0]['channels'][0]['petrol']==3.2
            assert samples[0]['channels'][0]['gas']==5.12
            assert samples[0]['channels'][3]['petrol'] is None
            assert samples[0]['battery']==12 and samples[0]['reducer']==25
            assert samples[0]['mode']=='gas'
            assert samples[0]['low_gas_pressure']==0.739
            assert samples[0]['diagnosis']['faults'][2]['name']=='Gas pressure sensor'
            assert samples[0]['diagnosis']['gas_override_mask']==0
            assert samples[0]['diagnosis']['gas_fault_mask']==32
            assert samples[0]['diagnosis']['petrol_fault_mask']==4
            assert samples[0]['diagnosis']['gas_minutes']==79102
            assert samples[0]['diagnosis']['petrol_minutes']==52956
            state=api('state');assert state['count']==4 and state['status']=='error'
            comparison=api('compare',{})
            assert comparison['session']==state['session'] and comparison['reason']
            exported=api('export',{'format':'jsonl'})
            raw=(Path(exported['folder'])/exported['name']).read_bytes()
            rows=[json.loads(x) for x in raw.splitlines()]
            assert len(rows)==4 and len(rows[0]['packets'])==3 and rows[0]['timebase']==2560
            api('open',raw)
            api('disconnect',{})  # Returning to Connections keeps the replay available.
            state=api('state');assert state['status']=='replay' and state['count']==4 and not state['simulated']
            assert state['history'][0]['low_gas_pressure']==0.739
            restored=termios.tcgetattr(slave)
            if hasattr(termios,'PENDIN'):
                restored[3]&=~termios.PENDIN;original[3]&=~termios.PENDIN
            assert restored==original,'termios was not restored after failure'
            print('PASS: GUI SSE + legacy ECU handshake + calibration + six-channel timings + checksum disconnect + export/reopen + port restoration')
        finally:
            if stream:stream.close()
            if process.poll() is None:process.send_signal(signal.SIGINT)
            try:out,err=process.communicate(timeout=8)
            except subprocess.TimeoutExpired:process.kill();out,err=process.communicate();raise
            if process.returncode:raise AssertionError((process.returncode,out,err))
            os.close(master);os.close(slave)


if __name__=='__main__':run(sys.argv[1])
