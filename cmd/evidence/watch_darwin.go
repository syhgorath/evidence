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
extern void evidenceWatchDetailPressed(void);
extern void evidenceWatchStartPressed(void);
extern void evidenceWatchClicked(double x, double y);

static NSWindow *evWatchFrame = nil;
// evWatchAnchor: izlenen pencere (CGWindowID). Doluysa çerçeve ve panel yalnız izlenen yerin önünde o pencere
// varken görünür; önüne başka bir pencere (Evidence dahil) gelince gizlenir. macOS başka bir uygulamanın
// penceresinin hemen üstüne dizmeye izin vermediği için (orderWindow:relativeTo: en öne çıkarır) böyle.
static unsigned int evWatchAnchor = 0;
static int evWatchShown = 0; // izleme kapandıktan sonra gelen "öne getir" çağrısı çerçeveyi yeniden açmasın
static NSPanel *evWatchPanel = nil;
static NSTextField *evWatchLabel = nil;
static NSButton *evWatchDetail = nil; // yalnız kayıt sürerken görünür
static NSButton *evWatchStart = nil;  // yalnız hazır beklerken görünür (Detay'ın yerinde)
static id evWatchMonitor = nil;

@interface EvidenceWatchFrameView : NSView
@property BOOL recording;
@property (retain) NSArray *marks; // çoklu seçimde öğelerin yerleri (görünüm koordinatı, NSValue)
@end
@implementation EvidenceWatchFrameView
// İki tonlu kesik çizgi: koyu alt çizgi + üstte açık (hazır) ya da kırmızı (kayıt) kesikler; her zeminde görünür.
- (void)drawRect:(NSRect)dirty {
	NSBezierPath *p = [NSBezierPath bezierPathWithRoundedRect:NSInsetRect(self.bounds, 2, 2) xRadius:4 yRadius:4];
	p.lineWidth = 3;
	[[NSColor colorWithWhite:0 alpha:0.7] set];
	[p stroke];
	CGFloat dash[2] = {7, 5};
	[p setLineDash:dash count:2 phase:0];
	p.lineWidth = 2;
	[(self.recording ? [NSColor colorWithRed:1 green:0.27 blue:0.27 alpha:1] : [NSColor colorWithWhite:1 alpha:0.95]) set];
	[p stroke];
	[[NSColor colorWithRed:1 green:0.6 blue:0.1 alpha:0.9] set];
	for (NSValue *m in self.marks) NSFrameRectWithWidth(m.rectValue, 1.5);
}
@end

// Kenarlıksız panel normalde anahtar pencere olamaz; düğmeye ilk tıklama da ona gitmez. İkisi de açılır.
@interface EvidenceWatchPanel : NSPanel
@end
@implementation EvidenceWatchPanel
- (BOOL)canBecomeKeyWindow { return YES; }
- (BOOL)canBecomeMainWindow { return NO; }
@end

@interface EvidenceFirstMouseButton : NSButton
@end
@implementation EvidenceFirstMouseButton
- (BOOL)acceptsFirstMouse:(NSEvent *)e { return YES; }
@end

@interface EvidenceWatchTarget : NSObject
@end
@implementation EvidenceWatchTarget
- (void)stop:(id)sender { evidenceWatchStopPressed(); }
- (void)detail:(id)sender { evidenceWatchDetailPressed(); }
- (void)start:(id)sender { evidenceWatchStartPressed(); }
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
	// Yalnız seçimin yapıldığı masaüstünde (Space) durur: kullanıcı başka masaüstüne geçince peşinden gelmez,
	// izlediği yerde kalır ("tüm masaüstlerinde" bayrağı her ekranda gösteriyordu). Tam ekran uygulamanın
	// masaüstünde de görünebilir; ⌘` pencere döngüsüne girmez.
	w.collectionBehavior = NSWindowCollectionBehaviorIgnoresCycle | NSWindowCollectionBehaviorFullScreenAuxiliary;
}

