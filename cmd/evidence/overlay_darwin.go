//go:build webview && darwin

package main

// Yerel bölge seçici: her ekrana yarı saydam bir katman açar; sürükleyerek bölge seçilir, tek tıklama
// tıklanan pencereyi seçer, Esc iptal eder. İzleme modunda fare altındaki arayüz öğesi vurgulanır ve tek tıklama
// o öğeyi seçer (öğe erişilebilirlikten okunamazsa pencereyi); seçilen hedef evidenceTakeSelTarget ile alınır. Seçim sırasında Evidence'ın kendi pencereleri gizlenir.
// Sonuç ekran koordinatıdır (nokta, ana ekranın sol üst köşesi başlangıç) — screencapture -R ve erişilebilirlik
// sorgusu aynı koordinatları kullanır. //export'lu geri çağırma hotkey_export_darwin.go'dadır.

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework QuartzCore -framework CoreGraphics -framework ApplicationServices
#import <Cocoa/Cocoa.h>
#import <QuartzCore/QuartzCore.h>
#import <CoreGraphics/CoreGraphics.h>
#import <ApplicationServices/ApplicationServices.h>
#include <stdlib.h>
#include <unistd.h>

extern void evidenceSelectionDone(int ok, double x, double y, double w, double h);
// Öğe seçimi (pick_darwin.go; mantık watch.Picker): ↑ kapsayıcı, ↓ geri, ⌥ tıklama ekle/çıkar.
extern void evidencePickMove(int pid, double x, double y);
extern int evidencePickLevel(int up);
extern int evidencePickToggle(void);
extern int evidencePickHover(double *x, double *y, double *w, double *h);
extern int evidencePickRect(int i, double *x, double *y, double *w, double *h);
extern int evidencePickLayer(int i, double *x, double *y, double *w, double *h);
extern char *evidencePickTrail(void);
extern int evidencePickFinish(double *x, double *y, double *w, double *h);
extern void evidencePickClose(void);

static NSMutableArray *evidenceOverlays = nil;
static NSMutableArray *evidenceHiddenWindows = nil;

// İzleme modu: seçilen hedefin sahibi süreç ve penceresi (öğeler pick_darwin.go'da).
static int evidenceSelWatch = 0;
static pid_t evidenceSelPid = 0;
static CGWindowID evidenceSelWid = 0;

// Cocoa global (sol alt) → Quartz global (sol üst, ana ekrana göre).
static NSPoint evidenceToQuartz(NSPoint p) {
	CGFloat h = [[NSScreen screens][0] frame].size.height;
	return NSMakePoint(p.x, h - p.y);
}

// evidenceWindowAt: Quartz noktasındaki en öndeki (kendi süreç dışı, katman 0) pencerenin sınırları;
// sahibi ve pencere kimliği izleme için evidenceSelPid/Wid'e yazılır.
static NSRect evidenceWindowAt(NSPoint q) {
	NSRect found = NSZeroRect;
	evidenceSelPid = 0;
	evidenceSelWid = 0;
	CFArrayRef list = CGWindowListCopyWindowInfo(kCGWindowListOptionOnScreenOnly | kCGWindowListExcludeDesktopElements, kCGNullWindowID);
	if (list == NULL) return found;
	for (NSDictionary *w in (__bridge NSArray *)list) {
		if ([w[(id)kCGWindowOwnerPID] intValue] == getpid() || [w[(id)kCGWindowLayer] intValue] != 0) continue;
		CGRect r;
		if (!CGRectMakeWithDictionaryRepresentation((__bridge CFDictionaryRef)w[(id)kCGWindowBounds], &r)) continue;
		if (CGRectContainsPoint(r, NSPointToCGPoint(q))) {
			found = NSRectFromCGRect(r);
			evidenceSelPid = [w[(id)kCGWindowOwnerPID] intValue];
			evidenceSelWid = [w[(id)kCGWindowNumber] unsignedIntValue];
			break;
		}
	}
	CFRelease(list);
	return found;
}

