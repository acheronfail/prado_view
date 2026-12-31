//go:build darwin && cgo

#import <AppKit/AppKit.h>

void *prado_launch_bundle(const char *path, const char *mode, int timeout, int *pid, char **error) {
    @autoreleasepool {
        NSURL *url = [NSURL fileURLWithPath:[NSString stringWithUTF8String:path] isDirectory:YES];
        NSWorkspaceOpenConfiguration *config = [NSWorkspaceOpenConfiguration configuration];
        config.createsNewApplicationInstance = YES;
        config.addsToRecentItems = NO;
        config.promptsUserIfNeeded = NO;
        config.arguments = @[[NSString stringWithUTF8String:mode]];

        // Completion runs on a concurrent queue and can arrive after timeout.
        // Only the waiting thread may touch the caller's output pointers.
        NSCondition *condition = [[[NSCondition alloc] init] autorelease];
        __block NSRunningApplication *launched = nil;
        __block NSString *message = nil;
        __block BOOL expired = NO;
        NSDate *deadline = [NSDate dateWithTimeIntervalSinceNow:timeout];
        [[NSWorkspace sharedWorkspace] openApplicationAtURL:url configuration:config
            completionHandler:^(NSRunningApplication *app, NSError *failure) {
                [condition lock];
                if (expired) {
                    [app forceTerminate];
                } else if (app.processIdentifier > 0) {
                    launched = [app retain];
                } else {
                    message = [(failure.localizedDescription ?: @"launch failed") copy];
                }
                [condition signal];
                [condition unlock];
            }];
        [condition lock];
        while (!launched && !message && !expired) {
            expired = ![condition waitUntilDate:deadline];
        }
        [condition unlock];
        if (launched) {
            *pid = launched.processIdentifier;
        } else {
            *error = strdup(message.UTF8String ?: "launch timed out");
            [message release];
        }
        return launched;
    }
}

void prado_release_app(void *handle, int terminate) {
    @autoreleasepool {
        NSRunningApplication *app = handle;
        if (terminate) [app forceTerminate];
        [app release];
    }
}
