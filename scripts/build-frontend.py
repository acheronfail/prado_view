#!/usr/bin/env python3
"""Install, check, test and bundle the frontend for the desktop builds."""
import os
from pathlib import Path
import shutil
import subprocess

web = Path(__file__).resolve().parents[1] / 'web'
npm = shutil.which('npm.cmd' if os.name == 'nt' else 'npm')
if not npm:
    raise SystemExit('Install Node.js and npm before building the GUI.')
for args in (['ci', '--no-audit', '--no-fund'], ['run', 'check'], ['test'], ['run', 'build']):
    subprocess.run([npm, *args], cwd=web, check=True)
