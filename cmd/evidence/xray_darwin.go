//go:build webview && darwin

package main

// Dışarıdan x-ray: seçilen bölgenin altındaki uygulama, pencere, sayfa adresi ve arayüz öğeleri.
// Öğeler macOS erişilebilirlik arayüzünden okunur (Erişilebilirlik izni gerekir); izin yoksa uygulama ve
// pencere bilgisi pencere listesinden (ekran kaydı izniyle) alınır. Hedef uygulama yanıt vermezse
// sorgular 1 sn'de zaman aşımına uğrar. Sonuç store.SanitizeXRay'den geçer (maskeleme, sınırlar).

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework ApplicationServices
#import <Cocoa/Cocoa.h>
#import <ApplicationServices/ApplicationServices.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

static int evidenceAXTrusted(int prompt) {
	NSDictionary *opts = @{(id)kAXTrustedCheckOptionPrompt: prompt ? @YES : @NO};
	return AXIsProcessTrustedWithOptions((CFDictionaryRef)opts) ? 1 : 0;
}

static NSString *evidenceAXString(AXUIElementRef el, CFStringRef attr) {
	CFTypeRef v = NULL;
	if (AXUIElementCopyAttributeValue(el, attr, &v) != kAXErrorSuccess || v == NULL) return nil;
	NSString *out = nil;
	if (CFGetTypeID(v) == CFStringGetTypeID()) out = [NSString stringWithString:(NSString *)v];
	else if (CFGetTypeID(v) == CFNumberGetTypeID()) out = [(NSNumber *)v stringValue];
	else if (CFGetTypeID(v) == CFURLGetTypeID()) out = [(NSURL *)v absoluteString];
	CFRelease(v);
	return out.length ? out : nil;
}

static NSArray *evidenceAXStrings(AXUIElementRef el, CFStringRef attr) {
	CFTypeRef v = NULL;
	if (AXUIElementCopyAttributeValue(el, attr, &v) != kAXErrorSuccess || v == NULL) return nil;
	NSMutableArray *out = [NSMutableArray array];
	if (CFGetTypeID(v) == CFArrayGetTypeID()) {
		for (id s in (NSArray *)v) if ([s isKindOfClass:[NSString class]]) [out addObject:s];
	}
	CFRelease(v);
	return out.count ? out : nil;
}

static NSDictionary *evidenceAXFrame(AXUIElementRef el) {
	CFTypeRef pv = NULL, sv = NULL;
	CGPoint p; CGSize s;
	NSDictionary *out = nil;
	if (AXUIElementCopyAttributeValue(el, kAXPositionAttribute, &pv) == kAXErrorSuccess &&
	    AXUIElementCopyAttributeValue(el, kAXSizeAttribute, &sv) == kAXErrorSuccess &&
	    AXValueGetValue(pv, kAXValueCGPointType, &p) && AXValueGetValue(sv, kAXValueCGSizeType, &s)) {
		out = @{@"x": @((int)p.x), @"y": @((int)p.y), @"w": @((int)s.width), @"h": @((int)s.height)};
	}
	if (pv) CFRelease(pv);
	if (sv) CFRelease(sv);
	return out;
}

static AXUIElementRef evidenceAXParent(AXUIElementRef el) {
	CFTypeRef p = NULL;
	if (AXUIElementCopyAttributeValue(el, kAXParentAttribute, &p) != kAXErrorSuccess) return NULL;
	return (AXUIElementRef)p;
}