static void evWatchCreate(void) {
	[NSApplication sharedApplication]; // uygulamada zaten var; testte NSApp'i kurar (pencereler [NSApp windows]'a girsin)
	evWatchFrame = [[NSWindow alloc] initWithContentRect:NSMakeRect(0, 0, 10, 10) styleMask:NSWindowStyleMaskBorderless
		backing:NSBackingStoreBuffered defer:NO];
	evWatchSetupWindow(evWatchFrame);
	evWatchFrame.ignoresMouseEvents = YES;
	EvidenceWatchFrameView *fv = [[EvidenceWatchFrameView alloc] initWithFrame:NSMakeRect(0, 0, 10, 10)];
	evWatchFrame.contentView = fv;
	[fv release];

	evWatchPanel = [[EvidenceWatchPanel alloc] initWithContentRect:NSMakeRect(0, 0, 390, 28)
		styleMask:NSWindowStyleMaskBorderless | NSWindowStyleMaskNonactivatingPanel backing:NSBackingStoreBuffered defer:NO];
	evWatchSetupWindow(evWatchPanel);
	evWatchPanel.hidesOnDeactivate = NO; // Evidence öndeki uygulama değilken de görünsün
	evWatchPanel.becomesKeyOnlyIfNeeded = YES;
	NSView *bg = [[NSView alloc] initWithFrame:NSMakeRect(0, 0, 390, 28)];
	bg.wantsLayer = YES;
	bg.layer.backgroundColor = [[NSColor colorWithWhite:0.08 alpha:0.9] CGColor];
	bg.layer.borderColor = [[NSColor colorWithWhite:1 alpha:0.35] CGColor]; // koyu zeminde de kenarı seçilsin
	bg.layer.borderWidth = 1;
	bg.layer.cornerRadius = 7;
	// Panel her sistem temasında koyu: açık temada düğme yazısı koyu çizilip koyu zeminde okunmuyordu.
	bg.appearance = [NSAppearance appearanceNamed:NSAppearanceNameDarkAqua];
	evWatchLabel = [[NSTextField labelWithString:@""] retain];
	evWatchLabel.frame = NSMakeRect(10, 6, 236, 16);
	evWatchLabel.lineBreakMode = NSLineBreakByTruncatingTail;
	evWatchLabel.textColor = [NSColor whiteColor];
	evWatchLabel.font = [NSFont monospacedDigitSystemFontOfSize:11 weight:NSFontWeightMedium];
	[bg addSubview:evWatchLabel];
	evWatchTarget = [[EvidenceWatchTarget alloc] init];
	// Detay: kaydı bitirmeden o ana kadarkini formda gösterir; Durdur: izlemeyi bitirir.
	evWatchDetail = [[EvidenceFirstMouseButton alloc] initWithFrame:NSMakeRect(250, 3, 64, 22)];
	evWatchDetail.title = @"Detay";
	evWatchDetail.bezelStyle = NSBezelStyleRounded;
	evWatchDetail.controlSize = NSControlSizeSmall;
	evWatchDetail.font = [NSFont systemFontOfSize:11 weight:NSFontWeightRegular];
	evWatchDetail.target = evWatchTarget;
	evWatchDetail.action = @selector(detail:);
	evWatchDetail.hidden = YES;
	[bg addSubview:evWatchDetail];
	// Başla: çerçevenin içine tıklamadan kaydı başlatır (hazırken Detay'ın yerinde).
	evWatchStart = [[EvidenceFirstMouseButton alloc] initWithFrame:NSMakeRect(250, 3, 64, 22)];
	evWatchStart.title = @"Başla";
	evWatchStart.bezelStyle = NSBezelStyleRounded;
	evWatchStart.controlSize = NSControlSizeSmall;
	evWatchStart.font = [NSFont systemFontOfSize:11 weight:NSFontWeightSemibold];
	evWatchStart.target = evWatchTarget;
	evWatchStart.action = @selector(start:);
	[bg addSubview:evWatchStart];
	EvidenceFirstMouseButton *stop = [[[EvidenceFirstMouseButton alloc] initWithFrame:NSMakeRect(320, 3, 64, 22)] autorelease];
	stop.title = @"Durdur";
	stop.bezelStyle = NSBezelStyleRounded;
	stop.controlSize = NSControlSizeSmall;
	stop.font = [NSFont systemFontOfSize:11 weight:NSFontWeightSemibold];
	stop.target = evWatchTarget;
	stop.action = @selector(stop:);
	stop.controlSize = NSControlSizeSmall;
	stop.bezelStyle = NSBezelStyleRounded;
	[bg addSubview:stop];
	evWatchPanel.contentView = bg;
	[bg release];
}

