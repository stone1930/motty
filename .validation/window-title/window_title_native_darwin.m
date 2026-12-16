#import <Cocoa/Cocoa.h>
#include <stdint.h>
#include <string.h>

uintptr_t motty_validation_find(const char *title) {
    @autoreleasepool {
        NSString *name = [NSString stringWithUTF8String:title];
        for (NSWindow *window in [NSApp windows]) {
            if ([window isVisible] && [[window title] isEqualToString:name])
                return (uintptr_t)window;
        }
        return 0;
    }
}
char *motty_validation_title(uintptr_t ptr) {
    @autoreleasepool {
        for (NSWindow *window in [NSApp windows]) {
            if ((uintptr_t)window == ptr && [window isVisible])
                return strdup([[window title] UTF8String]);
        }
        return NULL;
    }
}
