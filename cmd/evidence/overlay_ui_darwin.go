//go:build webview && darwin

package main

// Seçim katmanının yardımcıları (overlay_darwin.go): ipucu şeridi ve Durdur, uygulama etkin olmasa da fare
// hareketini alan izleme alanı, öne gelme.

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa
#import <Cocoa/Cocoa.h>

extern void evidenceCancelSelection(void);

// EvidenceCancelButton: seçim katmanındaki Durdur (ilk tıklamayı alır; katmanın tıklama-seçim davranışına girmez).
@interface EvidenceCancelButton : NSButton
@end
@implementation EvidenceCancelButton
- (BOOL)acceptsFirstMouse:(NSEvent *)e { return YES; }
@end

@interface EvidenceCancelTarget : NSObject
@end
@implementation EvidenceCancelTarget
- (void)cancel:(id)sender { evidenceCancelSelection(); }
@end
static EvidenceCancelTarget *evidenceCancelTarget = nil;

// EvidenceTick: seçim sürerken tuş ve fareye bakan sayaç. Tuşa sık bakılır: ⌘'ye basıp hemen tıklayınca katman daha
// fareyi almamışsa tıklama uygulamaya kaçar. Öğe sorgusu pahalıdır, dört vuruşta bir (~30 kez/sn) yapılır.
#define EVIDENCE_KEY_POLL 0.008
extern void evidenceSelTick(int hover);
@interface EvidenceTick : NSObject
@property int beats;
@end
@implementation EvidenceTick
- (void)tick:(NSTimer *)t { self.beats++; evidenceSelTick(self.beats % 4 == 0); }
@end
static NSPanel *evidenceHint = nil;
static NSTimer *evidenceTimer = nil;

void evidenceHideHint(void) {
	[evidenceTimer invalidate];
	[evidenceTimer release];
	evidenceTimer = nil;
	[evidenceHint orderOut:nil];
	[evidenceHint release];
	evidenceHint = nil;
}

// evidenceShowHint: üstte ortada ipucu şeridi ve Durdur düğmesi. Ayrı penceredir: izleme seçiminde katman
// tıklamaları uygulamaya bırakırken de Durdur çalışır. İzlemede tuş sayacını da başlatır.
void evidenceShowHint(NSScreen *screen, int watch) {
	evidenceHideHint();
	NSString *text = watch ? @"⌘ basılı tutun: seçim (tıkla) · bırakın: uygulama çalışır · tekerlek: katman · ⌘⌥ tıklama ekler · ⌘ sürükle: bölge"
		: @"Bölge sürükleyin ya da pencereye tıklayın · Esc";
	if (watch == 2) text = @"Öğe seçilemiyor: Erişilebilirlik izni çalışmıyor (Evidence › Ayarlar) · ⌘ basılı sürükleyin: bölge";
	CGFloat W = watch ? 800 : 470, H = 34;
	NSRect f = screen.frame;
	evidenceHint = [[NSPanel alloc] initWithContentRect:NSMakeRect(NSMidX(f) - W / 2, NSMaxY(f) - H - 60, W, H)
		styleMask:NSWindowStyleMaskBorderless | NSWindowStyleMaskNonactivatingPanel backing:NSBackingStoreBuffered defer:NO];
	evidenceHint.level = NSScreenSaverWindowLevel + 1;
	evidenceHint.opaque = NO;
	evidenceHint.backgroundColor = [NSColor clearColor];
	evidenceHint.releasedWhenClosed = NO;
	evidenceHint.hidesOnDeactivate = NO;
	evidenceHint.collectionBehavior = NSWindowCollectionBehaviorCanJoinAllSpaces | NSWindowCollectionBehaviorFullScreenAuxiliary;
	NSView *bar = [[NSView alloc] initWithFrame:NSMakeRect(0, 0, W, H)];
	bar.wantsLayer = YES;
	bar.layer.backgroundColor = [[NSColor colorWithWhite:0.08 alpha:0.92] CGColor];
	bar.layer.borderColor = [[NSColor colorWithWhite:1 alpha:0.35] CGColor];
	bar.layer.borderWidth = 1;
	bar.layer.cornerRadius = 8;
	bar.appearance = [NSAppearance appearanceNamed:NSAppearanceNameDarkAqua];
	NSTextField *l = [NSTextField labelWithString:text];
	l.frame = NSMakeRect(12, 8, W - 110, 18);
	l.textColor = [NSColor whiteColor];
	l.font = [NSFont systemFontOfSize:12 weight:NSFontWeightMedium];
	[bar addSubview:l];
	if (evidenceCancelTarget == nil) evidenceCancelTarget = [[EvidenceCancelTarget alloc] init];
	EvidenceCancelButton *b = [[[EvidenceCancelButton alloc] initWithFrame:NSMakeRect(W - 88, 5, 78, 24)] autorelease];
	b.title = @"Durdur";
	b.bezelStyle = NSBezelStyleRounded;
	b.controlSize = NSControlSizeSmall;
	b.font = [NSFont systemFontOfSize:11 weight:NSFontWeightSemibold];
	b.target = evidenceCancelTarget;
	b.action = @selector(cancel:);
	[bar addSubview:b];
	evidenceHint.contentView = bar;
	[bar release];
	[evidenceHint orderFrontRegardless];
	if (!watch) return;
	EvidenceTick *t = [[EvidenceTick alloc] init];
	evidenceTimer = [[NSTimer timerWithTimeInterval:EVIDENCE_KEY_POLL target:t selector:@selector(tick:) userInfo:nil repeats:YES] retain];
	[t release]; // sayaç tutar
	[[NSRunLoop mainRunLoop] addTimer:evidenceTimer forMode:NSRunLoopCommonModes];
}

