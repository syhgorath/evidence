//go:build webview && darwin

package main

// İzleme modunun ekrandaki parçaları: hedefin çevresinde silik çerçeve, kenarında durum ve Durdur paneli,
// küresel tıklama izleme, izlenen öğenin ve pencerenin güncel dikdörtgeni. Çerçeve ve panel hedefin dışında
// durur ve ekran paylaşımına kapalıdır (karelere girmez); çerçeve tıklamaları geçirir. Kayıt mantığı
// internal/watch'ta, döngü watch_flow.go'da; //export'lu geri çağırmalar hotkey_export_darwin.go'dadır.

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework ApplicationServices
#import <Cocoa/Cocoa.h>
#import <ApplicationServices/ApplicationServices.h>
#include <stdlib.h>

extern void evidenceWatchStopPressed(void);
extern void evidenceWatchClicked(double x, double y);

static NSWindow *evWatchFrame = nil;
static NSPanel *evWatchPanel = nil;
static NSTextField *evWatchLabel = nil;
static id evWatchMonitor = nil;

@interface EvidenceWatchFrameView : NSView
@property BOOL recording;
@end
@implementation EvidenceWatchFrameView
- (void)drawRect:(NSRect)dirty {
	NSBezierPath *p = [NSBezierPath bezierPathWithRoundedRect:NSInsetRect(self.bounds, 1.5, 1.5) xRadius:4 yRadius:4];
	CGFloat dash[2] = {6, 4};
	[p setLineDash:dash count:2 phase:0];
	p.lineWidth = 2;
	[(self.recording ? [NSColor colorWithRed:0.95 green:0.25 blue:0.25 alpha:0.85] : [NSColor colorWithWhite:1 alpha:0.55]) set];
	[p stroke];
}
@end

@interface EvidenceWatchTarget : NSObject
@end
@implementation EvidenceWatchTarget
- (void)stop:(id)sender { evidenceWatchStopPressed(); }
@end
static EvidenceWatchTarget *evWatchTarget = nil;

// Quartz (sol üst, nokta) → Cocoa (sol alt).
static NSRect evWatchCocoa(double x, double y, double w, double h) {
	CGFloat H = [[NSScreen screens][0] frame].size.height;
	return NSMakeRect(x, H - y - h, w, h);
}

static void evWatchSetupWindow(NSWindow *w) {
	w.level = NSStatusWindowLevel;
	w.opaque = NO;
	w.backgroundColor = [NSColor clearColor];
	w.hasShadow = NO;
	w.releasedWhenClosed = NO;
	w.sharingType = NSWindowSharingNone; // ekran görüntülerine girmesin
	w.collectionBehavior = NSWindowCollectionBehaviorCanJoinAllSpaces | NSWindowCollectionBehaviorStationary |
		NSWindowCollectionBehaviorIgnoresCycle | NSWindowCollectionBehaviorFullScreenAuxiliary;
}

static void evWatchCreate(void) {
	evWatchFrame = [[NSWindow alloc] initWithContentRect:NSMakeRect(0, 0, 10, 10) styleMask:NSWindowStyleMaskBorderless
		backing:NSBackingStoreBuffered defer:NO];
	evWatchSetupWindow(evWatchFrame);
	evWatchFrame.ignoresMouseEvents = YES;
	EvidenceWatchFrameView *fv = [[EvidenceWatchFrameView alloc] initWithFrame:NSMakeRect(0, 0, 10, 10)];
	evWatchFrame.contentView = fv;
	[fv release];

	evWatchPanel = [[NSPanel alloc] initWithContentRect:NSMakeRect(0, 0, 250, 28)
		styleMask:NSWindowStyleMaskBorderless | NSWindowStyleMaskNonactivatingPanel backing:NSBackingStoreBuffered defer:NO];
	evWatchSetupWindow(evWatchPanel);
	evWatchPanel.hidesOnDeactivate = NO; // Evidence öndeki uygulama değilken de görünsün
	evWatchPanel.becomesKeyOnlyIfNeeded = YES;
	NSView *bg = [[NSView alloc] initWithFrame:NSMakeRect(0, 0, 250, 28)];
	bg.wantsLayer = YES;
	bg.layer.backgroundColor = [[NSColor colorWithWhite:0.08 alpha:0.82] CGColor];
	bg.layer.cornerRadius = 7;
	evWatchLabel = [[NSTextField labelWithString:@""] retain];
	evWatchLabel.frame = NSMakeRect(10, 6, 166, 16);
	evWatchLabel.textColor = [NSColor whiteColor];
	evWatchLabel.font = [NSFont monospacedDigitSystemFontOfSize:11 weight:NSFontWeightMedium];
	[bg addSubview:evWatchLabel];
	evWatchTarget = [[EvidenceWatchTarget alloc] init];
	NSButton *stop = [NSButton buttonWithTitle:@"Durdur" target:evWatchTarget action:@selector(stop:)];
	stop.frame = NSMakeRect(180, 3, 64, 22);
	stop.controlSize = NSControlSizeSmall;
	stop.bezelStyle = NSBezelStyleRounded;
	[bg addSubview:stop];
	evWatchPanel.contentView = bg;
	[bg release];
}

