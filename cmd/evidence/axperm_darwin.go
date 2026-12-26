//go:build webview && darwin

package main

// Erişilebilirlik izninin gerçek durumu. AXIsProcessTrusted tek başına yetmez: macOS "izin var" derken her
// sorguyu kAXErrorAPIDisabled ile reddedebiliyor; bu yüzden açık uygulamalardan gerçekten okunur (karar: ax_status.go).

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

// evidenceAXProbe: en çok max açık uygulamanın rolünü okur, hata kodlarını yazar; sayısını döner.
static int evidenceAXProbe(int *errs, int max) {
	int n = 0;
	@autoreleasepool {
		for (NSRunningApplication *r in [[NSWorkspace sharedWorkspace] runningApplications]) {
			if (n >= max) break;
			if (r.activationPolicy != NSApplicationActivationPolicyRegular || r.processIdentifier == getpid()) continue;
			AXUIElementRef app = AXUIElementCreateApplication(r.processIdentifier);
			AXUIElementSetMessagingTimeout(app, 0.3);
			CFTypeRef v = NULL;
			errs[n++] = AXUIElementCopyAttributeValue(app, kAXRoleAttribute, &v);
			if (v) CFRelease(v);
			CFRelease(app);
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
	var errs [3]C.int
	var out []int
	if trusted {
		for _, e := range errs[:C.evidenceAXProbe(&errs[0], C.int(len(errs)))] {
			out = append(out, int(e))
		}
	}
	return axStatus(trusted, out)
}
