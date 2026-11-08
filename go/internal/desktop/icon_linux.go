//go:build desktop && cgo && linux

package desktop

/*
#cgo pkg-config: gtk+-3.0
#include <gtk/gtk.h>
static void gasscope_set_icon(void *window, const void *data, size_t size) {
    GdkPixbufLoader *loader = gdk_pixbuf_loader_new();
    if (gdk_pixbuf_loader_write(loader, data, size, NULL) &&
        gdk_pixbuf_loader_close(loader, NULL)) {
        GdkPixbuf *icon = gdk_pixbuf_loader_get_pixbuf(loader);
        if (icon) gtk_window_set_icon(GTK_WINDOW(window), icon);
    }
    g_object_unref(loader);
}
static void gasscope_icon_identity(void) {
    g_set_prgname("gasscope");
    gdk_set_program_class("GasScope");
}
*/
import "C"
import (
	"aeb.local/client/internal/branding"
	"unsafe"
)

func init() { C.gasscope_icon_identity() }

func installIcon(window unsafe.Pointer) func() {
	C.gasscope_set_icon(window, unsafe.Pointer(&branding.PNG[0]), C.size_t(len(branding.PNG)))
	return func() {}
}