// evidenceAXElem: öğenin öznitelikleri; yol üst öğelerin rollerinden; web alanı varsa adresi url'ye yazar.
static NSDictionary *evidenceAXElem(AXUIElementRef el, NSString **url) {
	NSMutableDictionary *d = [NSMutableDictionary dictionary];
	NSDictionary *keys = @{@"role": (id)kAXRoleAttribute, @"subrole": (id)kAXSubroleAttribute, @"title": (id)kAXTitleAttribute,
		@"label": (id)kAXDescriptionAttribute, @"value": (id)kAXValueAttribute, @"identifier": @"AXIdentifier", @"dom_id": @"AXDOMIdentifier"};
	for (NSString *k in keys) {
		NSString *v = evidenceAXString(el, (CFStringRef)keys[k]);
		if (v) d[k] = v;
	}
	CFTypeRef en = NULL;
	if (AXUIElementCopyAttributeValue(el, kAXEnabledAttribute, &en) == kAXErrorSuccess && en != NULL) {
		if (CFGetTypeID(en) == CFBooleanGetTypeID() && !CFBooleanGetValue(en)) d[@"disabled"] = @YES;
		CFRelease(en);
	}
	NSArray *cls = evidenceAXStrings(el, CFSTR("AXDOMClassList"));
	if (cls) d[@"dom_classes"] = cls;
	NSDictionary *f = evidenceAXFrame(el);
	if (f) d[@"frame"] = f;
	NSMutableArray *path = [NSMutableArray array];
	AXUIElementRef cur = evidenceAXParent(el);
	for (int depth = 0; cur != NULL && depth < 8; depth++) {
		NSString *role = evidenceAXString(cur, kAXRoleAttribute);
		if (role) [path insertObject:role atIndex:0];
		if (*url == nil && [role isEqualToString:@"AXWebArea"]) *url = evidenceAXString(cur, CFSTR("AXURL"));
		AXUIElementRef next = evidenceAXParent(cur);
		CFRelease(cur);
		cur = next;
	}
	if (cur) CFRelease(cur);
	if (*url == nil && [d[@"role"] isEqualToString:@"AXWebArea"]) *url = evidenceAXString(el, CFSTR("AXURL"));
	if (path.count) d[@"path"] = [path componentsJoinedByString:@" › "];
	return d;
}

static NSDictionary *evidenceAppInfo(pid_t pid) {
	NSRunningApplication *app = [NSRunningApplication runningApplicationWithProcessIdentifier:pid];
	if (app == nil) return nil;
	NSMutableDictionary *d = [NSMutableDictionary dictionary];
	if (app.localizedName) d[@"name"] = app.localizedName;
	if (app.bundleIdentifier) d[@"bundle"] = app.bundleIdentifier;
	NSString *ver = app.bundleURL ? [[NSBundle bundleWithURL:app.bundleURL] objectForInfoDictionaryKey:@"CFBundleShortVersionString"] : nil;
	if ([ver isKindOfClass:[NSString class]]) d[@"version"] = ver;
	return d;
}

// evidenceWindowInfo: Quartz noktasındaki (kendi süreç dışı) pencerenin sahibi ve başlığı.
static pid_t evidenceWindowInfo(CGPoint q, NSString **title) {
	pid_t pid = 0;
	CFArrayRef list = CGWindowListCopyWindowInfo(kCGWindowListOptionOnScreenOnly | kCGWindowListExcludeDesktopElements, kCGNullWindowID);
	if (list == NULL) return 0;
	for (NSDictionary *w in (NSArray *)list) {
		if ([w[(id)kCGWindowOwnerPID] intValue] == getpid() || [w[(id)kCGWindowLayer] intValue] != 0) continue;
		CGRect r;
		if (!CGRectMakeWithDictionaryRepresentation((CFDictionaryRef)w[(id)kCGWindowBounds], &r) || !CGRectContainsPoint(r, q)) continue;
		pid = [w[(id)kCGWindowOwnerPID] intValue];
		NSString *name = w[(id)kCGWindowName];
		if ([name isKindOfClass:[NSString class]] && name.length) *title = [NSString stringWithString:name];
		break;
	}
	CFRelease(list);
	return pid;
}

