//go:build desktop && cgo && darwin

package desktop

/*
#cgo LDFLAGS: -framework Cocoa
void pradoview_install_menu(void *window);
void pradoview_remove_menu(void);
*/
import "C"
import "unsafe"

func installMenu(window unsafe.Pointer) func() {
	C.pradoview_install_menu(window)
	return func() { C.pradoview_remove_menu() }
}
