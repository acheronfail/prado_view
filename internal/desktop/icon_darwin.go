//go:build desktop && cgo && darwin

package desktop

/*
#cgo LDFLAGS: -framework Cocoa
void pradoview_set_icon(const void *data, unsigned long size);
*/
import "C"
import (
	"github.com/acheronfail/prado_view/internal/branding"
	"unsafe"
)

func installIcon(unsafe.Pointer) func() {
	C.pradoview_set_icon(unsafe.Pointer(&branding.ICNS[0]), C.ulong(len(branding.ICNS)))
	return func() {}
}
