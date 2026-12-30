//go:build desktop && cgo && darwin

#import <Cocoa/Cocoa.h>
#import <WebKit/WebKit.h>
#import <objc/runtime.h>

// WKWebView's UI delegate is weak. Keep our file-dialog delegate associated
// with the view for its whole lifetime instead of relying on an autorelease.
@interface PradoViewFileUIDelegate : NSObject <WKUIDelegate> {
    NSOpenPanel *_panel;
}
- (void)cancel;
@end

@implementation PradoViewFileUIDelegate
- (void)webView:(WKWebView *)webView
 runOpenPanelWithParameters:(WKOpenPanelParameters *)parameters
 initiatedByFrame:(WKFrameInfo *)frame
 completionHandler:(void (^)(NSArray<NSURL *> *))completionHandler {
    NSOpenPanel *panel = [NSOpenPanel openPanel];
    _panel = panel;
    [panel setCanChooseFiles:YES];
    [panel setCanChooseDirectories:[parameters allowsDirectories]];
    [panel setAllowsMultipleSelection:[parameters allowsMultipleSelection]];
    [panel beginSheetModalForWindow:[webView window] completionHandler:^(NSModalResponse result) {
        _panel = nil;
        completionHandler(result == NSModalResponseOK ? [panel URLs] : nil);
    }];
}
- (void)cancel { [_panel cancel:nil]; }
@end

static char fileDelegateKey, previousDelegateKey;
static WKWebView *findWebView(NSView *view) {
    if ([view isKindOfClass:[WKWebView class]]) return (WKWebView *)view;
    for (NSView *child in [view subviews]) {
        WKWebView *found = findWebView(child);
        if (found) return found;
    }
    return nil;
}
void *pradoview_install_file_dialogs(void *handle) {
    @autoreleasepool {
        WKWebView *view = findWebView([(NSWindow *)handle contentView]);
        if (!view) return NULL;
        objc_setAssociatedObject(view, &previousDelegateKey, [view UIDelegate], OBJC_ASSOCIATION_RETAIN_NONATOMIC);
        PradoViewFileUIDelegate *delegate = [[[PradoViewFileUIDelegate alloc] init] autorelease];
        objc_setAssociatedObject(view, &fileDelegateKey, delegate, OBJC_ASSOCIATION_RETAIN_NONATOMIC);
        [view setUIDelegate:delegate];
        // Quit can release the window before Go runs deferred cleanup.
        return [view retain];
    }
}
void pradoview_remove_file_dialogs(void *handle) {
    @autoreleasepool {
        WKWebView *view = (WKWebView *)handle;
        if (!view) return;
        PradoViewFileUIDelegate *delegate = objc_getAssociatedObject(view, &fileDelegateKey);
        [delegate cancel];
        if ([view UIDelegate] == delegate) [view setUIDelegate:objc_getAssociatedObject(view, &previousDelegateKey)];
        objc_setAssociatedObject(view, &fileDelegateKey, nil, OBJC_ASSOCIATION_RETAIN_NONATOMIC);
        objc_setAssociatedObject(view, &previousDelegateKey, nil, OBJC_ASSOCIATION_RETAIN_NONATOMIC);
        [view release];
    }
}
