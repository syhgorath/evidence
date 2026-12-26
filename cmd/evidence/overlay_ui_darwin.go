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

// evidenceAddHint: ana ekranın katmanında üstte ortada ipucu şeridi ve Durdur düğmesi.
void evidenceAddHint(NSView *v, int watch) {
	NSString *text = watch ? @"Öğeye tıklayın · ↑ kapsayıcı ↓ geri · ⌥ tıklama ekler · bölge sürükleyin · Esc"
		: @"Bölge sürükleyin ya da pencereye tıklayın · Esc";
	if (watch == 2) text = @"Öğe seçilemiyor: Erişilebilirlik izni çalışmıyor (Evidence › Ayarlar) · bölge sürükleyin · Esc";
	CGFloat W = watch == 2 ? 690 : watch ? 620 : 470, H = 34;
	NSView *bar = [[NSView alloc] initWithFrame:NSMakeRect((v.bounds.size.width - W) / 2, v.bounds.size.height - H - 60, W, H)];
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
	[v addSubview:bar];
	[bar release];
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
