//go:build desktop && cgo && linux

package desktop

/*
#cgo pkg-config: gtk+-3.0
#include <gtk/gtk.h>
*/
import "C"
import "unsafe"

func activateWindow(window unsafe.Pointer) {
	C.gtk_window_present((*C.GtkWindow)(window))
}