static void evidenceFinishSelection(int ok, NSRect quartz) {
	evidencePickClose(); // bitmemiş öğe seçimi bırakılır (bitmişin öğeleri pick_darwin.go'da saklı)
	for (NSWindow *w in evidenceOverlays) [w orderOut:nil];
	[evidenceOverlays removeAllObjects];
	evidenceSelectionDone(ok, quartz.origin.x, quartz.origin.y, quartz.size.width, quartz.size.height);
}

// Kenarlıksız pencere varsayılan olarak anahtar pencere olamaz; o zaman Esc katmana hiç ulaşmıyordu.
@interface EvidenceOverlayWindow : NSWindow
@end
@implementation EvidenceOverlayWindow
- (BOOL)canBecomeKeyWindow { return YES; }
@end

// İpucu şeridi, fare izleme alanı ve öne gelme: overlay_ui_darwin.go.
extern void evidenceAddHint(NSView *v, int watch);
extern void evidenceTrackMouseAlways(NSView *v);
extern void evidenceActivateApp(void);
extern int evidenceTracksMouseAlways(NSView *v);
extern void evidenceDrawLayer(NSRect r);
extern void evidenceDrawTrail(NSRect r, NSRect bounds, const char *text);

@interface EvidenceSelectView : NSView
@property NSPoint start;
@property NSPoint current;
@property BOOL dragging;
@property NSRect hover; // izleme modu: fare altındaki öğe (Quartz)
@end

