#!/usr/bin/env python3
"""Regenerate native icons from web/public/icon.svg on macOS.

Requires rsvg-convert and Apple iconutil.

Generated files are checked in; ordinary application builds need no image tools.
"""
from pathlib import Path
import shutil
import struct
import subprocess
import tempfile
import xml.etree.ElementTree as ET


def main():
    root = Path(__file__).resolve().parents[1]
    renderer = shutil.which('rsvg-convert')
    if not renderer:
        raise SystemExit('Install librsvg (rsvg-convert) to regenerate icons.')
    iconutil = shutil.which('iconutil')
    if not iconutil:
        raise SystemExit('Run on macOS with Apple iconutil to regenerate the ICNS.')
    source = root / 'web/public/icon.svg'
    output = root / 'internal/branding'
    images = {size: subprocess.check_output([
        renderer, '-w', str(size), '-h', str(size), str(source)
    ]) for size in (16, 24, 32, 48, 64, 128, 256, 512, 1024)}
    (output / 'icon.png').write_bytes(images[1024])
    sizes = (16, 24, 32, 48, 64, 128, 256)
    offset = 6 + 16 * len(sizes)
    entries = []
    for size in sizes:
        data = images[size]
        entries.append(struct.pack('<BBBBHHII', size % 256, size % 256,
                                   0, 0, 1, 32, len(data), offset))
        offset += len(data)
    (output / 'icon.ico').write_bytes(
        struct.pack('<HHH', 0, 1, len(sizes)) + b''.join(entries)
        + b''.join(images[size] for size in sizes))
    # Legacy ICNS artwork needs its own canvas padding; the UI/Windows artwork
    # stays full bleed. Derive the mark from the SVG rather than maintaining a
    # second drawing. The continuous corners fit the macOS rounded-square grid.
    artwork = ET.fromstring(source.read_text())
    artwork.set('width', '128')
    artwork.set('height', '128')
    for rect in artwork.findall('{http://www.w3.org/2000/svg}rect'):
        # Only remove the background's corners before applying the macOS mask;
        # retain rounded details in the actual mark (e.g. the injector rail).
        if rect.get('width') == '128' and rect.get('height') == '128':
            rect.set('rx', '0')
    mac_svg = f'''<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1024 1024">
      <defs><clipPath id="mac-shape"><path d="M28 0H100
        C111.2 0 116.8 0 122.4 5.6C128 11.2 128 16.8 128 28V100
        C128 111.2 128 116.8 122.4 122.4C116.8 128 111.2 128 100 128H28
        C16.8 128 11.2 128 5.6 122.4C0 116.8 0 111.2 0 100V28
        C0 16.8 0 11.2 5.6 5.6C11.2 0 16.8 0 28 0Z"/></clipPath></defs>
      <g transform="translate(100 100) scale(6.4375)">
        <g clip-path="url(#mac-shape)">{ET.tostring(artwork, encoding='unicode')}</g>
      </g>
    </svg>'''
    with tempfile.TemporaryDirectory(prefix='pradoview-icons-') as temporary:
        directory = Path(temporary)
        mac_source = directory / 'mac.svg'
        mac_source.write_text(mac_svg)
        iconset = directory / 'PradoView.iconset'
        iconset.mkdir()
        for points in (16, 32, 128, 256, 512):
            for scale in (1, 2):
                size = points * scale
                suffix = '@2x' if scale == 2 else ''
                data = subprocess.check_output([
                    renderer, '-w', str(size), '-h', str(size), str(mac_source)])
                (iconset / f'icon_{points}x{points}{suffix}.png').write_bytes(data)
        subprocess.run([iconutil, '-c', 'icns', '-o', str(output / 'icon.icns'),
                        str(iconset)], check=True)


if __name__ == '__main__':
    main()
