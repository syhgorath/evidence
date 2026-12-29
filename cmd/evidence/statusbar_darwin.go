//go:build webview && darwin

package main

// Menü çubuğu simgesi (NSStatusItem), "kapat = gizle" ve ekran kaydı izni (CoreGraphics).
// Pencere kapatılınca (kırmızı düğme, ⌘W) uygulama çıkmaz: pencere gizlenir, Dock simgesi kalkar
// (accessory), menü çubuğu simgesi ve global kısayol çalışmaya devam eder. Çıkış: ⌘Q ya da menüden "Çık".
// //export'lu geri çağırmalar hotkey_export_darwin.go'dadır.

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework CoreGraphics
#import <Cocoa/Cocoa.h>
#import <CoreGraphics/CoreGraphics.h>
#include <stdlib.h>

extern void evidenceMenuCapture(void);
extern void evidenceMenuWatch(void);
extern void evidenceMenuWatchGoto(void);
extern void evidenceMenuWatchStop(void);

// evidenceOrderFrontWindows: uygulamanın asıl pencerelerini (başlık çubuklu, panel olmayan) öne getirir.
// Çerçevesiz yardımcı pencereler (izleme çerçevesi, menü çubuğu, seçim katmanı) ve paneller (izleme paneli)
// kendi akışlarına aittir: hepsi öne getirilseydi gizlenmiş izleme çerçevesi form her açıldığında (Detay,
// Durdur sonrası özet) bulunulan masaüstünde yeniden belirirdi. canBecomeMainWindow kullanılmaz: gizli
// pencerede NO döner, gizlenmiş ana pencere geri gelmezdi.
static void evidenceOrderFrontWindows(void) {
	for (NSWindow *w in [NSApp windows]) {
		if (!(w.styleMask & NSWindowStyleMaskTitled) || [w isKindOfClass:[NSPanel class]]) continue;
		if ([w isMiniaturized]) [w deminiaturize:nil];
		[w makeKeyAndOrderFront:nil];
	}
}

void evidenceShowWindow(void) { // reopen_darwin.go da çağırır
	[NSApp setActivationPolicy:NSApplicationActivationPolicyRegular];
	[NSApp unhide:nil];
	evidenceOrderFrontWindows();
	[NSApp activateIgnoringOtherApps:YES];
}

void evidenceHideWindow(void) {
	for (NSWindow *w in [NSApp windows]) [w orderOut:nil];
	[NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory];
}

// EvidenceWatchRow: menüdeki açık izleme satırı: tıklayınca hedefe gider, sağdaki ✕ izlemeyi durdurur.
@interface EvidenceWatchRow : NSView
@property (retain) NSTextField *label;
@end
@implementation EvidenceWatchRow
- (instancetype)initWithFrame:(NSRect)f {
	self = [super initWithFrame:f];
	self.label = [NSTextField labelWithString:@""];
	self.label.frame = NSMakeRect(14, 3, f.size.width - 50, 18);
	self.label.lineBreakMode = NSLineBreakByTruncatingTail;
	self.label.font = [NSFont menuFontOfSize:0];
	[self addSubview:self.label];
	NSButton *x = [NSButton buttonWithTitle:@"✕" target:self action:@selector(stop:)];
	x.bordered = NO;
	x.frame = NSMakeRect(f.size.width - 32, 2, 22, 20);
	x.toolTip = @"İzlemeyi durdur";
	[self addSubview:x];
	return self;
}
- (void)drawRect:(NSRect)dirty {
	BOOL hi = self.enclosingMenuItem.isHighlighted;
	if (hi) { [[NSColor selectedContentBackgroundColor] set]; NSRectFill(NSInsetRect(self.bounds, 5, 0)); }
	self.label.textColor = hi ? [NSColor selectedMenuItemTextColor] : [NSColor labelColor];
}
- (void)mouseUp:(NSEvent *)e {
	[self.enclosingMenuItem.menu cancelTracking];
	evidenceMenuWatchGoto();
}
- (void)stop:(id)sender {
	[self.enclosingMenuItem.menu cancelTracking];
	evidenceMenuWatchStop();
}
@end