// evidenceXRayJSON: bölgenin x-ray'i JSON olarak (store.XRay alan adlarıyla). Dönen bellek free edilmeli.
// onlyPid > 0: öğeler yalnız o uygulamadan okunur (üstteki pencereler, ör. izleme çerçevesi, araya girmez).
static char *evidenceXRayJSON(double x, double y, double w, double h, int onlyPid) {
	@autoreleasepool {
		NSMutableDictionary *out = [NSMutableDictionary dictionary];
		out[@"source"] = @"macos";
		out[@"region"] = @{@"x": @((int)x), @"y": @((int)y), @"w": @((int)w), @"h": @((int)h)};
		CGPoint center = CGPointMake(x + w / 2, y + h / 2);
		NSString *title = nil;
		pid_t pid = evidenceWindowInfo(center, &title);
		if (onlyPid > 0) pid = onlyPid;
		if (title) out[@"window"] = title;
		if (AXIsProcessTrusted()) {
			AXUIElementRef sys = onlyPid > 0 ? AXUIElementCreateApplication(onlyPid) : AXUIElementCreateSystemWide();
			AXUIElementSetMessagingTimeout(sys, 1.0);
			NSMutableArray *elems = [NSMutableArray array];
			NSMutableSet *seen = [NSMutableSet set];
			NSString *url = nil;
			// 5×5 ızgara: bölgenin içinde eşit aralıklı noktalar
			for (int iy = 0; iy < 5 && elems.count < 40; iy++) for (int ix = 0; ix < 5 && elems.count < 40; ix++) {
				AXUIElementRef el = NULL;
				float px = x + w * (ix + 0.5) / 5, py = y + h * (iy + 0.5) / 5;
				if (AXUIElementCopyElementAtPosition(sys, px, py, &el) != kAXErrorSuccess || el == NULL) continue;
				if (pid == 0) AXUIElementGetPid(el, &pid);
				NSDictionary *d = evidenceAXElem(el, &url);
				CFRelease(el);
				NSString *key = [NSString stringWithFormat:@"%@|%@|%@|%@", d[@"role"], d[@"title"], d[@"label"], d[@"frame"]];
				if ([seen containsObject:key]) continue;
				[seen addObject:key];
				[elems addObject:d];
			}
			CFRelease(sys);
			if (elems.count) out[@"elements"] = elems;
			if (url) out[@"url"] = url;
		}
		NSDictionary *app = pid ? evidenceAppInfo(pid) : nil;
		if (app) out[@"app"] = app;
		NSData *json = [NSJSONSerialization dataWithJSONObject:out options:0 error:nil];
		if (json == nil) return NULL;
		char *s = malloc(json.length + 1);
		memcpy(s, json.bytes, json.length);
		s[json.length] = 0;
		return s;
	}
}
// Erişilebilirlik ağacı (axTree: watch.Picker ve takip kimliği için). Öğe tutamakları AXUIElementRef; dönenler
// çağıranındır (CFRelease).
static void *evidenceAXAt(int pid, double x, double y) {
	if (pid <= 0 || !AXIsProcessTrusted()) return NULL;
	AXUIElementRef app = AXUIElementCreateApplication(pid);
	AXUIElementSetMessagingTimeout(app, 0.5);
	AXUIElementRef el = NULL;
	if (AXUIElementCopyElementAtPosition(app, x, y, &el) != kAXErrorSuccess) el = NULL;
	CFRelease(app);
	return (void *)el;
}

static void *evidenceAXParentOf(void *el) { return (void *)evidenceAXParent((AXUIElementRef)el); }
static int evidenceAXSame(void *a, void *b) { return CFEqual((CFTypeRef)a, (CFTypeRef)b) ? 1 : 0; }
static void *evidenceAXRetain(void *el) { CFRetain((CFTypeRef)el); return el; }

// evidenceAXInfo: "rol\x1fbaşlık etiket değer\x1fadres" (malloc; çağıran free).
static char *evidenceAXInfo(void *el) {
	AXUIElementRef e = (AXUIElementRef)el;
	NSString *role = evidenceAXString(e, kAXRoleAttribute);
	NSMutableArray *parts = [NSMutableArray array];
	NSString *v;
	if ((v = evidenceAXString(e, kAXTitleAttribute))) [parts addObject:v];
	if ((v = evidenceAXString(e, kAXDescriptionAttribute))) [parts addObject:v];
	if ((v = evidenceAXString(e, kAXValueAttribute))) [parts addObject:v];
	NSString *url = evidenceAXString(e, CFSTR("AXURL"));
	NSString *s = [NSString stringWithFormat:@"%@\x1f%@\x1f%@", role ?: @"", [parts componentsJoinedByString:@" "], url ?: @""];
	return strdup(s.UTF8String);
}

// evidenceAXChildren: en çok max çocuk out'a (her biri çağıranın); sayı.
static int evidenceAXChildren(void *el, void **out, int max) {
	CFTypeRef v = NULL;
	if (AXUIElementCopyAttributeValue((AXUIElementRef)el, kAXChildrenAttribute, &v) != kAXErrorSuccess || v == NULL) return 0;
	int n = 0;
	if (CFGetTypeID(v) == CFArrayGetTypeID()) {
		for (id c in (NSArray *)v) {
			if (n >= max) break;
			out[n++] = (void *)CFRetain((CFTypeRef)c);
		}
	}
	CFRelease(v);
	return n;
}

