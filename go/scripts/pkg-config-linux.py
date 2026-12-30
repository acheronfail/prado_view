#!/usr/bin/env python3
"""Adapt the binding's older pkg-config name to its supported WebKitGTK 4.1."""
import os
import sys

real=os.environ['PRADOVIEW_PKG_CONFIG_REAL']
args=['webkit2gtk-4.1' if a=='webkit2gtk-4.0' else a for a in sys.argv[1:]]
os.execv(real,[real,*args])