@interface EvidenceMenuTarget : NSObject
@end
@implementation EvidenceMenuTarget
- (void)capture:(id)sender { evidenceMenuCapture(); }
- (void)watch:(id)sender { evidenceMenuWatch(); }
- (void)watchGoto:(id)sender { evidenceMenuWatchGoto(); }
- (void)watchStop:(id)sender { evidenceMenuWatchStop(); }
- (void)show:(id)sender { evidenceShowWindow(); }
- (void)hideWindow:(id)sender { evidenceHideWindow(); }
- (void)quit:(id)sender { [NSApp terminate:nil]; }
@end

static NSStatusItem *evidenceStatusItem = nil;
static NSMenuItem *evidenceInfoItem = nil;
// Açık izleme: menünün başında hedef satırı (tıklayınca ona gider), durdurma ve ayraç; izleme yokken gizli.
static NSMenuItem *evidenceWatchItem = nil, *evidenceWatchStopItem = nil, *evidenceWatchSep = nil;
static int evidenceFixedCount = 0, evidenceWatching = 0;
static EvidenceMenuTarget *evidenceTarget = nil;

// Şablon simge: vizör köşeleri + nokta (menü çubuğunda açık/koyu temaya göre renklenir).
static NSImage *evidenceStatusImage(void) {
	NSImage *img = [NSImage imageWithSize:NSMakeSize(18, 18) flipped:NO drawingHandler:^BOOL(NSRect r) {
		[[NSColor blackColor] set];
		CGFloat a = 4.2, lo = 2.5, hi = 15.5;
		NSBezierPath *p = [NSBezierPath bezierPath];
		[p setLineWidth:1.7];
		[p setLineCapStyle:NSLineCapStyleRound];
		[p setLineJoinStyle:NSLineJoinStyleRound];
		// sol üst, sağ üst, sol alt, sağ alt
		[p moveToPoint:NSMakePoint(lo, hi - a)]; [p lineToPoint:NSMakePoint(lo, hi)]; [p lineToPoint:NSMakePoint(lo + a, hi)];
		[p moveToPoint:NSMakePoint(hi - a, hi)]; [p lineToPoint:NSMakePoint(hi, hi)]; [p lineToPoint:NSMakePoint(hi, hi - a)];
		[p moveToPoint:NSMakePoint(lo, lo + a)]; [p lineToPoint:NSMakePoint(lo, lo)]; [p lineToPoint:NSMakePoint(lo + a, lo)];
		[p moveToPoint:NSMakePoint(hi - a, lo)]; [p lineToPoint:NSMakePoint(hi, lo)]; [p lineToPoint:NSMakePoint(hi, lo + a)];
		[p stroke];
		[[NSBezierPath bezierPathWithOvalInRect:NSMakeRect(9 - 2.8, 9 - 2.8, 5.6, 5.6)] fill];
		return YES;
	}];
	[img setTemplate:YES];
	return img;
}

static NSMenuItem *evidenceAddItem(NSMenu *m, NSString *title, SEL action, NSString *key, NSUInteger mods) {
	NSMenuItem *it = [[NSMenuItem alloc] initWithTitle:title action:action keyEquivalent:key];
	[it setTarget:evidenceTarget];
	if ([key length] > 0) [it setKeyEquivalentModifierMask:mods];
	[m addItem:it];
	return it;
}

