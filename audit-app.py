#!/usr/bin/env python3
"""Check that bundled Wine has no non-system native-library dependencies."""
from pathlib import Path
import subprocess
import sys

app = Path(sys.argv[1] if len(sys.argv) > 1 else "dist/AEB2001N.app").resolve()
root = app / "Contents/Resources/WineRuntime"
problems = []
count = 0
native_magic = {b"\xcf\xfa\xed\xfe", b"\xce\xfa\xed\xfe", b"\xca\xfe\xba\xbe", b"\xbe\xba\xfe\xca"}
load_commands = {"LC_LOAD_DYLIB", "LC_LOAD_WEAK_DYLIB", "LC_REEXPORT_DYLIB", "LC_LOAD_UPWARD_DYLIB"}

for path in list(root.rglob("*")) + list((app / "Contents/Helpers").rglob("*")):
    if path.is_symlink():
        if not path.resolve().is_relative_to(app):
            problems.append(f"External symlink: {path.relative_to(app)} -> {path.readlink()}")
        continue
    if not path.is_file():
        continue
    with path.open("rb") as stream:
        if stream.read(4) not in native_magic:
            continue
    count += 1
    output = subprocess.run(["/usr/bin/otool", "-l", str(path)], check=True, capture_output=True, text=True).stdout
    command = ""
    dependencies = []
    rpaths = []
    for line in output.splitlines():
        parts = line.strip().split()
        if parts and parts[0] == "cmd":
            command = parts[1]
        if command in load_commands and parts and parts[0] == "name":
            dependencies.append(line.strip()[5:].split(" (offset")[0])
        if command == "LC_RPATH" and parts and parts[0] == "path":
            rpaths.append(line.strip()[5:].split(" (offset")[0])
    for dependency in dependencies:
        if dependency.startswith(("/usr/lib/", "/System/Library/")):
            continue
        candidates = []
        if dependency.startswith("@loader_path/"):
            candidates.append(path.parent / dependency.removeprefix("@loader_path/"))
        elif dependency.startswith("@rpath/"):
            suffix = dependency.removeprefix("@rpath/")
            for rpath in rpaths:
                if rpath.startswith("@loader_path"):
                    candidates.append(path.parent / rpath.removeprefix("@loader_path").lstrip("/") / suffix)
            candidates.append(root / "lib" / suffix)
        if not any(candidate.exists() and candidate.resolve().is_relative_to(app) for candidate in candidates):
            problems.append(f"Unresolved dependency: {path.relative_to(app)} -> {dependency}")

for problem in problems:
    print(problem, file=sys.stderr)
print(f"Audited {count} Mach-O runtime files: {len(problems)} external or unresolved non-system dependencies.")
sys.exit(bool(problems))
