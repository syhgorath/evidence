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
*/
import "C"

import (
	"encoding/json"
	"unsafe"

	"evidence/internal/store"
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
