#!/usr/bin/env python3
"""Build the embedded UI and native desktop executable for a selected OS."""
import argparse
import os
from pathlib import Path
import plistlib
import platform
import shutil
import subprocess
import sys
import tempfile
from build_signing import resolve_identity

root=Path(__file__).resolve().parents[1]
parser=argparse.ArgumentParser(description=__doc__)
parser.add_argument('platform',nargs='?',default='',metavar='PLATFORM',choices=['','macos','darwin','windows','linux'],help='macos, darwin, windows or linux (default: current platform)')
parser.add_argument('--sign-identity',default='',help='macOS signing identity (name or SHA-1; overrides environment and local .env)')
parser.add_argument('--reuse-ui',action='store_true',help='reuse the tested frontend from a preceding build in this workspace')
args=parser.parse_args()
host={'Darwin':'darwin','Windows':'windows','Linux':'linux'}.get(platform.system())
if not host:raise SystemExit('Unsupported build host: '+platform.system())
target={'macos':'darwin'}.get(args.platform,args.platform) or host
if target=='darwin' and host!='darwin':
 raise SystemExit('macOS desktop builds require a Mac with Xcode command-line tools.')
env=dict(os.environ);env.setdefault('GOCACHE',str(Path(tempfile.gettempdir())/'pradoview-build-cache'))
env['CGO_ENABLED']='1'
env['GOOS']=target
# A Windows cross-build should run on ordinary x64 PCs, even from an ARM Mac.
# GOARCH remains available for an explicit architecture override.
if target=='windows' and host!='windows':env.setdefault('GOARCH','amd64')
arch=subprocess.check_output(['go','env','GOARCH'],cwd=root,env=env,text=True).strip()
zig=None
zig_target=None
if target=='windows':
 # Scoop's Zig supplies both C/C++ and the resource compiler. Preserve explicit
 # compiler overrides and prefer an existing MinGW installation on Windows.
 zig=shutil.which('zig')
 zig_target={'amd64':'x86_64','386':'x86','arm64':'aarch64'}.get(arch)
 if not zig_target:raise SystemExit('Unsupported Windows architecture: '+arch)
 if zig and not env.get('CC') and (host!='windows' or not shutil.which('gcc')):
  env['CC']='"'+zig+'" cc -target '+zig_target+'-windows-gnu'
  env.setdefault('CXX','"'+zig+'" c++ -target '+zig_target+'-windows-gnu')
  # cgo quotes whole arguments (including -I), unlike a shell's -I"path".
  env['CGO_CPPFLAGS']=(env.get('CGO_CPPFLAGS','')+' "-I'+str(root/'scripts/windows-include')+'"').strip()
 if host!='windows' and not env.get('CC'):
  raise SystemExit('Windows cross-builds require Zig on PATH, or explicit Windows CC and CXX cross-compilers.')
 if host!='windows' and not env.get('CXX'):
  raise SystemExit('Set CXX to the Windows C++ cross-compiler alongside CC, or unset CC to use Zig.')
if target=='linux':
 if host!='linux' and not all(env.get(key) for key in ['CC','CXX','PKG_CONFIG']):
  raise SystemExit('Linux cross-builds require CC, CXX and PKG_CONFIG configured for a Linux toolchain with GTK3 and WebKitGTK development libraries. Otherwise build on Linux.')
 pkg=os.environ.get('PKG_CONFIG') or shutil.which('pkg-config')
 if not pkg:raise SystemExit('Install pkg-config, GTK3 and WebKitGTK development packages first.')
 if subprocess.run([pkg,'--exists','webkit2gtk-4.1']).returncode==0:
  wrapper=root/'scripts/pkg-config-linux.py';wrapper.chmod(0o755)
  env['PRADOVIEW_PKG_CONFIG_REAL']=str(Path(pkg).resolve())
  env['PKG_CONFIG']=str(wrapper)
if not args.reuse_ui:
 npm=shutil.which('npm.cmd' if os.name=='nt' else 'npm')
 if not npm:raise SystemExit('Install Node.js and npm before building the GUI.')
 subprocess.run([npm,'ci','--no-audit','--no-fund'],cwd=root/'web',check=True)
 subprocess.run([npm,'run','check'],cwd=root/'web',check=True)
 subprocess.run([npm,'test'],cwd=root/'web',check=True)
 subprocess.run([npm,'run','build'],cwd=root/'web',check=True)
output=root/'bin';output.mkdir(exist_ok=True)
flags='-s -w'
version=env.get('PRADOVIEW_VERSION','')
if version:
 import base64, re
 if not re.fullmatch(r'(0|[1-9][0-9]{0,8})(\.(0|[1-9][0-9]{0,8})){2}',version) or version=='0.0.0':
  raise SystemExit('Invalid release version')
 key=env['PRADOVIEW_UPDATE_PUBLIC_KEY']
 repo=env['GITHUB_REPOSITORY']
 if len(base64.b64decode(key,validate=True))!=32 or not re.fullmatch(r'[\w.-]+/[\w.-]+',repo):
  raise SystemExit('Invalid update key or repository')
 for name,value in dict(Version=version,PublicKey=key,Releases='https://github.com/'+repo+'/releases').items():
  flags+=' -X github.com/acheronfail/prado_view/internal/updater.'+name+'='+value
