#!/usr/bin/env python3
"""Run the isolated arithmetic checker in the existing bundled Wine runtime."""
import argparse
import os
from pathlib import Path
import subprocess

p=argparse.ArgumentParser(description=__doc__)
p.add_argument('--checker',type=Path,required=True)
p.add_argument('--output',type=Path,required=True)
a=p.parse_args()
root=Path(__file__).resolve().parents[2]
loader=root/'aeb/dist/AEB2001N.app/Contents/Helpers/AEB2001N.app/Contents/MacOS/AEB2001N'
env={k:v for k,v in os.environ.items() if not k.startswith(('WINE','WINEDL','DYLD_'))}
env.update(WINEPREFIX=str(Path.home()/'Library/Application Support/AEB2001N/wineprefix'),
           WINEARCH='wow64',WINEDLLOVERRIDES='wow64cpu=n',WINEDEBUG='-all',
           WINELOADERNOEXEC='1',MVK_CONFIG_LOG_LEVEL='0')
def wine_path(path):
    return 'Z:'+str(path.resolve()).replace('/','\\')
with a.output.open('xb') as out:
    r=subprocess.run([str(loader),wine_path(a.checker),r'C:\AEB2001N\__out_release_S.exe',
                      wine_path(root/'internal/temperature/sensor_curves.json')],
                     env=env,stdout=out,stderr=subprocess.PIPE,timeout=40)
if r.returncode:
    raise SystemExit(r.stderr.decode(errors='replace'))
print(f'Native arithmetic output: {a.output} ({a.output.stat().st_size} bytes)')
