//go:build desktop && cgo && darwin

package desktop

/*
#cgo CFLAGS: -fblocks
#cgo LDFLAGS: -framework Cocoa -framework WebKit
void pradoview_install_file_dialogs(void *window);
void pradoview_remove_file_dialogs(void *window);
*/
import "C"
import "unsafe"

func installFileDialogs(window unsafe.Pointer) func() {
	C.pradoview_install_file_dialogs(window)
	return func() { C.pradoview_remove_file_dialogs(window) }
}
