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
static NSView *evidenceSelView = nil; // farenin olduğu ekranın katmanı
static int evidenceSelHeld = 1; // izleme seçimi: ⌘ basılı mı (değilken katman tıklamaları alttaki uygulamaya bırakır)
static pid_t evidenceSelPid = 0;
static CGWindowID evidenceSelWid = 0;

// Nokta dönüşümü ve noktadaki pencere: overlay_win_darwin.go.
extern NSPoint evidenceToQuartz(NSPoint p);
extern NSRect evidenceWindowAtPoint(NSPoint q, pid_t *pid, CGWindowID *wid);
static NSRect evidenceWindowAt(NSPoint q) { return evidenceWindowAtPoint(q, &evidenceSelPid, &evidenceSelWid); }

extern void evidenceHideHint(void);
static void evidenceFinishSelection(int ok, NSRect quartz) {
	evidenceHideHint();
	evidenceSelView = nil;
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
extern void evidenceShowHint(NSScreen *screen, int watch);
extern void evidenceTrackMouseAlways(NSView *v);
extern void evidenceActivateApp(void);
extern int evidenceTracksMouseAlways(NSView *v);
extern void evidenceDrawLayer(NSRect r);
extern void evidenceDrawPicked(NSRect r, NSRect bounds);
extern void evidenceDrawHover(NSRect r, NSRect bounds);
extern void evidenceDrawSelection(NSRect s);
extern void evidenceDrawTrail(NSRect r, NSRect bounds, const char *text);

@interface EvidenceSelectView : NSView
@property NSPoint start;
@property NSPoint current;
@property BOOL dragging;
@property NSRect hover; // izleme modu: fare altındaki öğe (Quartz)
@property CGFloat wheel; // biriken tekerlek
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
	if (evidenceSelView != self) { // fare başka ekrana geçti: eski ekranın vurgusu silinir
		((EvidenceSelectView *)evidenceSelView).hover = NSZeroRect;
		[evidenceSelView setNeedsDisplay:YES];
		evidenceSelView = self;
	}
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
// Tekerlek katman değiştirir: seçimde klavye odağı izlenen uygulamada kalır, ok tuşları katmana gelmeyebilir.
- (void)scrollWheel:(NSEvent *)e {
	if (!evidenceSelWatch || e.momentumPhase != NSEventPhaseNone) return;
	self.wheel += e.scrollingDeltaY;
	if (fabs(self.wheel) < (e.hasPreciseScrollingDeltas ? 24 : 1)) return;
	if (evidencePickLevel(self.wheel > 0)) [self refreshHover];
	self.wheel = 0;
}
- (void)mouseMoved:(NSEvent *)e {
	if (!evidenceSelWatch || self.dragging) return;
	[self pickAt:[self convertPoint:e.locationInWindow fromView:nil]];
}
- (void)drawPicked {
	double x, y, w, h;
	for (int i = 0; evidencePickRect(i, &x, &y, &w, &h); i++) evidenceDrawPicked([self viewRectFromQuartz:NSMakeRect(x, y, w, h)], self.bounds);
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
	if (evidenceSelWatch && !evidenceSelHeld) { [self drawPicked]; return; } // uygulama kullanılıyor: ekran kararmaz
	[[NSColor colorWithWhite:0 alpha:0.28] set];
	NSRectFill(self.bounds);
	if (evidenceSelWatch && !self.dragging) [self drawPicked];
	if (evidenceSelWatch && !self.dragging && self.hover.size.width > 0) {
		NSRect v = [self viewRectFromQuartz:self.hover];
		[[NSColor clearColor] set];
		NSRectFillUsingOperation(v, NSCompositingOperationClear);
		[self drawLayers];
		evidenceDrawHover(v, self.bounds);
	}
	if (evidenceSelWatch && !self.dragging && evidenceSelView == self) {
		// yol öğenin yanında; öğe yoksa (uygulama okunamıyor) neden, farenin yanında
		NSRect at = self.hover.size.width > 0 ? [self viewRectFromQuartz:self.hover] : NSMakeRect(self.current.x + 12, self.current.y + 8, 0, 0);
		char *trail = evidencePickTrail();
		evidenceDrawTrail(at, self.bounds, trail);
		free(trail);
	}
	if (!self.dragging) return;
	NSRect s = [self selection];
	evidenceDrawSelection(s);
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
			// görünen vurgu seçilir; yeniden sorulursa tarayıcı başka (bayat) bir öğe dönebilir
			if (!NSPointInRect(self.current, [self viewRectFromQuartz:self.hover])) [self pickAt:self.current];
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

// evidenceSelSetHeld: izleme seçiminde ⌘ basıldı / bırakıldı. Basılıyken katman fareyi alır (uygulama tıklamayı
// görmez), bırakılınca tıklamalar uygulamaya geçer. Süren sürükleme bitmeden değişmez.
static void evidenceSelSetHeld(int held) {
	if (!evidenceSelWatch || held == evidenceSelHeld) return;
	for (NSWindow *w in evidenceOverlays) if (((EvidenceSelectView *)w.contentView).dragging) return;
	evidenceSelHeld = held;
	for (NSWindow *w in evidenceOverlays) {
		EvidenceSelectView *v = (EvidenceSelectView *)w.contentView;
		w.ignoresMouseEvents = held ? NO : YES;
		v.hover = NSZeroRect;
		[v setNeedsDisplay:YES];
	}
}

// evidenceSelTick: seçim sürerken tuşa her çağrıda, fareye hover'da ve tuşa basılınca bakar (sıklık
// overlay_ui_darwin.go'da); fare durunca yeniden sorar, çünkü tarayıcı ilk soruya önceki noktanın öğesini dönebiliyor.
void evidenceSelTick(int hover) {
	static NSPoint last;
	static int still = 0;
	int was = evidenceSelHeld;
	evidenceSelSetHeld(([NSEvent modifierFlags] & NSEventModifierFlagCommand) ? 1 : 0);
	if (!evidenceSelWatch || !evidenceSelHeld || (was && !hover)) return;
	NSPoint p = [NSEvent mouseLocation];
	still = (was && NSEqualPoints(p, last)) ? still + 1 : 0;
	last = p;
	if (still != 0 && still != 3 && still != 9) return;
	for (NSWindow *w in evidenceOverlays) {
		EvidenceSelectView *v = (EvidenceSelectView *)w.contentView;
		if (NSPointInRect(p, w.frame) && !v.dragging) [v pickAt:[v convertPoint:[w convertPointFromScreen:p] fromView:nil]];
	}
}

// evidenceSelPassesClicks: katman tıklamaları alttaki uygulamaya bırakıyor mu; katman yoksa -1 (test).
static int evidenceSelPassesClicks(void) {
	return evidenceOverlays.count == 0 ? -1 : [evidenceOverlays[0] ignoresMouseEvents] ? 1 : 0;
}

// evidenceStartSelection: Evidence pencerelerini gizler, her ekrana seçim katmanı açar. watch: izleme modu.
static void evidenceStartSelection(int watch) {
	evidenceSelWatch = watch;
	evidenceSelHeld = watch ? 0 : 1;
	// cgo ARC'sız derler: statik diziler alloc/init ile (autorelease edilmesinler)
	if (evidenceOverlays == nil) evidenceOverlays = [[NSMutableArray alloc] init];
	if (evidenceHiddenWindows == nil) evidenceHiddenWindows = [[NSMutableArray alloc] init];
	[evidenceHiddenWindows removeAllObjects];
	// Etkinleştirme gizli uygulamanın pencerelerini geri getirir; o yüzden önce açıp hepsini ekrandan kaldırıyoruz
	// (aksi halde Evidence'ın penceresi seçilen bölgenin görüntüsüne girer). Geri getirmek çağıranın kararı.
	// İzlemede etkinleşmez: odak izlenen uygulamada kalır (açık menüsü kapanmasın).
	if (watch) [NSApp unhideWithoutActivation];
	else { [NSApp unhide:nil]; evidenceActivateApp(); }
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
		[v release];
		[w setFrame:screen.frame display:YES];
		w.ignoresMouseEvents = watch ? YES : NO; // izlemede ⌘ basılınca açılır (evidenceSelSetHeld)
		[w orderFrontRegardless];
		if (!watch || [NSApp isActive]) [w makeKeyWindow];
		[w makeFirstResponder:v];
		[evidenceOverlays addObject:w]; // dizi tutar; diziden çıkınca bırakılır
		[w release];
	}
	evidenceShowHint([NSScreen screens][0], watch);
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

// selHold: izleme seçiminde ⌘ basılmış / bırakılmış gibi (test); selPassesClicks: tıklamalar uygulamaya mı gidiyor.
func selHold(held bool)     { C.evidenceSelSetHeld(boolC(held)) }
func selPassesClicks() bool { return C.evidenceSelPassesClicks() == 1 }