// evidenceWatchShow: çerçeveyi hedefin (Quartz) 4 nokta dışına, paneli çerçevenin sağ üstüne koyar.
static void evidenceWatchShow(double x, double y, double w, double h) {
	if (evWatchFrame == nil) evWatchCreate();
	NSRect r = NSInsetRect(evWatchCocoa(x, y, w, h), -4, -4);
	[evWatchFrame setFrame:r display:YES];
	[evWatchFrame.contentView setNeedsDisplay:YES];
	NSRect pr = NSMakeRect(NSMaxX(r) - 250, NSMaxY(r) + 4, 250, 28);
	NSScreen *scr = [NSScreen mainScreen];
	for (NSScreen *s in [NSScreen screens]) if (NSIntersectsRect(s.frame, r)) { scr = s; break; }
	NSRect vis = scr.visibleFrame;
	if (NSMaxY(pr) > NSMaxY(vis)) pr.origin.y = NSMinY(r) - 32; // üstte yer yoksa altına
	if (NSMinX(pr) < NSMinX(vis)) pr.origin.x = NSMinX(vis) + 4;
	[evWatchPanel setFrame:pr display:YES];
	[evWatchFrame orderFrontRegardless];
	[evWatchPanel orderFrontRegardless];
}

static void evidenceWatchSetState(int recording, const char *text) {
	if (evWatchFrame == nil) return;
	((EvidenceWatchFrameView *)evWatchFrame.contentView).recording = recording ? YES : NO;
	[evWatchFrame.contentView setNeedsDisplay:YES];
	evWatchLabel.stringValue = [NSString stringWithUTF8String:text];
}

static void evidenceWatchHide(void) {
	[evWatchFrame orderOut:nil];
	[evWatchPanel orderOut:nil];
}

// Küresel tıklama izleme: başka uygulamalardaki sol tıklamalar (Evidence'ın kendi paneli hariç).
static void evidenceWatchStartMonitor(void) {
	if (evWatchMonitor != nil) return;
	evWatchMonitor = [[NSEvent addGlobalMonitorForEventsMatchingMask:NSEventMaskLeftMouseDown handler:^(NSEvent *e) {
		NSPoint p = [NSEvent mouseLocation];
		CGFloat H = [[NSScreen screens][0] frame].size.height;
		evidenceWatchClicked(p.x, H - p.y);
	}] retain];
}

static void evidenceWatchStopMonitor(void) {
	if (evWatchMonitor == nil) return;
	[NSEvent removeMonitor:evWatchMonitor];
	[evWatchMonitor release];
	evWatchMonitor = nil;
}

// evidenceWatchElemRect: izlenen öğenin güncel dikdörtgeni (Quartz); öğe yok olduysa 0.
static int evidenceWatchElemRect(void *el, double *x, double *y, double *w, double *h) {
	CFTypeRef pv = NULL, sv = NULL;
	CGPoint p; CGSize s;
	int ok = 0;
	if (AXUIElementCopyAttributeValue((AXUIElementRef)el, kAXPositionAttribute, &pv) == kAXErrorSuccess &&
	    AXUIElementCopyAttributeValue((AXUIElementRef)el, kAXSizeAttribute, &sv) == kAXErrorSuccess &&
	    AXValueGetValue(pv, kAXValueCGPointType, &p) && AXValueGetValue(sv, kAXValueCGSizeType, &s) && s.width > 0) {
		*x = p.x; *y = p.y; *w = s.width; *h = s.height;
		ok = 1;
	}
	if (pv) CFRelease(pv);
	if (sv) CFRelease(sv);
	return ok;
}