@implementation EvidenceSelectView
- (BOOL)acceptsFirstResponder { return YES; }
- (BOOL)acceptsFirstMouse:(NSEvent *)e { return YES; }
- (void)resetCursorRects { [self addCursorRect:self.bounds cursor:[NSCursor crosshairCursor]]; }
- (NSRect)selection {
	return NSMakeRect(MIN(self.start.x, self.current.x), MIN(self.start.y, self.current.y),
		fabs(self.start.x - self.current.x), fabs(self.start.y - self.current.y));
}
- (NSRect)viewRectFromQuartz:(NSRect)q {
	CGFloat h = [[NSScreen screens][0] frame].size.height;
	NSRect cocoa = NSMakeRect(q.origin.x, h - q.origin.y - q.size.height, q.size.width, q.size.height);
	return [self convertRect:[self.window convertRectFromScreen:cocoa] fromView:nil];
}
- (void)pickAt:(NSPoint)viewPoint {
	NSPoint q = evidenceToQuartz([self.window convertPointToScreen:viewPoint]);
	evidenceWindowAt(q);
	evidencePickMove(evidenceSelPid, q.x, q.y);
	self.current = viewPoint;
	[self refreshHover];
}
- (void)refreshHover {
	double x, y, w, h;
	self.hover = evidencePickHover(&x, &y, &w, &h) ? NSMakeRect(x, y, w, h) : NSZeroRect;
	[self setNeedsDisplay:YES];
}
- (void)mouseMoved:(NSEvent *)e {
	if (!evidenceSelWatch || self.dragging) return;
	[self pickAt:[self convertPoint:e.locationInWindow fromView:nil]];
}
- (void)drawPicked {
	double x, y, w, h;
	for (int i = 0; evidencePickRect(i, &x, &y, &w, &h); i++) {
		NSRect v = [self viewRectFromQuartz:NSMakeRect(x, y, w, h)];
		[[NSColor clearColor] set];
		NSRectFillUsingOperation(v, NSCompositingOperationClear);
		[[NSColor systemOrangeColor] set];
		NSFrameRectWithWidth(v, 3);
	}
}
// drawLayers: fare altındaki öğeyi saran katmanlar (dıştan içe ince çizgi) ve yolu.
- (void)drawLayers {
	double x, y, w, h;
	int n = 0;
	while (evidencePickLayer(n, &x, &y, &w, &h)) n++;
	while (n-- > 0) {
		if (evidencePickLayer(n, &x, &y, &w, &h)) evidenceDrawLayer([self viewRectFromQuartz:NSMakeRect(x, y, w, h)]);
	}
}
- (void)drawRect:(NSRect)dirty {
	[[NSColor colorWithWhite:0 alpha:0.28] set];
	NSRectFill(self.bounds);
	if (evidenceSelWatch && !self.dragging) [self drawPicked];
	if (evidenceSelWatch && !self.dragging && self.hover.size.width > 0) {
		NSRect v = [self viewRectFromQuartz:self.hover];
		[[NSColor clearColor] set];
		NSRectFillUsingOperation(v, NSCompositingOperationClear);
		[self drawLayers];
		[[NSColor systemRedColor] set];
		NSFrameRectWithWidth(v, 2);
	}
	if (evidenceSelWatch && !self.dragging) {
		// yol öğenin yanında; öğe yoksa (uygulama okunamıyor) neden, farenin yanında
		NSRect at = self.hover.size.width > 0 ? [self viewRectFromQuartz:self.hover] : NSMakeRect(self.current.x + 12, self.current.y + 8, 0, 0);
		char *trail = evidencePickTrail();
		evidenceDrawTrail(at, self.bounds, trail);
		free(trail);
	}
	if (!self.dragging) return;
	NSRect s = [self selection];
	[[NSColor clearColor] set];
	NSRectFillUsingOperation(s, NSCompositingOperationClear);
	[[NSColor whiteColor] set];
	NSFrameRectWithWidth(s, 1.5);
	NSString *label = [NSString stringWithFormat:@"%.0f × %.0f", s.size.width, s.size.height];
	NSDictionary *attrs = @{NSFontAttributeName: [NSFont monospacedDigitSystemFontOfSize:12 weight:NSFontWeightSemibold],
		NSForegroundColorAttributeName: [NSColor whiteColor], NSBackgroundColorAttributeName: [NSColor colorWithWhite:0 alpha:0.6]};
	[label drawAtPoint:NSMakePoint(NSMinX(s), NSMaxY(s) + 4) withAttributes:attrs];
}
- (void)mouseDown:(NSEvent *)e {
	self.start = self.current = [self convertPoint:e.locationInWindow fromView:nil];
	self.dragging = YES;
	[self setNeedsDisplay:YES];
}
- (void)mouseDragged:(NSEvent *)e {
	self.current = [self convertPoint:e.locationInWindow fromView:nil];
	[self setNeedsDisplay:YES];
}
- (void)mouseUp:(NSEvent *)e {
	self.current = [self convertPoint:e.locationInWindow fromView:nil];
	self.dragging = NO;
	NSRect s = [self selection];
	NSRect inScreen = [self.window convertRectToScreen:s];
	if (s.size.width < 4 || s.size.height < 4) {
		// tek tıklama: tıklanan pencere (izleme modunda: tıklanan öğe, okunamazsa pencere)
		NSPoint q = evidenceToQuartz([self.window convertPointToScreen:self.current]);
		if (evidenceSelWatch) {
			[self pickAt:self.current]; // aynı öğedeyse ↑ ile seçilen seviye korunur
			if (e.modifierFlags & NSEventModifierFlagOption) { evidencePickToggle(); [self setNeedsDisplay:YES]; return; }
			if ([self finishPick]) return;
		}
		NSRect win = evidenceWindowAt(q);
		evidenceFinishSelection(win.size.width > 0, win);
		return;
	}
	NSPoint topLeft = evidenceToQuartz(NSMakePoint(NSMinX(inScreen), NSMaxY(inScreen)));
	NSRect region = NSMakeRect(topLeft.x, topLeft.y, inScreen.size.width, inScreen.size.height);
	evidenceWindowAt(NSMakePoint(NSMidX(region), NSMidY(region))); // izleme: bölgenin sahibi (bilgi ve öğeler için)
	evidenceFinishSelection(1, region);
}
// finishPick: öğe seçimini bitirir (⌥ ile seçilenler, yoksa vurgulanan); öğe yoksa NO.
- (BOOL)finishPick {
	double x, y, w, h;
	if (!evidencePickFinish(&x, &y, &w, &h)) return NO;
	evidenceFinishSelection(1, NSMakeRect(x, y, w, h));
	return YES;
}
- (void)keyDown:(NSEvent *)e {
	switch (e.keyCode) {
	case 53: evidenceFinishSelection(0, NSZeroRect); return; // Esc
	case 126: if (evidenceSelWatch && evidencePickLevel(1)) [self refreshHover]; return; // ↑
	case 125: if (evidenceSelWatch && evidencePickLevel(0)) [self refreshHover]; return; // ↓
	case 36: case 76: if (evidenceSelWatch) [self finishPick]; return; // Enter
	}
}
- (void)rightMouseDown:(NSEvent *)e { evidenceFinishSelection(0, NSZeroRect); }
@end

