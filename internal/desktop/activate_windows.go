//go:build desktop && cgo && windows

package desktop

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

func activateWindow(window unsafe.Pointer) {
	windows.NewLazySystemDLL("user32.dll").NewProc("SetForegroundWindow").Call(uintptr(window))
}
