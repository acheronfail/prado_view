//go:build desktop && cgo && darwin

#import <Cocoa/Cocoa.h>
#include "_cgo_export.h"

@interface GasScopeOpenDocuments : NSObject {
@public
    uintptr_t handler;
}
@end

@implementation GasScopeOpenDocuments
- (void)registerHandler:(NSNotification *)notification {
    [[NSAppleEventManager sharedAppleEventManager] setEventHandler:self
        andSelector:@selector(openDocuments:reply:)
        forEventClass:kCoreEventClass andEventID:kAEOpenDocuments];
}

- (void)openDocuments:(NSAppleEventDescriptor *)event reply:(NSAppleEventDescriptor *)reply {
    NSAppleEventDescriptor *files = [event paramDescriptorForKeyword:keyDirectObject];
    NSURL *url = [[files descriptorAtIndex:1] fileURLValue];
    if ([url isFileURL]) {
        gasscope_open_recording(handler, (char *)[[url path] fileSystemRepresentation]);
    }
}
@end

void *gasscope_install_open_documents(uintptr_t handler) {
    @autoreleasepool {
        GasScopeOpenDocuments *observer = [[GasScopeOpenDocuments alloc] init];
        observer->handler = handler;
        // AppKit installs its own Apple event handlers during launch.
        [[NSNotificationCenter defaultCenter] addObserver:observer
            selector:@selector(registerHandler:) name:NSApplicationWillFinishLaunchingNotification object:nil];
        return observer;
    }
}

void gasscope_remove_open_documents(void *observer) {
    @autoreleasepool {
        [[NSNotificationCenter defaultCenter] removeObserver:(id)observer];
        [[NSAppleEventManager sharedAppleEventManager] removeEventHandlerForEventClass:kCoreEventClass
            andEventID:kAEOpenDocuments];
        [(id)observer release];
    }
}