// evidenceStartSelection: Evidence pencerelerini gizler, her ekrana seçim katmanı açar. watch: izleme modu.
static void evidenceStartSelection(int watch) {
	evidenceSelWatch = watch;
	// cgo ARC'sız derler: statik diziler alloc/init ile (autorelease edilmesinler)
	if (evidenceOverlays == nil) evidenceOverlays = [[NSMutableArray alloc] init];
	if (evidenceHiddenWindows == nil) evidenceHiddenWindows = [[NSMutableArray alloc] init];
	[evidenceHiddenWindows removeAllObjects];
	// Etkinleştirme gizli uygulamanın pencerelerini geri getirir; o yüzden önce açıp hepsini ekrandan kaldırıyoruz
	// (aksi halde Evidence'ın penceresi seçilen bölgenin görüntüsüne girer). Geri getirmek çağıranın kararı.
	[NSApp unhide:nil];
	evidenceActivateApp();
	for (NSWindow *w in [NSApp windows]) {
		if ([w canBecomeMainWindow] && ([w isVisible] || [w isMiniaturized])) { [evidenceHiddenWindows addObject:w]; [w orderOut:nil]; }
	}
	for (NSScreen *screen in [NSScreen screens]) {
		NSWindow *w = [[EvidenceOverlayWindow alloc] initWithContentRect:screen.frame styleMask:NSWindowStyleMaskBorderless
			backing:NSBackingStoreBuffered defer:NO];
		w.level = NSScreenSaverWindowLevel;
		w.opaque = NO;
		w.backgroundColor = [NSColor clearColor];
		w.hasShadow = NO;
		w.releasedWhenClosed = NO;
		w.collectionBehavior = NSWindowCollectionBehaviorCanJoinAllSpaces | NSWindowCollectionBehaviorFullScreenAuxiliary;
		EvidenceSelectView *v = [[EvidenceSelectView alloc] initWithFrame:NSMakeRect(0, 0, screen.frame.size.width, screen.frame.size.height)];
		w.contentView = v;
		// Fare hareketi izleme alanından gelir: Evidence öne gelemese de çalışır (acceptsMouseMovedEvents yalnız anahtar
		// pencerede çalışır; ikisi birlikte her hareketi iki kez iletir).
		if (watch) evidenceTrackMouseAlways(v);
		if (screen == [NSScreen screens][0]) evidenceAddHint(v, watch);
		[v release];
		[w setFrame:screen.frame display:YES];
		[w makeKeyAndOrderFront:nil];
		[w makeFirstResponder:v];
		[evidenceOverlays addObject:w]; // dizi tutar; diziden çıkınca bırakılır
		[w release];
	}
}

void evidenceCancelSelection(void) { evidenceFinishSelection(0, NSZeroRect); }

// evidenceSelTracksMouse: ilk katman uygulama etkin değilken de fare hareketini alıyor mu; katman yoksa -1 (test).
static int evidenceSelTracksMouse(void) {
	if (evidenceOverlays.count == 0) return -1;
	return evidenceTracksMouseAlways([evidenceOverlays[0] contentView]);
}

