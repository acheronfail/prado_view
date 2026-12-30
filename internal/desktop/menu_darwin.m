//go:build desktop && cgo && darwin

#import <Cocoa/Cocoa.h>

static NSMenu *previousMenu;
static NSMenu *previousWindowsMenu;

static NSMenu *submenu(NSMenu *parent, NSString *title) {
    NSMenuItem *item = [[[NSMenuItem alloc] initWithTitle:title action:NULL keyEquivalent:@""] autorelease];
    NSMenu *menu = [[[NSMenu alloc] initWithTitle:title] autorelease];
    [item setSubmenu:menu];
    [parent addItem:item];
    return menu;
}

static NSMenuItem *command(NSMenu *menu, NSString *title, SEL action, NSString *key, id target) {
    NSMenuItem *item = [menu addItemWithTitle:title action:action keyEquivalent:key];
    [item setTarget:target];
    return item;
}

void pradoview_install_menu(void *handle) {
    @autoreleasepool {
        NSWindow *window = (NSWindow *)handle;
        previousMenu = [[NSApp mainMenu] retain];
        previousWindowsMenu = [[NSApp windowsMenu] retain];
        NSMenu *bar = [[[NSMenu alloc] initWithTitle:@""] autorelease];
        NSMenu *app = submenu(bar, @"Prado View");
        command(app, @"About Prado View", @selector(orderFrontStandardAboutPanel:), @"", NSApp);
        [app addItem:[NSMenuItem separatorItem]];
        command(app, @"Hide Prado View", @selector(hide:), @"h", NSApp);
        NSMenuItem *hideOthers = command(app, @"Hide Others", @selector(hideOtherApplications:), @"h", NSApp);
        [hideOthers setKeyEquivalentModifierMask:NSEventModifierFlagCommand | NSEventModifierFlagOption];
        command(app, @"Show All", @selector(unhideAllApplications:), @"", NSApp);
        [app addItem:[NSMenuItem separatorItem]];
        // Closing the webview exits its run loop, allowing Go's acquisition owner
        // to restore owned overrides and close the recording/serial port. Calling
        // NSApp terminate: here would bypass that cleanup.
        command(app, @"Quit Prado View", @selector(performClose:), @"q", window);

        NSMenu *edit = submenu(bar, @"Edit");
        command(edit, @"Undo", @selector(undo:), @"z", nil);
        NSMenuItem *redo = command(edit, @"Redo", @selector(redo:), @"z", nil);
        [redo setKeyEquivalentModifierMask:NSEventModifierFlagCommand | NSEventModifierFlagShift];
        [edit addItem:[NSMenuItem separatorItem]];
        command(edit, @"Cut", @selector(cut:), @"x", nil);
        command(edit, @"Copy", @selector(copy:), @"c", nil);
        command(edit, @"Paste", @selector(paste:), @"v", nil);
        command(edit, @"Select All", @selector(selectAll:), @"a", nil);

        NSMenu *windows = submenu(bar, @"Window");
        command(windows, @"Minimize", @selector(performMiniaturize:), @"m", nil);
        command(windows, @"Zoom", @selector(performZoom:), @"", nil);
        [windows addItem:[NSMenuItem separatorItem]];
        command(windows, @"Bring All to Front", @selector(arrangeInFront:), @"", NSApp);
        [NSApp setWindowsMenu:windows];
        [NSApp setMainMenu:bar];
    }
}

void pradoview_remove_menu(void) {
    @autoreleasepool {
        [NSApp setWindowsMenu:previousWindowsMenu];
        [NSApp setMainMenu:previousMenu];
        [previousWindowsMenu release];
        [previousMenu release];
        previousWindowsMenu = nil;
        previousMenu = nil;
    }
}
