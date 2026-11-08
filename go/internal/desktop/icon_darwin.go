//go:build desktop && cgo && darwin

package desktop

/*
#cgo LDFLAGS: -framework Cocoa
void gasscope_set_icon(const void *data, unsigned long size);
*/
import "C"
import (
	"aeb.local/client/internal/branding"
	"unsafe"
)

func installIcon(unsafe.Pointer) func() {
	C.gasscope_set_icon(unsafe.Pointer(&branding.ICNS[0]), C.ulong(len(branding.ICNS)))
	return func() {}
}
