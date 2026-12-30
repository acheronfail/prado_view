//go:build desktop && cgo && darwin

#import <Cocoa/Cocoa.h>
#include "_cgo_export.h"

@interface PradoViewOpenDocuments : NSObject {
@public
    uintptr_t handler;
}
@end

@implementation PradoViewOpenDocuments
- (void)registerHandler:(NSNotification *)notification {
    [[NSAppleEventManager sharedAppleEventManager] setEventHandler:self
        andSelector:@selector(openDocuments:reply:)
        forEventClass:kCoreEventClass andEventID:kAEOpenDocuments];
}

- (void)openDocuments:(NSAppleEventDescriptor *)event reply:(NSAppleEventDescriptor *)reply {
    NSAppleEventDescriptor *files = [event paramDescriptorForKeyword:keyDirectObject];
    NSURL *url = [[files descriptorAtIndex:1] fileURLValue];
    if ([url isFileURL]) {
        pradoview_open_recording(handler, (char *)[[url path] fileSystemRepresentation]);
    }
}
@end

void *pradoview_install_open_documents(uintptr_t handler) {
    @autoreleasepool {
        PradoViewOpenDocuments *observer = [[PradoViewOpenDocuments alloc] init];
        observer->handler = handler;
        // AppKit installs its own Apple event handlers during launch.
        [[NSNotificationCenter defaultCenter] addObserver:observer
            selector:@selector(registerHandler:) name:NSApplicationWillFinishLaunchingNotification object:nil];
        return observer;
    }
}

void pradoview_remove_open_documents(void *observer) {
    @autoreleasepool {
        [[NSNotificationCenter defaultCenter] removeObserver:(id)observer];
        [[NSAppleEventManager sharedAppleEventManager] removeEventHandlerForEventClass:kCoreEventClass
            andEventID:kAEOpenDocuments];
        [(id)observer release];
    }
}
