//go:build desktop && cgo && darwin

#import <Cocoa/Cocoa.h>

void pradoview_set_icon(const void *bytes, unsigned long size) {
    @autoreleasepool {
        NSData *data = [NSData dataWithBytes:bytes length:size];
        NSImage *image = [[[NSImage alloc] initWithData:data] autorelease];
        if (image) [NSApp setApplicationIconImage:image];
    }
}
