#!/usr/bin/env python3
"""Set the Wine loader's embedded app identity without changing executable code."""
from pathlib import Path
import argparse
import plistlib
import re
import struct
import sys

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("loader", type=Path)
parser.add_argument("--bundle-id", default="fail.acheron.aeb2001n.wine")
parser.add_argument("--app-version")
args = parser.parse_args()
path = args.loader
data = bytearray(path.read_bytes())
if struct.unpack_from("<I", data)[0] != 0xFEEDFACF:
    raise SystemExit("Expected the x86_64 Wine loader.")
commands = struct.unpack_from("<I", data, 16)[0]
cursor = 32
for _ in range(commands):
    command, length = struct.unpack_from("<II", data, cursor)
    if command == 0x19:  # LC_SEGMENT_64
        sections = struct.unpack_from("<I", data, cursor + 64)[0]
        for index in range(sections):
            section = cursor + 72 + index * 80
            if bytes(data[section:section + 16]).rstrip(b"\0") != b"__info_plist":
                continue
            size = struct.unpack_from("<Q", data, section + 40)[0]
            offset = struct.unpack_from("<I", data, section + 48)[0]
            info = plistlib.loads(bytes(data[offset:offset + size]).rstrip(b"\0"))
            info.update(CFBundleName="AEB2001N", CFBundleDisplayName="AEB2001N", CFBundleExecutable="AEB2001N",
                        CFBundleIdentifier=args.bundle_id, CFBundleIconFile="AEB.icns")
            if args.app_version:
                info.update(CFBundleVersion=args.app_version, CFBundleShortVersionString=args.app_version)
            replacement = plistlib.dumps(info, fmt=plistlib.FMT_XML)
            replacement = re.sub(rb">\s+<", b"><", replacement).strip()
            # Longer AEB version identifiers must still fit Wine's reserved
            # metadata section. These optional original Wine fields are not
            # needed by the helper; preserve all executable/bundle identity.
            for optional in ["CFBundleSignature", "CFBundleDevelopmentRegion", "CFBundleAllowMixedLocalizations", "CFBundleInfoDictionaryVersion"]:
                if len(replacement) <= size:
                    break
                info.pop(optional, None)
                replacement = re.sub(rb">\s+<", b"><", plistlib.dumps(info, fmt=plistlib.FMT_XML)).strip()
            if len(replacement) > size:
                raise SystemExit("The new embedded identity does not fit the reserved section.")
            data[offset:offset + size] = replacement.ljust(size, b"\0")
            path.write_bytes(data)
            print("Set the Wine loader's embedded AEB identity.")
            sys.exit(0)
    cursor += length
raise SystemExit("No embedded Wine Info.plist found.")