if target=='darwin':
 deployment=env.setdefault('MACOSX_DEPLOYMENT_TARGET','13.3')
 for flag in ['CGO_CFLAGS','CGO_CXXFLAGS','CGO_LDFLAGS']:
  env[flag]=(env.get(flag,'')+' -mmacosx-version-min='+deployment).strip()
 app=output/'PradoView.app';contents=app/'Contents';binary=contents/'MacOS/PradoView'
 binary.parent.mkdir(parents=True,exist_ok=True)
 (contents/'Resources').mkdir(exist_ok=True)
 shutil.copyfile(root/'internal/branding/icon.icns',contents/'Resources/PradoView.icns')
 (contents/'Info.plist').write_bytes(plistlib.dumps(dict(CFBundleIdentifier='fail.acheron.pradoview',CFBundleName='Prado View',CFBundleDisplayName='Prado View',CFBundleExecutable='PradoView',CFBundleIconFile='PradoView.icns',CFBundlePackageType='APPL',CFBundleShortVersionString=version or '0.1.0',CFBundleVersion=version or '1',NSHighResolutionCapable=True,NSBluetoothAlwaysUsageDescription='Prado View uses Bluetooth to read engine data and airbag diagnostic codes from your OBD adapter.',LSMinimumSystemVersion=deployment,NSAppTransportSecurity=dict(NSAllowsLocalNetworking=True))))
else:
 binary=output/('PradoView.exe' if target=='windows' else 'pradoview')
 if target=='windows':flags+=' -H windowsgui -extldflags=-Wl,--subsystem,windows'
# Windows Explorer reads the executable's icon resource. Keep this temporary
# object out of ordinary CLI builds and remove it even when compilation fails.
resource=None
try:
 if target=='windows':
  windres=os.environ.get('WINDRES') or (shutil.which('windres') if host=='windows' else None)
  if not windres and not zig:raise SystemExit('Install Zig (scoop install zig), or MinGW-w64 windres (or set WINDRES) to embed the application icon.')
  resource_target={'amd64':'pe-x86-64','386':'pe-i386','arm64':'pe-aarch64-little'}.get(arch)
  if not resource_target:raise SystemExit('Unsupported Windows icon resource architecture: '+arch)
  candidate=root/'cmd/pradoview'/('pradoview_icon_windows_'+arch+'.syso')
  if candidate.exists():raise SystemExit('Refusing to overwrite '+str(candidate))
  resource=candidate
  with tempfile.TemporaryDirectory(prefix='pradoview-icon-') as temporary:
   rc=Path(temporary)/'icon.rc'
   rc.write_text('1 ICON "'+(root/'internal/branding/icon.ico').as_posix()+'"\n')
   if windres:
    subprocess.run([windres,'--target='+resource_target,'-i',str(rc),'-o',str(resource)],check=True)
   else:
    subprocess.run([zig,'rc','/:output-format','coff','/:target',zig_target,'/fo',str(resource),str(rc)],env=env,check=True)
 subprocess.run(['go','build','-tags','desktop','-ldflags',flags,'-o',str(binary),'./cmd/pradoview'],cwd=root,env=env,check=True)
finally:
 if resource is not None:resource.unlink(missing_ok=True)
subprocess.run([sys.executable,str(root/'scripts/generate-notices.py')],cwd=root,env=env,check=True)
if target=='darwin':
 shutil.copyfile(root/'THIRD_PARTY_NOTICES.txt',contents/'Resources/THIRD_PARTY_NOTICES.txt')
 identity=resolve_identity(root,args.sign_identity)
 print('Signing Prado View with '+('ad-hoc identity (Bluetooth permission may be requested after rebuilds)' if identity=='-' else 'configured Apple identity'),flush=True)
 subprocess.run(['codesign','--force','--deep','--timestamp=none','--sign',identity,str(app)],check=True)
 # Finder may have cached this locally built bundle before it had an icon.
 # Notify Launch Services about this bundle only; don't reset global caches.
 app.touch()
 lsregister=Path('/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister')
 if lsregister.exists():
  registration=subprocess.run([str(lsregister),'-f',str(app)],capture_output=True,text=True)
  if registration.returncode:
   print('Built app; Finder icon refresh unavailable in this environment. Reopen the build folder in Finder to refresh it.',file=sys.stderr)
else:
 shutil.copyfile(root/'THIRD_PARTY_NOTICES.txt',output/'PradoView-NOTICES.txt')
 if target=='linux':
  shutil.copyfile(root/'web/public/icon.svg',output/'pradoview.svg')
  # Desktop-entry escaping is separate from shell quoting; Exec also expands %.
  def desktop_value(value):
   return str(value).replace('\\','\\\\').replace('\n','\\n').replace('\r','\\r')
  executable=str(binary).replace('\\','\\\\').replace('"','\\"').replace('`','\\`').replace('$','\\$').replace('%','%%')
  executable=desktop_value('"'+executable+'"')
  (output/'pradoview.desktop').write_text('[Desktop Entry]\nType=Application\nName=Prado View\nComment=Injector timing and ECU telemetry\nExec='+executable+' gui\nIcon='+desktop_value(output/'pradoview.svg')+'\nTerminal=false\nCategories=Utility;\nStartupWMClass=PradoView\n')
print('Built',app if target=='darwin' else binary)
