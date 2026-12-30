"""Resolve local macOS signing configuration without evaluating shell code."""
import os
from pathlib import Path
import re
import subprocess


def read_local_env(path: Path) -> dict[str, str]:
    values = {}
    if not path.exists():
        return values
    for line in path.read_text().splitlines():
        line = line.strip()
        if not line or line.startswith('#'):
            continue
        key, separator, value = line.partition('=')
        key = key.strip()
        if not separator or key not in {'APPLE_TEAM_ID', 'APPLE_SIGN_IDENTITY'}:
            continue
        value = value.strip()
        if len(value) >= 2 and value[0] == value[-1] and value[0] in {'"', "'"}:
            value = value[1:-1]
        values[key] = value
    return values


def resolve_identity(repo: Path, explicit: str = '', environ=None, run=subprocess.run) -> str:
    environment = os.environ if environ is None else environ
    local = read_local_env(repo / '.env')
    identity = (explicit or environment.get('APPLE_SIGN_IDENTITY')
                or environment.get('PRADOVIEW_SIGN_IDENTITY')
                or environment.get('GASSCOPE_SIGN_IDENTITY')
                or local.get('APPLE_SIGN_IDENTITY'))
    if identity:
        return identity
    team = environment.get('APPLE_TEAM_ID', local.get('APPLE_TEAM_ID', ''))
    if not team:
        return '-'
    if not re.fullmatch(r'[A-Z0-9]{10}', team):
        raise ValueError('APPLE_TEAM_ID must contain ten uppercase letters or digits')
    result = run(['security', 'find-identity', '-v', '-p', 'codesigning'],
                 check=True, capture_output=True, text=True)
    matches = []
    for fingerprint, name in re.findall(r'\b([A-Fa-f0-9]{40}) "([^"]+)"', result.stdout):
        if name.startswith('Developer ID Application:') and name.endswith(f'({team})'):
            matches.append(fingerprint)
    if len(matches) != 1:
        raise ValueError('No unique Developer ID Application identity for APPLE_TEAM_ID; '
                         'set APPLE_SIGN_IDENTITY explicitly')
    return matches[0]
