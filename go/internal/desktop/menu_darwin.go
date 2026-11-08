//go:build desktop && cgo && darwin

package desktop

/*
#cgo LDFLAGS: -framework Cocoa
void gasscope_install_menu(void *window);
void gasscope_remove_menu(void);
*/
import "C"
import "unsafe"

func installMenu(window unsafe.Pointer) func() {
	C.gasscope_install_menu(window)
	return func() { C.gasscope_remove_menu() }
}
