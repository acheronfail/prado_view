//go:build desktop && cgo && darwin

package desktop

// void pradoview_activate_window(void *window);
import "C"
import "unsafe"

func activateWindow(window unsafe.Pointer) {
	C.pradoview_activate_window(window)
}
