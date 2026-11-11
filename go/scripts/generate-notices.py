#!/usr/bin/env python3
"""Collect the licenses of runtime code included in the desktop executable."""
import json
import os
from pathlib import Path
import subprocess
import tempfile

root=Path(__file__).resolve().parents[1]
env=dict(os.environ);env.setdefault('GOCACHE',str(Path(tempfile.gettempdir())/'gasscope-build-cache'))
parts=['GasScope — third-party runtime notices\n']
def add(name,path):
    parts.append('\n'+'='*72+'\n'+name+'\n'+'='*72+'\n'+path.read_text(encoding='utf-8')+'\n')
for name,file in [('svelte','LICENSE.md'),('uplot','LICENSE'),('tailwindcss','LICENSE')]:
    base=root/'web/node_modules'/name
    version=json.loads((base/'package.json').read_text())['version']
    add(name+' '+version,base/file)
requirements=json.loads(subprocess.check_output(['go','mod','edit','-json'],cwd=root,env=env))
versions={r['Path']:r['Version'] for r in requirements['Require']}
cache=Path(subprocess.check_output(['go','env','GOMODCACHE'],env=env,text=True).strip())
def escaped(s):
    return ''.join('!'+c.lower() if 'A'<=c<='Z' else c for c in s)
for name,files in [('github.com/webview/webview_go',['LICENSE','libs/webview/LICENSE','libs/mswebview2/LICENSE']),('go.bug.st/serial',['LICENSE']),('golang.org/x/sys',['LICENSE'])]:
    version=versions[name]
    base=cache/(escaped(name)+'@'+escaped(version))
    for file in files:add(name+' '+version+' / '+file,base/file)
goroot=Path(subprocess.check_output(['go','env','GOROOT'],env=env,text=True).strip())
go_license=goroot/'LICENSE'
if not go_license.is_file():go_license=goroot.parent/'LICENSE' # Homebrew layout
add('Go runtime',go_license)
(root/'THIRD_PARTY_NOTICES.txt').write_text(''.join(parts),encoding='utf-8')
