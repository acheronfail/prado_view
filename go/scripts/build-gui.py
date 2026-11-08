#!/usr/bin/env python3
"""Build the embedded UI and native desktop executable on the current OS."""
import os
from pathlib import Path
import plistlib
import platform
import shutil
import subprocess
import sys
import tempfile

root=Path(__file__).resolve().parents[1]
npm=shutil.which('npm.cmd' if os.name=='nt' else 'npm')
if not npm:raise SystemExit('Install Node.js and npm before building the GUI.')
subprocess.run([npm,'ci','--no-audit','--no-fund'],cwd=root/'web',check=True)
subprocess.run([npm,'run','check'],cwd=root/'web',check=True)
subprocess.run([npm,'test'],cwd=root/'web',check=True)
subprocess.run([npm,'run','build'],cwd=root/'web',check=True)
output=root/'bin';output.mkdir(exist_ok=True)
env=dict(os.environ);env.setdefault('GOCACHE',str(Path(tempfile.gettempdir())/'gasscope-build-cache'))
env['CGO_ENABLED']='1'
if platform.system()=='Linux':
 pkg=os.environ.get('PKG_CONFIG') or shutil.which('pkg-config')
 if not pkg:raise SystemExit('Install pkg-config, GTK3 and WebKitGTK development packages first.')
 if subprocess.run([pkg,'--exists','webkit2gtk-4.1']).returncode==0:
  wrapper=root/'scripts/pkg-config-linux.py';wrapper.chmod(0o755)
  env['GASSCOPE_PKG_CONFIG_REAL']=str(Path(pkg).resolve())
  env['PKG_CONFIG']=str(wrapper)
flags='-s -w'
if platform.system()=='Darwin':
 deployment=env.setdefault('MACOSX_DEPLOYMENT_TARGET','13.3')
 for flag in ['CGO_CFLAGS','CGO_CXXFLAGS','CGO_LDFLAGS']:
  env[flag]=(env.get(flag,'')+' -mmacosx-version-min='+deployment).strip()
 app=output/'GasScope.app';contents=app/'Contents';binary=contents/'MacOS/GasScope'
 binary.parent.mkdir(parents=True,exist_ok=True)
 (contents/'Resources').mkdir(exist_ok=True)
 (contents/'Info.plist').write_bytes(plistlib.dumps(dict(CFBundleIdentifier='local.gasscope.desktop',CFBundleName='GasScope',CFBundleDisplayName='GasScope',CFBundleExecutable='GasScope',CFBundlePackageType='APPL',CFBundleShortVersionString='0.1.0',CFBundleVersion='1',NSHighResolutionCapable=True,LSMinimumSystemVersion=deployment,NSAppTransportSecurity=dict(NSAllowsLocalNetworking=True))))
else:
 binary=output/('GasScope.exe' if platform.system()=='Windows' else 'gasscope')
 if platform.system()=='Windows':flags+=' -H windowsgui'
subprocess.run(['go','build','-tags','desktop','-ldflags',flags,'-o',str(binary),'./cmd/aeb'],cwd=root,env=env,check=True)
subprocess.run([sys.executable,str(root/'scripts/generate-notices.py')],cwd=root,env=env,check=True)
if platform.system()=='Darwin':
 shutil.copyfile(root/'THIRD_PARTY_NOTICES.txt',contents/'Resources/THIRD_PARTY_NOTICES.txt')
 subprocess.run(['codesign','--force','--deep','--sign','-',str(app)],check=True)
else:shutil.copyfile(root/'THIRD_PARTY_NOTICES.txt',output/'THIRD_PARTY_NOTICES.txt')
print('Built',app if platform.system()=='Darwin' else binary)
