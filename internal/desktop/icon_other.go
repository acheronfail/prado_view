//go:build desktop && cgo && !darwin && !linux && !windows

package desktop

import "unsafe"

func installIcon(unsafe.Pointer) func() { return func() {} }

func activateWindow(unsafe.Pointer) {}
