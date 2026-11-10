//go:build desktop && cgo && darwin

package desktop

/*
#cgo LDFLAGS: -framework Cocoa
#include <stdint.h>
void *gasscope_install_open_documents(uintptr_t handler);
void gasscope_remove_open_documents(void *observer);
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
	observer := C.gasscope_install_open_documents(C.uintptr_t(handler))
	return func() {
		C.gasscope_remove_open_documents(observer)
		handler.Delete()
		cancel()
		workers.Wait()
	}
}

//export gasscope_open_recording
func gasscope_open_recording(handler C.uintptr_t, path *C.char) {
	cgo.Handle(handler).Value().(func(string))(C.GoString(path))
}
