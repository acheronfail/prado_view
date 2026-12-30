#!/usr/bin/env python3
"""Collect the licenses of runtime code included in the desktop executable."""
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile

root=Path(__file__).resolve().parents[1]
env=dict(os.environ);env.setdefault('GOCACHE',str(Path(tempfile.gettempdir())/'pradoview-build-cache'))
parts=['Prado View — third-party runtime notices\n']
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
for name,files in [('github.com/webview/webview_go',['LICENSE','libs/webview/LICENSE','libs/mswebview2/LICENSE']),('go.bug.st/serial',['LICENSE']),('golang.org/x/sys',['LICENSE']),('tinygo.org/x/bluetooth',['LICENSE']),('github.com/go-ole/go-ole',['LICENSE']),('github.com/saltosystems/winrt-go',['LICENSE'])]:
    version=versions[name]
    base=cache/(escaped(name)+'@'+escaped(version))
    for file in files:add(name+' '+version+' / '+file,base/file)
goroot=Path(subprocess.check_output(['go','env','GOROOT'],env=env,text=True).strip())
go_licenses=[goroot/'LICENSE',goroot.parent/'LICENSE'] # Official and Homebrew layouts
if sys.platform=='linux':
    # Debian relocates the distribution's license into its versioned doc package.
    go_licenses.append(Path('/usr/share/doc')/goroot.name.replace('go-','golang-',1)/'copyright')
go_license=next((path for path in go_licenses if path.is_file()),None)
if go_license is None:raise SystemExit('Cannot find the Go runtime license for '+str(goroot))
add('Go runtime',go_license)
(root/'THIRD_PARTY_NOTICES.txt').write_text(''.join(parts),encoding='utf-8')