// evidenceTrackMouseAlways: görünümün tamamında fare hareketi, uygulama etkin olmasa da (macOS Evidence'ı öne
// getirmeyi reddederse katman anahtar pencere olmaz; acceptsMouseMovedEvents o zaman işe yaramaz).
void evidenceTrackMouseAlways(NSView *v) {
	NSTrackingArea *a = [[NSTrackingArea alloc] initWithRect:NSZeroRect
		options:NSTrackingMouseMoved | NSTrackingActiveAlways | NSTrackingInVisibleRect owner:v userInfo:nil];
	[v addTrackingArea:a];
	[a release];
}

int evidenceTracksMouseAlways(NSView *v) {
	for (NSTrackingArea *a in v.trackingAreas) {
		NSTrackingAreaOptions o = a.options;
		if ((o & NSTrackingMouseMoved) && (o & NSTrackingActiveAlways)) return 1;
	}
	return 0;
}

// evidenceDrawSelection: sürüklenen bölge ve boyutu.
void evidenceDrawSelection(NSRect s) {
	[[NSColor clearColor] set];
	NSRectFillUsingOperation(s, NSCompositingOperationClear);
	[[NSColor whiteColor] set];
	NSFrameRectWithWidth(s, 1.5);
	NSString *label = [NSString stringWithFormat:@"%.0f × %.0f", s.size.width, s.size.height];
	NSDictionary *attrs = @{NSFontAttributeName: [NSFont monospacedDigitSystemFontOfSize:12 weight:NSFontWeightSemibold],
		NSForegroundColorAttributeName: [NSColor whiteColor], NSBackgroundColorAttributeName: [NSColor colorWithWhite:0 alpha:0.6]};
	[label drawAtPoint:NSMakePoint(NSMinX(s), NSMaxY(s) + 4) withAttributes:attrs];
}

// evidenceKeyPoll: seçim açıkken tuşa bakma aralığı (sn); seçim yoksa 0 (test).
static double evidenceKeyPoll(void) { return evidenceTimer ? evidenceTimer.timeInterval : 0; }