// evidenceWatchTopAt: Quartz noktasında en öndeki sıradan pencere (çerçeve ve panel hariç; Evidence'ınkiler dahil).
static unsigned int evidenceWatchTopAt(CGPoint q) {
	unsigned int found = 0;
	CFArrayRef list = CGWindowListCopyWindowInfo(kCGWindowListOptionOnScreenOnly | kCGWindowListExcludeDesktopElements, kCGNullWindowID);
	if (list == NULL) return 0;
	for (NSDictionary *w in (NSArray *)list) {
		unsigned int n = [w[(id)kCGWindowNumber] unsignedIntValue];
		if ([w[(id)kCGWindowLayer] intValue] != 0 || n == (unsigned int)evWatchFrame.windowNumber || n == (unsigned int)evWatchPanel.windowNumber) continue;
		if ([w[(id)kCGWindowAlpha] doubleValue] < 0.1) continue; // görünmez (saydam) pencereler örtmez
		CGRect r;
		if (CGRectMakeWithDictionaryRepresentation((CFDictionaryRef)w[(id)kCGWindowBounds], &r) && CGRectContainsPoint(r, q)) { found = n; break; }
	}
	CFRelease(list);
	return found;
}

// evidenceWatchRaise: çerçeve ve paneli gösterir ya da (izlenen yerin önünde başka pencere varsa) gizler.
// Hedefin ortası (Quartz) verilir; izleme döngüsü her örnekte çağırır.
static void evidenceWatchRaise(double cx, double cy) {
	if (evWatchFrame == nil || !evWatchShown) return;
	// Panel hiç gizlenmez (Durdur her zaman erişilebilir); çerçeve, önüne başka pencere gelince gizlenir.
	[evWatchPanel orderFrontRegardless];
	BOOL covered = evWatchAnchor != 0 && evidenceWatchTopAt(CGPointMake(cx, cy)) != evWatchAnchor;
	if (covered) [evWatchFrame orderOut:nil];
	else [evWatchFrame orderFrontRegardless];
}

static void evidenceWatchSetAnchor(unsigned int wid) { evWatchAnchor = wid; }

// evidenceWatchOnActiveSpace: kullanıcı çerçevenin (seçimin yapıldığı) masaüstünde mi.
static int evidenceWatchOnActiveSpace(void) { return (evWatchFrame != nil && evWatchFrame.isOnActiveSpace) ? 1 : 0; }

// evWatchPanelIn: panelin yeri (Cocoa): çerçevenin üstü, sığmazsa altı, o da sığmazsa (ekranı dolduran pencere)
// çerçevenin içinde sağ üst köşe. Her durumda vis'e (menü çubuğu ve Dock dışı görünür alan) sıkıştırılır; panel
// ekran dışına düşüp Durdur kaybolmasın.
static NSRect evWatchPanelIn(NSRect r, NSRect vis) {
	const CGFloat W = 390, H = 28, gap = 4;
	NSRect pr = NSMakeRect(NSMaxX(r) - W, NSMaxY(r) + gap, W, H); // üstte
	if (NSMaxY(pr) > NSMaxY(vis) - gap) pr.origin.y = NSMinY(r) - H - gap; // altta
	if (NSMinY(pr) < NSMinY(vis) + gap) { // içeride, sağ üst köşe
		pr.origin.y = MIN(NSMaxY(r), NSMaxY(vis)) - H - 10;
		pr.origin.x = MIN(NSMaxX(r), NSMaxX(vis)) - W - 10;
	}
	pr.origin.x = MAX(NSMinX(vis) + gap, MIN(pr.origin.x, NSMaxX(vis) - W - gap));
	pr.origin.y = MAX(NSMinY(vis) + gap, MIN(pr.origin.y, NSMaxY(vis) - H - gap));
	return pr;
}

static NSRect evWatchPanelRect(NSRect r) {
	NSScreen *scr = [NSScreen mainScreen];
	for (NSScreen *s in [NSScreen screens]) if (NSIntersectsRect(s.frame, r)) { scr = s; break; }
	return evWatchPanelIn(r, scr.visibleFrame);
}

