//go:build desktop && cgo && windows

package desktop

/*
#cgo LDFLAGS: -luser32
#include <windows.h>
static HICON pradoview_set_icon(void *window, void *data, DWORD size, int kind, int width, int height) {
    HICON icon = CreateIconFromResourceEx(data, size, TRUE, 0x00030000, width, height, LR_DEFAULTCOLOR);
    if (icon) SendMessageW((HWND)window, WM_SETICON, kind, (LPARAM)icon);
    return icon;
}
static void pradoview_remove_icon(void *window, HICON icon, int kind) {
    if (icon) {
        SendMessageW((HWND)window, WM_SETICON, kind, 0);
        DestroyIcon(icon);
    }
}
*/
import "C"
import (
	"github.com/acheronfail/prado_view/internal/branding"
	"unsafe"
)

func installIcon(window unsafe.Pointer) func() {
	data := unsafe.Pointer(&branding.PNG[0])
	size := C.DWORD(len(branding.PNG))
	small := C.pradoview_set_icon(window, data, size, C.ICON_SMALL, C.GetSystemMetrics(C.SM_CXSMICON), C.GetSystemMetrics(C.SM_CYSMICON))
	big := C.pradoview_set_icon(window, data, size, C.ICON_BIG, C.GetSystemMetrics(C.SM_CXICON), C.GetSystemMetrics(C.SM_CYICON))
	return func() {
		C.pradoview_remove_icon(window, small, C.ICON_SMALL)
		C.pradoview_remove_icon(window, big, C.ICON_BIG)
	}
}
