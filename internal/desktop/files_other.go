//go:build desktop && cgo && !darwin

package desktop

import "unsafe"

func installFileDialogs(unsafe.Pointer) func() { return func() {} }
