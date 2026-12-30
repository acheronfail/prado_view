//go:build desktop && cgo && darwin

package desktop

/*
#cgo LDFLAGS: -framework Cocoa
#include <stdint.h>
void *pradoview_install_open_documents(uintptr_t handler);
void pradoview_remove_open_documents(void *observer);
*/
import "C"

import (
	"context"
	"runtime/cgo"
	"sync"
)

func installOpenDocuments(ctx context.Context, openRecording func(context.Context, string)) func() {
	ctx, cancel := context.WithCancel(ctx)
	var workers sync.WaitGroup
	handler := cgo.NewHandle(func(path string) {
		workers.Go(func() { openRecording(ctx, path) })
	})
	observer := C.pradoview_install_open_documents(C.uintptr_t(handler))
	return func() {
		C.pradoview_remove_open_documents(observer)
		handler.Delete()
		cancel()
		workers.Wait()
	}
}

//export pradoview_open_recording
func pradoview_open_recording(handler C.uintptr_t, path *C.char) {
	cgo.Handle(handler).Value().(func(string))(C.GoString(path))
}