static void evidenceInstallStatusItem(const char *chotkey, const char *cwatch) {
	if (evidenceStatusItem != nil) return;
	evidenceTarget = [[EvidenceMenuTarget alloc] init];
	NSString *hk = [NSString stringWithUTF8String:chotkey];

	evidenceStatusItem = [[NSStatusBar systemStatusBar] statusItemWithLength:NSVariableStatusItemLength];
	evidenceStatusItem.button.image = evidenceStatusImage();
	evidenceStatusItem.button.imagePosition = NSImageLeft;
	evidenceStatusItem.button.toolTip = @"Evidence";

	NSMenu *menu = [[NSMenu alloc] init];
	evidenceWatchItem = evidenceAddItem(menu, @"", @selector(watchGoto:), @"", 0);
	EvidenceWatchRow *row = [[EvidenceWatchRow alloc] initWithFrame:NSMakeRect(0, 0, 360, 24)];
	evidenceWatchItem.view = row;
	[row release];
	NSString *wk2 = [NSString stringWithUTF8String:cwatch];
	evidenceWatchStopItem = evidenceAddItem(menu, [wk2 length] > 0 ? [NSString stringWithFormat:@"İzlemeyi durdur  %@", wk2] : @"İzlemeyi durdur",
		@selector(watchStop:), @"", 0);
	evidenceWatchSep = [NSMenuItem separatorItem];
	[menu addItem:evidenceWatchSep];
	[evidenceWatchItem setHidden:YES];
	[evidenceWatchStopItem setHidden:YES];
	[evidenceWatchSep setHidden:YES];
	NSString *cap = [hk length] > 0 ? [NSString stringWithFormat:@"Bulgu yakala  %@", hk] : @"Bulgu yakala";
	evidenceAddItem(menu, cap, @selector(capture:), @"", 0);
	NSString *wk = [NSString stringWithUTF8String:cwatch];
	evidenceAddItem(menu, [wk length] > 0 ? [NSString stringWithFormat:@"İzle…  %@", wk] : @"İzle…", @selector(watch:), @"", 0);
	evidenceAddItem(menu, @"Evidence'ı aç", @selector(show:), @"", 0);
	[menu addItem:[NSMenuItem separatorItem]];
	evidenceInfoItem = [[NSMenuItem alloc] initWithTitle:@"…" action:nil keyEquivalent:@""];
	[evidenceInfoItem setEnabled:NO];
	[menu addItem:evidenceInfoItem];
	[menu addItem:[NSMenuItem separatorItem]];
	evidenceAddItem(menu, @"Çık", @selector(quit:), @"q", NSEventModifierFlagCommand);
	evidenceStatusItem.menu = menu;

	// Kapat = gizle: kırmızı düğme ve ⌘W pencereyi gizler, uygulamayı kapatmaz.
	for (NSWindow *w in [NSApp windows]) {
		NSButton *b = [w standardWindowButton:NSWindowCloseButton];
		[b setTarget:evidenceTarget];
		[b setAction:@selector(hideWindow:)];
	}
	NSMenuItem *winItem = [[NSMenuItem alloc] init];
	NSMenu *winMenu = [[NSMenu alloc] initWithTitle:@"Window"];
	evidenceAddItem(winMenu, @"Close Window", @selector(hideWindow:), @"w", NSEventModifierFlagCommand);
	NSMenuItem *mini = [winMenu addItemWithTitle:@"Minimize" action:@selector(performMiniaturize:) keyEquivalent:@"m"];
	[mini setKeyEquivalentModifierMask:NSEventModifierFlagCommand];
	[winItem setSubmenu:winMenu];
	[[NSApp mainMenu] addItem:winItem];
}

// evidenceStatusTitle: simgenin yanı: izleme sürüyorsa kırmızı ⏺, onay bekleyen varsa sayısı.
static void evidenceStatusTitle(void) {
	NSMutableAttributedString *t = [[NSMutableAttributedString alloc] init];
	if (evidenceWatching) {
		NSAttributedString *dot = [[NSAttributedString alloc] initWithString:@" ⏺"
			attributes:@{NSForegroundColorAttributeName: [NSColor systemRedColor]}];
		[t appendAttributedString:dot];
		[dot release];
	}
	if (evidenceFixedCount > 0) {
		NSAttributedString *n = [[NSAttributedString alloc] initWithString:[NSString stringWithFormat:@" %d", evidenceFixedCount]];
		[t appendAttributedString:n];
		[n release];
	}
	evidenceStatusItem.button.attributedTitle = t;
	[t release];
}

