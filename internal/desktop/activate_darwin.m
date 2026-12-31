//go:build desktop && cgo && darwin

#import <Cocoa/Cocoa.h>

void pradoview_activate_window(void *handle) {
    @autoreleasepool {
        NSWindow *window = (NSWindow *)handle;
        [NSApp activateIgnoringOtherApps:YES];
        [window makeKeyAndOrderFront:nil];
    }
}
