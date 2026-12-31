//go:build desktop && cgo

package desktop

import (
	"context"
	"fmt"
	"runtime"

	webview "github.com/webview/webview_go"
)

func init() { runtime.LockOSThread() }

const Available = true

func Open(ctx context.Context, url string, openRecording func(context.Context, string)) error {
	removeOpenDocuments := installOpenDocuments(ctx, openRecording)
	defer removeOpenDocuments()
	w := webview.New(false)
	if w == nil {
		return fmt.Errorf("could not create the system webview")
	}
	defer w.Destroy()
	w.SetTitle("Prado View")
	removeIcon := installIcon(w.Window())
	defer removeIcon()
	w.SetSize(1200, 860, webview.HintNone)
	w.SetSize(820, 620, webview.HintMin)
	removeMenu := installMenu(w.Window())
	defer removeMenu()
	removeFiles := installFileDialogs(w.Window())
	defer removeFiles()
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			w.Terminate()
		case <-done:
		}
	}()
	w.Navigate(url)
	// Ask for focus once on the UI thread after the window is ready.
	w.Dispatch(func() {
		if window := w.Window(); window != nil && ctx.Err() == nil {
			activateWindow(window)
		}
	})
	w.Run()
	return nil
}
