#!/usr/bin/env python3
"""Run the existing isolated factory-core trace with map-reset progress enabled.

Only the progress flag and window-child-count boundary differ from the common
harness. Progress transport/drawing remains intercepted. The original core and
synthetic INI/database models run; no entrypoint, OS or real serial device runs.
Arguments are the same as trace_native_restore.py; this wrapper requires mask2.
"""
from pathlib import Path
import sys
source_path=Path(__file__).with_name('trace_native_restore.py')
source=source_path.read_text()
needle=' w(bp+24,args_cli.factory_mask if mode==9 else 0xffffffff)'
assert source.count(needle)==1
source=source.replace(needle,needle+'\n w(bp+28,1 if mode==9 else 0)')
needle=' elif target in [0xae1438,0x404718,0xadefa0,0x50b940,0x504030,0x504740,0x54f524]:'
assert source.count(needle)==1
source=source.replace(needle," elif target==0x85cedc:\n  u.reg_write(UC_X86_REG_EAX,0) # No real progress-window children.\n"+needle)
needle='args_cli=parser.parse_args()'
source=source.replace(needle,needle+"\nassert args_cli.factory_mask==2 and args_cli.injector_resource and args_cli.injector_code is None")
exec(compile(source,str(source_path),'exec'))
