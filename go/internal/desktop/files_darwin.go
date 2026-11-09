//go:build desktop && cgo && darwin

package desktop

/*
#cgo CFLAGS: -fblocks
#cgo LDFLAGS: -framework Cocoa -framework WebKit
void gasscope_install_file_dialogs(void *window);
void gasscope_remove_file_dialogs(void *window);
*/
import "C"
import "unsafe"

func installFileDialogs(window unsafe.Pointer) func() {
	C.gasscope_install_file_dialogs(window)
	return func() { C.gasscope_remove_file_dialogs(window) }
}
