//go:build webview && darwin

package main

// Seçim katmanının penceresi ve ekran geometrisi: Quartz noktası, o noktadaki pencere, pencerenin önü.

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework CoreGraphics
#import <Cocoa/Cocoa.h>
#import <CoreGraphics/CoreGraphics.h>
#include <unistd.h>

// Kenarlıksız pencere varsayılan olarak anahtar pencere olamaz; o zaman Esc katmana hiç ulaşmıyordu.
@interface EvidenceOverlayWindow : NSPanel
@end
@implementation EvidenceOverlayWindow
- (BOOL)canBecomeKeyWindow { return YES; }
@end

// evidenceMakeOverlay: bir ekranın seçim katmanı. Etkinleştirmeyen paneldir: macOS arkadaki Evidence'ı öne almayı
// reddedince de (seçim adaptörden başladı) klavye katmana gelir. İzlemede odak uygulamada kalır, düz pencere yeter.
NSWindow *evidenceMakeOverlay(NSScreen *screen, int watch) {
	NSWindowStyleMask style = NSWindowStyleMaskBorderless;
	if (!watch) style |= NSWindowStyleMaskNonactivatingPanel;
	NSPanel *w = [[EvidenceOverlayWindow alloc] initWithContentRect:screen.frame styleMask:style
		backing:NSBackingStoreBuffered defer:NO];
	w.level = NSScreenSaverWindowLevel;
	w.opaque = NO;
	w.backgroundColor = [NSColor clearColor];
	w.hasShadow = NO;
	w.releasedWhenClosed = NO;
	w.hidesOnDeactivate = NO;
	w.collectionBehavior = NSWindowCollectionBehaviorCanJoinAllSpaces | NSWindowCollectionBehaviorFullScreenAuxiliary;
	return w;
}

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

// evidenceWindowCovered: pencerenin önünde, ona değen başka uygulama penceresi var mı. Uygulamanın kendi menüsü ve
// paneli sayılmaz; Dock ve üstü (menü çubuğu, sistem katmanları) da sayılmaz.
static int evidenceWindowCovered(CGWindowID wid) {
	CGRect own = CGRectNull;
	pid_t pid = 0;
	CFArrayRef list = CGWindowListCopyWindowInfo(kCGWindowListOptionIncludingWindow, wid);
	for (NSDictionary *w in (NSArray *)list) {
		CGRectMakeWithDictionaryRepresentation((CFDictionaryRef)w[(id)kCGWindowBounds], &own);
		pid = [w[(id)kCGWindowOwnerPID] intValue];
	}
	if (list) CFRelease(list);
	list = CGWindowListCopyWindowInfo(kCGWindowListOptionOnScreenAboveWindow | kCGWindowListExcludeDesktopElements, wid);
	int covered = 0;
	for (NSDictionary *w in (NSArray *)list) {
		int layer = [w[(id)kCGWindowLayer] intValue], owner = [w[(id)kCGWindowOwnerPID] intValue];
		if (owner == pid || owner == getpid() || layer < 0 || layer >= CGWindowLevelForKey(kCGDockWindowLevelKey)) continue;
		CGRect r;
		if ([w[(id)kCGWindowAlpha] doubleValue] == 0 || !CGRectMakeWithDictionaryRepresentation((CFDictionaryRef)w[(id)kCGWindowBounds], &r)) continue;
		if (CGRectIntersectsRect(r, own)) { covered = 1; break; }
	}
	if (list) CFRelease(list);
	return covered;
}
*/
import "C"

// windowCovered: pencerenin önünü başka bir uygulama kısmen de olsa örtüyor mu.
func windowCovered(wid uint32) bool { return C.evidenceWindowCovered(C.CGWindowID(wid)) == 1 }
