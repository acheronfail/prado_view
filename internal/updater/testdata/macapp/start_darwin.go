//go:build darwin && cgo

// Package macapp lets the updater test executable check in with Launch Services
// like the desktop app without starting a webview or touching Bluetooth.
package macapp

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>
static void start(void) {
	@autoreleasepool {
		[[NSApplication sharedApplication] finishLaunching];
	}
}
*/
import "C"

import "runtime"

func init() { runtime.LockOSThread() }

func Start() { C.start() }
