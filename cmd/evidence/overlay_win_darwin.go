//go:build webview && darwin

package main

// Seçim katmanının ekran geometrisi: Quartz noktası ve o noktadaki pencere.

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework CoreGraphics
#import <Cocoa/Cocoa.h>
#import <CoreGraphics/CoreGraphics.h>
#include <unistd.h>

// Cocoa global (sol alt) → Quartz global (sol üst, ana ekrana göre).
NSPoint evidenceToQuartz(NSPoint p) {
	CGFloat h = [[NSScreen screens][0] frame].size.height;
	return NSMakePoint(p.x, h - p.y);
}

// evidenceWindowAtPoint: Quartz noktasındaki en öndeki (kendi süreç dışı, katman 0) pencerenin sınırları;
// sahibi ve pencere kimliği pid ve wid'e yazılır.
NSRect evidenceWindowAtPoint(NSPoint q, pid_t *pid, CGWindowID *wid) {
	NSRect found = NSZeroRect;
	*pid = 0;
	*wid = 0;
	CFArrayRef list = CGWindowListCopyWindowInfo(kCGWindowListOptionOnScreenOnly | kCGWindowListExcludeDesktopElements, kCGNullWindowID);
	if (list == NULL) return found;
	for (NSDictionary *w in (__bridge NSArray *)list) {
		if ([w[(id)kCGWindowOwnerPID] intValue] == getpid() || [w[(id)kCGWindowLayer] intValue] != 0) continue;
		CGRect r;
		if (!CGRectMakeWithDictionaryRepresentation((__bridge CFDictionaryRef)w[(id)kCGWindowBounds], &r)) continue;
		if (CGRectContainsPoint(r, NSPointToCGPoint(q))) {
			found = NSRectFromCGRect(r);
			*pid = [w[(id)kCGWindowOwnerPID] intValue];
			*wid = [w[(id)kCGWindowNumber] unsignedIntValue];
			break;
		}
	}
	CFRelease(list);
	return found;
}
*/
import "C"
