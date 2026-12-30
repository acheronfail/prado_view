#!/usr/bin/env python3
"""Launch the bundled Wine AEB app with lossless, device-scoped serial logging.

Only the selected serial device is observed. It is not a USB bus sniffer or a
serial relay. Do not start the ordinary outer launcher during this session:
it intentionally strips DYLD/WINE debugging variables.
"""
import argparse
import datetime
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys

ROOT=Path(__file__).resolve().parents[2]
DEFAULT_PREFIX=Path.home()/'Library/Application Support/AEB2001N/wineprefix'
PORT_KEY=r'HKLM\Software\Wine\Ports'


def build(session):
    library=session/'serial_capture.dylib'
    subprocess.run(['xcrun','clang','-arch','x86_64','-dynamiclib','-O2','-Wall','-Wextra',
                    '-o',str(library),str(Path(__file__).with_name('serial_capture.c'))],check=True)
    return library


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument('--app',type=Path,default=ROOT/'aeb/dist/AEB2001N.app')
    p.add_argument('--prefix',type=Path,default=DEFAULT_PREFIX)
    p.add_argument('--session',type=Path,required=True,help='new directory for capture evidence')
    p.add_argument('--device',help='actual /dev/cu.usb... adapter path')
    p.add_argument('--prepare-only',action='store_true')
    p.add_argument('--use-prepared',action='store_true',help='use existing prepared session directory')
    a=p.parse_args()
    session=a.session.resolve()
    if a.use_prepared:
        if not (session/'serial_capture.dylib').is_file():p.error('session has no prepared capture library')
        if (session/'session.json').exists():p.error('session already used; choose a new session')
        library=session/'serial_capture.dylib'
    else:
        session.mkdir(parents=True,exist_ok=False)
        library=build(session)
    if a.prepare_only:
        print(f'Prepared capture library: {library}',flush=True)
        return
    if not a.device or not re.fullmatch(r'/dev/(?:cu|tty)\.[A-Za-z0-9_.-]+',a.device):p.error('--device must be an explicit macOS serial-device path')
    if not Path(a.device).exists():p.error('serial device does not exist')
    resources=a.app.resolve()/'Contents/Resources'
    loader=a.app.resolve()/'Contents/Helpers/AEB2001N.app/Contents/MacOS/AEB2001N'
    executable=(resources/'AEBExecutable.txt').read_text().strip()
    prefix=a.prefix.resolve()
    if not (prefix/'drive_c/AEB2001N').is_dir():p.error('expected existing AEB Wine prefix')
    if not loader.is_file():p.error('bundled Wine helper is missing')
    env={k:v for k,v in os.environ.items() if not k.startswith(('WINE','WINEDL','DYLD_'))}
    env.update(WINEPREFIX=str(prefix),WINEARCH='wow64',WINEDLLOVERRIDES='wow64cpu=n',
               WINEDEBUG='+timestamp,+comm',WINELOADERNOEXEC='1',MVK_CONFIG_LOG_LEVEL='0',
               DYLD_INSERT_LIBRARIES=str(library),AEB_CAPTURE_DEVICE=a.device,
               AEB_CAPTURE_PREFIX=str(session/'serial'))
    def run(*args):
        return subprocess.run([str(loader),*args],env=env,capture_output=True,text=True)
    # Read and save existing mapping before changing it; no ECU port is opened.
    old=run('reg','query',PORT_KEY,'/v','COM1')
    (session/'port-before.txt').write_text(old.stdout+old.stderr)
    match=re.search(r'^\s*COM1\s+REG_SZ\s+(.*?)\s*$',old.stdout,re.M)
    if old.returncode!=0 and 'unable to find' not in (old.stdout+old.stderr).lower():
        raise RuntimeError(f'Cannot determine old COM1 mapping: {old.stderr or old.stdout}')
    previous=match[1] if match else None
    link=prefix/'dosdevices/com1'
    if link.exists() and not link.is_symlink():raise RuntimeError('COM1 is a real file; refusing to replace it')
    previous_link=os.readlink(link) if link.is_symlink() else None
    meta={'started':datetime.datetime.now(datetime.timezone.utc).isoformat(),
          'device':a.device,'wine_prefix':str(prefix),'aeb_app':str(a.app.resolve()),
          'previous_COM1_registry':previous,'previous_COM1_symlink':previous_link,
          'capture_library_sha256':hashlib.sha256(library.read_bytes()).hexdigest(),
          'scope':'selected serial device read/write bytes plus Wine comm debug; not all USB bus traffic'}
    (session/'session.json').write_text(json.dumps(meta,indent=2)+'\n')
    try:
        mapped=run('reg','add',PORT_KEY,'/v','COM1','/t','REG_SZ','/d',a.device,'/f')
        if mapped.returncode:raise RuntimeError(mapped.stdout+mapped.stderr)
        if link.is_symlink():link.unlink()
        link.symlink_to(a.device)
        # USB identity/driver metadata; serial byte capture remains device scoped.
        with (session/'serial-devices.txt').open('w') as f:
            subprocess.run(['ioreg','-r','-c','IOSerialBSDClient','-l'],stdout=f,stderr=subprocess.STDOUT)
        print(f'Capture session: {session}',flush=True)
        print('Starting AEB. Choose COM1; serial I/O is being recorded. Close AEB normally when finished.',flush=True)
        with (session/'wine-comm.log').open('xb') as log:
            child=subprocess.Popen([str(loader),executable],env=env,cwd=prefix/'drive_c/AEB2001N',stdout=log,stderr=log)
            print(f'AEB Wine PID: {child.pid}',flush=True)
            code=child.wait()
        meta['wine_exit_code']=code
    finally:
        # Restore only our own mapping, avoiding overwriting later user changes.
        if link.is_symlink() and os.readlink(link)==a.device:
            link.unlink()
            if previous_link is not None:link.symlink_to(previous_link)
        restored=run('reg','add',PORT_KEY,'/v','COM1','/t','REG_SZ','/d',previous,'/f') if previous is not None else run('reg','delete',PORT_KEY,'/v','COM1','/f')
        meta['mapping_restore_exit_code']=restored.returncode
        meta['ended']=datetime.datetime.now(datetime.timezone.utc).isoformat()
        meta['serial_logs']=[str(f.name) for f in session.glob('serial.*.jsonl')]
        (session/'session.json').write_text(json.dumps(meta,indent=2)+'\n')
        print(f'Capture saved: {session}; {len(meta["serial_logs"])} serial log file(s)',flush=True)
        if not meta['serial_logs']:print('No serial bytes observed; do not treat this as a successful traffic capture.',flush=True)


if __name__=='__main__':
    try:main()
    except KeyboardInterrupt:
        print('Interrupted. If AEB remains open, close it normally; captured files are retained.',file=sys.stderr)
        raise SystemExit(130)
