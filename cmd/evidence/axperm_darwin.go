//go:build webview && darwin

package main

// Erişilebilirlik izninin gerçek durumu. AXIsProcessTrusted tek başına yetmez: macOS 27 izni hedef uygulama başına
// da veriyor (kTCCServiceAccessibilityPerTarget); izin verilmemiş uygulama her sorguyu kAXErrorAPIDisabled ile
// reddeder. Bu yüzden gerçekten okunur: axReadable tek uygulama için, accessibilityPermission genel durum için.

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework ApplicationServices
#import <Cocoa/Cocoa.h>
#import <ApplicationServices/ApplicationServices.h>
#include <unistd.h>

static int evidenceAXTrusted(int prompt) {
	NSDictionary *opts = @{(id)kAXTrustedCheckOptionPrompt: prompt ? @YES : @NO};
	return AXIsProcessTrustedWithOptions((CFDictionaryRef)opts) ? 1 : 0;
}

// evidenceAXReadErr: uygulamanın rolünü okumanın hata kodu (0: okundu).
static int evidenceAXReadErr(int pid) {
	AXUIElementRef app = AXUIElementCreateApplication(pid);
	AXUIElementSetMessagingTimeout(app, 0.3);
	CFTypeRef v = NULL;
	int e = AXUIElementCopyAttributeValue(app, kAXRoleAttribute, &v);
	if (v) CFRelease(v);
	CFRelease(app);
	return e;
}

// evidenceAXProbe: açık uygulamaları (en çok max) okumayı dener, hata kodlarını yazar; sayısını döner. Okunan ilk
// uygulamada durur.
static int evidenceAXProbe(int *errs, int max) {
	int n = 0;
	@autoreleasepool {
		for (NSRunningApplication *r in [[NSWorkspace sharedWorkspace] runningApplications]) {
			if (n >= max) break;
			if (r.activationPolicy != NSApplicationActivationPolicyRegular || r.processIdentifier == getpid()) continue;
			errs[n] = evidenceAXReadErr(r.processIdentifier);
			if (errs[n++] == 0) break;
		}
	}
	return n;
}
*/
import "C"

// accessibilityPermission: axStatus'un sonucu. prompt: ilk seferde sistem istemini gösterir.
func accessibilityPermission(prompt bool) string {
	p := C.int(0)
	if prompt {
		p = 1
	}
	trusted := C.evidenceAXTrusted(p) == 1
	var errs [64]C.int
	var out []int
	if trusted {
		for _, e := range errs[:C.evidenceAXProbe(&errs[0], C.int(len(errs)))] {
			out = append(out, int(e))
		}
	}
	return axStatus(trusted, out)
}

// axReadable: pid uygulamasının öğeleri Evidence'a açık mı (değişken: testte izin reddi taklit edilir).
var axReadable = func(pid int) bool {
	return axStatus(C.evidenceAXTrusted(0) == 1, []int{int(C.evidenceAXReadErr(C.int(pid)))}) == "granted"
}