static void evidenceWatchRelease(void *el) { if (el) CFRelease((CFTypeRef)el); }

// evidenceWatchWindowRect: pencerenin dikdörtgeni (Quartz); pencere kapandıysa 0.
static int evidenceWatchWindowRect(unsigned int wid, double *x, double *y, double *w, double *h) {
	CFArrayRef list = CGWindowListCopyWindowInfo(kCGWindowListOptionIncludingWindow, wid);
	if (list == NULL) return 0;
	int ok = 0;
	if (CFArrayGetCount(list) > 0) {
		NSDictionary *d = ((NSArray *)list)[0];
		CGRect r;
		if (CGRectMakeWithDictionaryRepresentation((CFDictionaryRef)d[(id)kCGWindowBounds], &r) && r.size.width > 0) {
			*x = r.origin.x; *y = r.origin.y; *w = r.size.width; *h = r.size.height;
			ok = 1;
		}
	}
	CFRelease(list);
	return ok;
}
*/
import "C"

import (
	"sync"
	"unsafe"

	"evidence/internal/store"
)

func watchShow(r store.XRayRect) {
	C.evidenceWatchShow(C.double(r.X), C.double(r.Y), C.double(r.W), C.double(r.H))
}

func watchSetState(recording bool, text string) {
	cs := C.CString(text)
	defer C.free(unsafe.Pointer(cs))
	rec := C.int(0)
	if recording {
		rec = 1
	}
	C.evidenceWatchSetState(rec, cs)
}

func watchHide()         { C.evidenceWatchHide() }
func watchStartMonitor() { C.evidenceWatchStartMonitor() }
func watchStopMonitor()  { C.evidenceWatchStopMonitor() }

func releaseElem(el unsafe.Pointer) { C.evidenceWatchRelease(el) }

// elemRect: izlenen öğenin güncel dikdörtgeni; öğe kaybolduysa false. Arka planda çağrılabilir.
func elemRect(el unsafe.Pointer) (store.XRayRect, bool) {
	var x, y, w, h C.double
	if C.evidenceWatchElemRect(el, &x, &y, &w, &h) == 0 {
		return store.XRayRect{}, false
	}
	return store.XRayRect{X: int(x), Y: int(y), W: int(w), H: int(h)}, true
}

// windowRect: pencerenin güncel dikdörtgeni; pencere kapandıysa false.
func windowRect(wid uint32) (store.XRayRect, bool) {
	var x, y, w, h C.double
	if C.evidenceWatchWindowRect(C.uint(wid), &x, &y, &w, &h) == 0 {
		return store.XRayRect{}, false
	}
	return store.XRayRect{X: int(x), Y: int(y), W: int(w), H: int(h)}, true
}

// Geri çağırmalar (yerel olay → izleme döngüsü). Döngü yokken yok sayılır.
var (
	watchCbMu sync.Mutex
	watchStop chan struct{}
	watchClk  chan [2]float64
)

func setWatchChannels(stop chan struct{}, clicks chan [2]float64) {
	watchCbMu.Lock()
	watchStop, watchClk = stop, clicks
	watchCbMu.Unlock()
}

func watchStopPressed() {
	watchCbMu.Lock()
	defer watchCbMu.Unlock()
	if watchStop != nil {
		select {
		case watchStop <- struct{}{}:
		default:
		}
	}
}

func watchClicked(x, y float64) {
	watchCbMu.Lock()
	defer watchCbMu.Unlock()
	if watchClk != nil {
		select {
		case watchClk <- [2]float64{x, y}:
		default: // döngü yetişemiyorsa tıklama atlanır (ana iş parçacığı beklemesin)
		}
	}
}