// evidenceWatchShow: çerçeveyi hedefin (Quartz) 4 nokta dışına, paneli çerçevenin sağ üstüne koyar.
static void evidenceWatchShow(double x, double y, double w, double h) {
	if (evWatchFrame == nil) evWatchCreate();
	evWatchShown = 1;
	NSRect r = NSInsetRect(evWatchCocoa(x, y, w, h), -4, -4);
	[evWatchFrame setFrame:r display:YES];
	[evWatchFrame.contentView setNeedsDisplay:YES];
	[evWatchPanel setFrame:evWatchPanelRect(r) display:YES];
	evidenceWatchRaise(x + w / 2, y + h / 2);
}

// evidenceWatchSetMarks: çoklu seçimde öğelerin yerleri; v: n×(x, y, w, h), izlenen dikdörtgene göre (Quartz).
static void evidenceWatchSetMarks(const double *v, int n) {
	if (evWatchFrame == nil) return;
	EvidenceWatchFrameView *fv = (EvidenceWatchFrameView *)evWatchFrame.contentView;
	CGFloat H = fv.bounds.size.height;
	NSMutableArray *ms = [NSMutableArray array];
	for (int i = 0; i < n; i++) {
		const double *r = v + 4 * i;
		[ms addObject:[NSValue valueWithRect:NSMakeRect(r[0] + 4, H - (r[1] + 4) - r[3], r[2], r[3])]];
	}
	fv.marks = ms;
	[fv setNeedsDisplay:YES];
}

static int evidenceWatchMarkCount(void) {
	return evWatchFrame == nil ? 0 : (int)((EvidenceWatchFrameView *)evWatchFrame.contentView).marks.count;
}

static void evidenceWatchSetState(int recording, const char *text) {
	if (evWatchFrame == nil) return;
	((EvidenceWatchFrameView *)evWatchFrame.contentView).recording = recording ? YES : NO;
	[evWatchFrame.contentView setNeedsDisplay:YES];
	evWatchLabel.stringValue = [NSString stringWithUTF8String:text];
	evWatchDetail.hidden = recording ? NO : YES;
	evWatchStart.hidden = recording ? YES : NO;
}

// evidenceWatchGoto: izlenen uygulamayı öne getirir, öğenin penceresini kaldırır, çerçeveyi üç kez yakıp söndürür.
static void evidenceWatchGoto(int pid, void *el) {
	NSRunningApplication *app = [NSRunningApplication runningApplicationWithProcessIdentifier:pid];
	if (app) [app activateWithOptions:NSApplicationActivateAllWindows];
	if (el) {
		CFTypeRef win = NULL;
		if (AXUIElementCopyAttributeValue((AXUIElementRef)el, kAXWindowAttribute, &win) == kAXErrorSuccess && win) {
			AXUIElementPerformAction((AXUIElementRef)win, kAXRaiseAction);
			CFRelease(win);
		}
	}
	if (evWatchFrame == nil) return;
	[evWatchFrame orderFrontRegardless]; // "ona git": uygulama öne geldi; çerçeveyi hemen göster
	[evWatchPanel orderFrontRegardless];
	for (int i = 1; i <= 6; i++) {
		dispatch_after(dispatch_time(DISPATCH_TIME_NOW, (int64_t)(i * 0.18 * NSEC_PER_SEC)), dispatch_get_main_queue(), ^{
			evWatchFrame.alphaValue = (i % 2) ? 0.15 : 1.0;
		});
	}
}

// evidenceWatchInspect: çerçeve ve panelin durumu (testler; bit 1: çerçeve görünür, 2: panel görünür,
// 4: çerçeve tüm masaüstlerinde, 8: panel koyu görünümde, 16: Başla görünür, 32: Detay görünür).
static int evidenceWatchInspect(void) {
	int s = (evWatchFrame.isVisible ? 1 : 0) | (evWatchPanel.isVisible ? 2 : 0);
	if (evWatchFrame.collectionBehavior & NSWindowCollectionBehaviorCanJoinAllSpaces) s |= 4;
	if ([evWatchPanel.contentView.appearance.name isEqualToString:NSAppearanceNameDarkAqua]) s |= 8;
	if (evWatchStart != nil && !evWatchStart.hidden) s |= 16;
	if (evWatchDetail != nil && !evWatchDetail.hidden) s |= 32;
	return s;
}

