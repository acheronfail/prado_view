//go:build desktop && cgo && !darwin

package desktop

import "unsafe"

func installMenu(unsafe.Pointer) func() { return func() {} }
