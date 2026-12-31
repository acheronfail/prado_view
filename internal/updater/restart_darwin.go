//go:build darwin && cgo

package updater

/*
#cgo LDFLAGS: -framework AppKit
#include <stdlib.h>
void *prado_launch_bundle(const char *path, const char *mode, int timeout, int *pid, char **error);
void prado_release_app(void *app, int terminate);
*/
import "C"

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

// Running Contents/MacOS/PradoView as a child of the helper can leave
// Bluetooth authorization attributed to the old, now deleted bundle.
// Launch Services gives the installed app its own launch identity.
func restartInstalled(target, mode string) error {
	l := packageLayout("darwin", runtime.GOARCH)
	dir, err := l.directory(target)
	if err != nil {
		return err
	}
	path := C.CString(filepath.Join(dir, l.files[0]))
	defer C.free(unsafe.Pointer(path))
	arg := C.CString(mode)
	defer C.free(unsafe.Pointer(arg))
	var pid C.int
	var message *C.char
	const timeoutSeconds = 60
	deadline := time.Now().Add(timeoutSeconds * time.Second)
	app := C.prado_launch_bundle(path, arg, timeoutSeconds, &pid, &message)
	if app == nil {
		defer C.free(unsafe.Pointer(message))
		return fmt.Errorf("open Prado View: %s", C.GoString(message))
	}
	var terminate C.int
	defer func() { C.prado_release_app(app, terminate) }()
	if mode == FailedFlag {
		return nil
	}

	// Launch Services doesn't inherit the helper's stdout pipe. Check a
	// PID-specific acknowledgement in the private stage, even if the GUI
	// finished starting before the launch completion handler ran.
	ready := readyPath(dir, int(pid))
	for {
		exited := syscall.Kill(int(pid), 0) == syscall.ESRCH
		if info, err := os.Lstat(ready); err == nil && info.IsDir() {
			return nil
		}
		if exited {
			break
		}
		if time.Now().After(deadline) {
			terminate = 1
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	return errors.New("PradoView did not confirm startup")
}

func readyPath(dir string, pid int) string {
	return filepath.Join(dir, stageName, fmt.Sprintf("ready-%d", pid))
}

func confirmRestart() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	dir, err := packageLayout("darwin", runtime.GOARCH).directory(exe)
	if err == nil {
		os.Mkdir(readyPath(dir, os.Getpid()), 0700)
	}
}