static void evidenceWatchPanelFor(double x, double y, double w, double h, double vx, double vy, double vw, double vh, double *ox, double *oy) {
	NSRect pr = evWatchPanelIn(NSMakeRect(x, y, w, h), NSMakeRect(vx, vy, vw, vh));
	*ox = pr.origin.x;
	*oy = pr.origin.y;
}

static void evidenceWatchHide(void) {
	evWatchAnchor = 0;
	evWatchShown = 0;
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

*/
import "C"

import (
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

func watchHide() { C.evidenceWatchHide() }

// watchUI: çerçeve ve panelin ekrandaki durumu (testler denetler). Ana iş parçacığında.
type watchUI struct{ frame, panel, allSpaces, dark, start, detail bool }

func watchInspect() watchUI {
	s := C.evidenceWatchInspect()
	return watchUI{frame: s&1 != 0, panel: s&2 != 0, allSpaces: s&4 != 0, dark: s&8 != 0, start: s&16 != 0, detail: s&32 != 0}
}

// watchSetMarks: çoklu seçimde öğelerin yerlerini çerçevenin içinde işaretler (r: izlenen dikdörtgen). Ana iş parçacığında.
func watchSetMarks(r store.XRayRect, marks []store.XRayRect) {
	lastMarks = marks
	v := make([]C.double, 0, 4*len(marks)+1)
	for _, m := range marks {
		v = append(v, C.double(m.X-r.X), C.double(m.Y-r.Y), C.double(m.W), C.double(m.H))
	}
	v = append(v, 0) // boşken de geçerli gösterici
	C.evidenceWatchSetMarks(&v[0], C.int(len(marks)))
}

// lastMarks: çerçeveye son verilen işaretler (Quartz; testler hangi öğenin izlendiğini denetler). Ana iş parçacığında.
var lastMarks []store.XRayRect

// watchMarkCount: çerçevedeki işaret sayısı (testler). Ana iş parçacığında.
func watchMarkCount() int { return int(C.evidenceWatchMarkCount()) }

// watchVisible: çerçeve ya da panel ekranda mı. Ana iş parçacığında.
func watchVisible() bool { u := watchInspect(); return u.frame || u.panel }

// watchPanelIn: r çerçevesi (Cocoa: sol alt köşe) ve vis görünür alanı için panelin sol alt köşesi.
func watchPanelIn(r, vis [4]float64) (x, y float64) {
	var ox, oy C.double
	C.evidenceWatchPanelFor(C.double(r[0]), C.double(r[1]), C.double(r[2]), C.double(r[3]),
		C.double(vis[0]), C.double(vis[1]), C.double(vis[2]), C.double(vis[3]), &ox, &oy)
	return float64(ox), float64(oy)
}

// watchRaise: izlenen yerin önünde başka pencere varsa çerçeveyi gizler, yoksa gösterir. Ana iş parçacığında.
func watchRaise(r store.XRayRect) { C.evidenceWatchRaise(C.double(r.X+r.W/2), C.double(r.Y+r.H/2)) }

// watchTopAt: Quartz noktasında en öndeki sıradan pencere (çerçevenin örtülme kararı bununla verilir).
func watchTopAt(x, y int) uint32 {
	return uint32(C.evidenceWatchTopAt(C.CGPointMake(C.CGFloat(x), C.CGFloat(y))))
}

// watchSetAnchor: izlenen pencere (0: çerçeve her zaman görünür, ör. pencere bilinmiyor). Ana iş parçacığında.
func watchSetAnchor(wid uint32) { C.evidenceWatchSetAnchor(C.uint(wid)) }

// watchOnActiveSpace: ana iş parçacığında (onMain ile).
func watchOnActiveSpace() bool { return C.evidenceWatchOnActiveSpace() == 1 }

// watchGotoTarget: ana iş parçacığında.
func watchGotoTarget(pid int, el unsafe.Pointer) { C.evidenceWatchGoto(C.int(pid), el) }
func watchStartMonitor()                         { C.evidenceWatchStartMonitor() }
func watchStopMonitor()                          { C.evidenceWatchStopMonitor() }

// Geri çağırmalar (yerel olay → izleme döngüsü). Döngü yokken yok sayılır.