// evidenceAXWindowFor: uygulamanın, çerçevesi (Quartz) verilene eşit penceresi (yeniden bulmanın kökü); önü
// başka uygulamayla örtülü olsa da bulunur.
static void *evidenceAXWindowFor(int pid, double x, double y, double w, double h) {
	if (pid <= 0 || !AXIsProcessTrusted()) return NULL;
	AXUIElementRef app = AXUIElementCreateApplication(pid);
	AXUIElementSetMessagingTimeout(app, 0.5);
	CFTypeRef ws = NULL;
	void *found = NULL;
	if (AXUIElementCopyAttributeValue(app, kAXWindowsAttribute, &ws) == kAXErrorSuccess && ws != NULL) {
		for (id win in (NSArray *)ws) {
			NSDictionary *f = evidenceAXFrame((AXUIElementRef)win);
			if (f && fabs([f[@"x"] doubleValue] - x) <= 2 && fabs([f[@"y"] doubleValue] - y) <= 2 &&
			    fabs([f[@"w"] doubleValue] - w) <= 2 && fabs([f[@"h"] doubleValue] - h) <= 2) {
				found = (void *)CFRetain((CFTypeRef)win);
				break;
			}
		}
		CFRelease(ws);
	}
	CFRelease(app);
	return found;
}
*/
import "C"

import (
	"encoding/json"
	"strings"
	"unsafe"

	"evidence/internal/store"
	"evidence/internal/watch"
)

// accessibilityPermission: "granted" | "denied". prompt: ilk seferde sistem istemini gösterir.
func accessibilityPermission(prompt bool) string {
	p := C.int(0)
	if prompt {
		p = 1
	}
	if C.evidenceAXTrusted(p) == 1 {
		return "granted"
	}
	return "denied"
}

// xrayRegion: bölgenin x-ray'i (temizlenmemiş; çağıran store.SanitizeXRay'den geçirir). Arka planda çağrılabilir.
func xrayRegion(r store.XRayRect) *store.XRay { return xrayRegionOf(r, 0) }

// xrayRegionOf: yalnız pid uygulamasının öğeleriyle (0: en üstteki ne ise).
func xrayRegionOf(r store.XRayRect, pid int) *store.XRay {
	cs := C.evidenceXRayJSON(C.double(r.X), C.double(r.Y), C.double(r.W), C.double(r.H), C.int(pid))
	if cs == nil {
		return nil
	}
	defer C.free(unsafe.Pointer(cs))
	var x store.XRay
	if json.Unmarshal([]byte(C.GoString(cs)), &x) != nil {
		return nil
	}
	return &x
}

// axTree: bir uygulamanın erişilebilirlik ağacı (watch.Tree, watch.TextTree). Arka planda da kullanılabilir.
type axTree struct{ pid int }

// maxAXChildren: bir öğenin en çok bu kadar çocuğu okunur (uzun listeler).
const maxAXChildren = 256

func (t axTree) At(x, y int) (unsafe.Pointer, bool) {
	el := C.evidenceAXAt(C.int(t.pid), C.double(x), C.double(y))
	return el, el != nil
}

func (axTree) Parent(h unsafe.Pointer) (unsafe.Pointer, bool) {
	p := C.evidenceAXParentOf(h)
	return p, p != nil
}

func (axTree) Rect(h unsafe.Pointer) (store.XRayRect, bool) { return elemRect(h) }
func (axTree) Same(a, b unsafe.Pointer) bool                { return C.evidenceAXSame(a, b) == 1 }
func (axTree) Retain(h unsafe.Pointer) unsafe.Pointer       { return C.evidenceAXRetain(h) }
func (axTree) Release(h unsafe.Pointer)                     { releaseElem(h) }

func (axTree) Children(h unsafe.Pointer) []unsafe.Pointer {
	buf := (*[maxAXChildren]unsafe.Pointer)(C.malloc(C.size_t(maxAXChildren) * C.size_t(unsafe.Sizeof(uintptr(0)))))
	defer C.free(unsafe.Pointer(buf))
	n := int(C.evidenceAXChildren(h, &buf[0], maxAXChildren))
	return append([]unsafe.Pointer(nil), buf[:n]...)
}

// maxAXText: öğe yazısının en çok bu kadarı (metin alanlarının tamamı gerekmez).
const maxAXText = 500

func (axTree) Info(h unsafe.Pointer) watch.NodeInfo {
	cs := C.evidenceAXInfo(h)
	defer C.free(unsafe.Pointer(cs))
	parts := strings.SplitN(C.GoString(cs), "\x1f", 3)
	for len(parts) < 3 {
		parts = append(parts, "")
	}
	text := parts[1]
	if len(text) > maxAXText {
		text = text[:maxAXText]
	}
	return watch.NodeInfo{Role: parts[0], Text: text, URL: parts[2]}
}

// window: uygulamanın r çerçeveli penceresi (sahiplik çağıranın); yoksa false.
func (t axTree) window(r store.XRayRect) (unsafe.Pointer, bool) {
	w := C.evidenceAXWindowFor(C.int(t.pid), C.double(r.X), C.double(r.Y), C.double(r.W), C.double(r.H))
	return w, w != nil
}