// evidenceSetStatus: onay bekleyen sayısı simgenin yanında; bilgi satırı menüde.
static void evidenceSetStatus(int fixed, int active) {
	if (evidenceStatusItem == nil) return;
	evidenceFixedCount = fixed;
	evidenceStatusTitle();
	evidenceInfoItem.title = [NSString stringWithFormat:@"Onay bekleyen %d · aktif %d", fixed, active];
}

// evidenceSetWatchMenu: açık izlemenin menü satırı (boş: izleme yok).
static void evidenceSetWatchMenu(const char *ctitle) {
	if (evidenceStatusItem == nil) return;
	NSString *title = [NSString stringWithUTF8String:ctitle];
	BOOL on = title.length > 0;
	evidenceWatching = on;
	evidenceWatchItem.title = on ? [NSString stringWithFormat:@"⏺ %@", title] : @"";
	((EvidenceWatchRow *)evidenceWatchItem.view).label.stringValue = evidenceWatchItem.title;
	evidenceWatchItem.view.toolTip = @"Tıklayınca izlenen uygulamaya gider ve çerçeveyi gösterir; ✕ izlemeyi durdurur";
	[evidenceWatchItem setHidden:!on];
	[evidenceWatchStopItem setHidden:!on];
	[evidenceWatchSep setHidden:!on];
	evidenceStatusTitle();
}

static void evidenceTerminate(void) { [NSApp terminate:nil]; }

static int evidenceScreenPreflight(void) { return CGPreflightScreenCaptureAccess() ? 1 : 0; }
static int evidenceScreenRequest(void) { return CGRequestScreenCaptureAccess() ? 1 : 0; }
*/
import "C"

import (
	"sync"
	"unsafe"
)

var (
	menuMu        sync.Mutex
	menuCaptureFn func()
	menuWatchFn   func()
)

// installStatusItem: ana iş parçacığında (webview.New sonrası, Run öncesi).
func installStatusItem(hotkeyLabel string, onCapture func(), watchLabel string, onWatch func()) {
	menuMu.Lock()
	menuCaptureFn, menuWatchFn = onCapture, onWatch
	menuMu.Unlock()
	cs, cw := C.CString(hotkeyLabel), C.CString(watchLabel)
	defer C.free(unsafe.Pointer(cs))
	defer C.free(unsafe.Pointer(cw))
	C.evidenceInstallStatusItem(cs, cw)
	handleReopen()
}

func fireMenuWatch() {
	menuMu.Lock()
	fn := menuWatchFn
	menuMu.Unlock()
	if fn != nil {
		fn()
	}
}

func fireMenuCapture() {
	menuMu.Lock()
	fn := menuCaptureFn
	menuMu.Unlock()
	if fn != nil {
		fn()
	}
}

// setStatus: ana iş parçacığında.
func setStatus(fixed, active int) { C.evidenceSetStatus(C.int(fixed), C.int(active)) }

// setWatchMenu: ana iş parçacığında; boş başlık menüdeki izleme satırlarını gizler.
func setWatchMenu(title string) {
	cs := C.CString(title)
	defer C.free(unsafe.Pointer(cs))
	C.evidenceSetWatchMenu(cs)
}

// showWindow: ana iş parçacığında; uygulamayı Dock'a geri getirip öne alır.
func showWindow() { C.evidenceShowWindow() }

// orderFrontWindows: ana iş parçacığında; showWindow'un pencere kısmı (uygulamayı etkinleştirmez).
func orderFrontWindows() { C.evidenceOrderFrontWindows() }

// screenPermission: bu süreç ekranı kaydedebilir mi (istem göstermez). macOS izni yeniden başlatmada uygular.
func screenPermission() string {
	if C.evidenceScreenPreflight() == 1 {
		return "granted"
	}
	return "denied"
}

// requestScreenPermission: ilk seferde sistem istemini gösterir ve uygulamayı Ayarlar listesine ekler.
// Ana iş parçacığında çağrılmalı.
func requestScreenPermission() bool { return C.evidenceScreenRequest() == 1 }

// terminateApp: ana iş parçacığında.
func terminateApp() { C.evidenceTerminate() }