// evidenceFrameAround: öğenin dışını saran çerçeve (içine çizilince küçük öğenin yazısını örtüyordu); ekran kenarına
// dayanan öğede çerçeve ekranın içinde kalır.
static NSRect evidenceFrameAround(NSRect r, CGFloat width, NSRect bounds) {
	return NSIntersectionRect(NSInsetRect(r, -width, -width), bounds);
}

// evidenceDrawHover: fare altındaki öğe.
void evidenceDrawHover(NSRect r, NSRect bounds) {
	[[NSColor systemRedColor] set];
	NSFrameRectWithWidth(evidenceFrameAround(r, 2, bounds), 2);
}

// evidenceDrawPicked: ⌘⌥ tıklamayla seçilmiş öğe.
void evidenceDrawPicked(NSRect r, NSRect bounds) {
	[[NSColor clearColor] set];
	NSRectFillUsingOperation(r, NSCompositingOperationClear);
	[[NSColor systemOrangeColor] set];
	NSFrameRectWithWidth(evidenceFrameAround(r, 3, bounds), 3);
}

// evidenceDrawLayer: öğeyi saran bir katmanın çizgisi.
void evidenceDrawLayer(NSRect r) {
	[[[NSColor systemTealColor] colorWithAlphaComponent:0.85] set];
	NSFrameRectWithWidthUsingOperation(r, 1, NSCompositingOperationSourceOver);
}

// evidenceDrawTrail: katman yolu; öğenin üstünde, sığmazsa altında, o da sığmazsa içinde.
void evidenceDrawTrail(NSRect r, NSRect bounds, const char *text) {
	NSString *s = text ? [NSString stringWithUTF8String:text] : nil;
	if (s.length == 0) return;
	NSDictionary *attrs = @{NSFontAttributeName: [NSFont systemFontOfSize:12 weight:NSFontWeightSemibold],
		NSForegroundColorAttributeName: [NSColor whiteColor]};
	NSSize z = [s sizeWithAttributes:attrs];
	NSRect b = NSMakeRect(NSMinX(r), NSMaxY(r) + 4, z.width + 12, z.height + 6);
	if (NSMaxY(b) > NSMaxY(bounds)) b.origin.y = NSMinY(r) - b.size.height - 4;
	if (NSMinY(b) < NSMinY(bounds)) b.origin.y = NSMaxY(r) - b.size.height - 40;
	b.origin.x = MAX(NSMinX(bounds) + 4, MIN(b.origin.x, NSMaxX(bounds) - b.size.width - 4));
	[[NSColor colorWithWhite:0.08 alpha:0.94] set];
	[[NSBezierPath bezierPathWithRoundedRect:b xRadius:5 yRadius:5] fill];
	[s drawAtPoint:NSMakePoint(b.origin.x + 6, b.origin.y + 3) withAttributes:attrs];
}

// evidenceActivateApp: Evidence'ı öne getirir (macOS 14+ activate; eski çağrı orada çoğu zaman etkisiz).
void evidenceActivateApp(void) {
	if ([NSApp respondsToSelector:@selector(activate)]) {
		[NSApp performSelector:@selector(activate)];
	} else {
		[NSApp activateIgnoringOtherApps:YES];
	}
}
*/
import "C"

import "time"

// selKeyPoll: seçim açıkken ⌘'ye bakma aralığı; seçim yoksa 0 (test).
func selKeyPoll() time.Duration {
	return time.Duration(float64(C.evidenceKeyPoll()) * float64(time.Second))
}

// frameAround: r'yi saran çerçeve, bounds'un içinde ([x y w h]; test).
func frameAround(r, bounds [4]float64, width float64) [4]float64 {
	f := C.evidenceFrameAround(nsRect(r), C.CGFloat(width), nsRect(bounds))
	return [4]float64{float64(f.origin.x), float64(f.origin.y), float64(f.size.width), float64(f.size.height)}
}

func nsRect(r [4]float64) C.NSRect {
	return C.NSMakeRect(C.CGFloat(r[0]), C.CGFloat(r[1]), C.CGFloat(r[2]), C.CGFloat(r[3]))
}