// evidenceSelHoverAt: fare (Quartz) oradaymış gibi vurgular (test). Vurgu çıktıysa 1.
static int evidenceSelHoverAt(double x, double y) {
	for (NSWindow *w in evidenceOverlays) {
		NSPoint p = NSMakePoint(x, [[NSScreen screens][0] frame].size.height - y);
		if (!NSPointInRect(p, w.frame)) continue;
		EvidenceSelectView *v = (EvidenceSelectView *)w.contentView;
		[v pickAt:[v convertPoint:[w convertPointFromScreen:p] fromView:nil]];
		[v display];
		[CATransaction flush]; // testte olay döngüsü yok: çizim ekrana elle gönderilir
		return v.hover.size.width > 0;
	}
	return 0;
}

// evidenceTakeSelTarget: izleme seçiminin sahibi süreç ve penceresi.
static void evidenceTakeSelTarget(int *pid, unsigned int *wid) {
	*pid = evidenceSelPid;
	*wid = evidenceSelWid;
}

// evidenceRestoreWindows: seçimden önce görünür olan Evidence pencerelerini geri getirir.
static void evidenceRestoreWindows(void) {
	for (NSWindow *w in evidenceHiddenWindows) [w orderFront:nil];
	[evidenceHiddenWindows removeAllObjects];
}
*/
import "C"

import (
	"errors"
	"time"
	"unsafe"

	"evidence/internal/store"
)

// selectRegion: seçim katmanını açar ve kullanıcının seçimini bekler (goroutine'den çağrılır).
func selectRegion(dispatch func(func())) (store.XRayRect, error) { return selectWith(dispatch, false) }

// selectWatchTarget: izleme modunda seçim (öğe, pencere ya da bölge).
func selectWatchTarget(dispatch func(func())) (watchTarget, error) {
	r, err := selectWith(dispatch, true)
	if err != nil {
		return watchTarget{}, err
	}
	var pid C.int
	var wid C.uint
	var els []unsafe.Pointer
	ch := make(chan struct{})
	dispatch(func() { C.evidenceTakeSelTarget(&pid, &wid); els = takePicked(); close(ch) })
	<-ch
	return watchTarget{rect: r, pid: int(pid), wid: uint32(wid), elems: els}, nil
}

func selectWith(dispatch func(func()), watch bool) (store.XRayRect, error) {
	mode := C.int(0) // 1: izleme; 2: izleme ama öğeler okunamıyor (ipucu izni anlatır)
	if watch {
		mode = 1
		if accessibilityPermission(false) != "granted" {
			mode = 2
		}
	}
	ch := make(chan selection, 1)
	selMu.Lock()
	if selCh != nil {
		selMu.Unlock()
		return store.XRayRect{}, errors.New("başka bir seçim sürüyor")
	}
	selCh = ch
	selMu.Unlock()
	dispatch(func() { C.evidenceStartSelection(mode) })
	select {
	case s := <-ch:
		if !s.ok {
			return store.XRayRect{}, errSelectionCancelled
		}
		return s.rect, nil
	case <-time.After(3 * time.Minute):
		dispatch(func() { C.evidenceCancelSelection() })
		return store.XRayRect{}, errSelectionCancelled
	}
}

// restoreWindows: seçimden önce açık olan Evidence pencerelerini geri getirir (ana iş parçacığında).
func restoreWindows() { C.evidenceRestoreWindows() }

// cancelSelection: açık seçim katmanını kapatır (ana iş parçacığında çağrılır).
func cancelSelection() { C.evidenceCancelSelection() }

// selTracksMouse: seçim katmanı açık mı ve uygulama etkin değilken de fare hareketini alıyor mu (izleme vurgusu).
func selTracksMouse() (open, tracks bool) {
	r := C.evidenceSelTracksMouse()
	return r >= 0, r == 1
}

func selHoverAt(x, y int) bool { return C.evidenceSelHoverAt(C.double(x), C.double(y)) == 1 }
