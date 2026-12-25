//go:build webview && darwin

package main

// Erişilebilirlik ve pencere geometrisi: izlenen öğenin ve pencerenin güncel dikdörtgeni (Quartz: ana ekranın sol
// üst köşesi başlangıç, nokta). İzleme döngüsü her örnekte çağırır; ana iş parçacığı gerekmez.

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework ApplicationServices
#import <Cocoa/Cocoa.h>
#import <ApplicationServices/ApplicationServices.h>

// evidenceWatchElemRect: izlenen öğenin güncel dikdörtgeni (Quartz); öğe yok olduysa 0.
static int evidenceWatchElemRect(void *el, double *x, double *y, double *w, double *h) {
	CFTypeRef pv = NULL, sv = NULL;
	CGPoint p; CGSize s;
	int ok = 0;
	if (AXUIElementCopyAttributeValue((AXUIElementRef)el, kAXPositionAttribute, &pv) == kAXErrorSuccess &&
	    AXUIElementCopyAttributeValue((AXUIElementRef)el, kAXSizeAttribute, &sv) == kAXErrorSuccess &&
	    AXValueGetValue(pv, kAXValueCGPointType, &p) && AXValueGetValue(sv, kAXValueCGSizeType, &s) && s.width > 0) {
		*x = p.x; *y = p.y; *w = s.width; *h = s.height;
		ok = 1;
	}
	if (pv) CFRelease(pv);
	if (sv) CFRelease(sv);
	return ok;
}

static void evidenceWatchRelease(void *el) { if (el) CFRelease((CFTypeRef)el); }

// evidenceWatchWindowRect: pencerenin dikdörtgeni (Quartz); pencere kapandıysa 0.
static int evidenceWatchWindowRect(unsigned int wid, double *x, double *y, double *w, double *h) {
	CFArrayRef list = CGWindowListCopyWindowInfo(kCGWindowListOptionIncludingWindow, wid);
	if (list == NULL) return 0;
	int ok = 0;
	if (CFArrayGetCount(list) > 0) {
		NSDictionary *d = ((NSArray *)list)[0];
		CGRect r;
		if (CGRectMakeWithDictionaryRepresentation((CFDictionaryRef)d[(id)kCGWindowBounds], &r) && r.size.width > 0) {
			*x = r.origin.x; *y = r.origin.y; *w = r.size.width; *h = r.size.height;
			ok = 1;
		}
	}
	CFRelease(list);
	return ok;
}
*/
import "C"

import (
	"unsafe"

	"evidence/internal/store"
	"evidence/internal/watch"
)

func releaseElem(el unsafe.Pointer) { C.evidenceWatchRelease(el) }

// elemRect: izlenen öğenin güncel dikdörtgeni; öğe kaybolduysa false. Arka planda çağrılabilir.
func elemRect(el unsafe.Pointer) (store.XRayRect, bool) {
	var x, y, w, h C.double
	if C.evidenceWatchElemRect(el, &x, &y, &w, &h) == 0 {
		return store.XRayRect{}, false
	}
	return store.XRayRect{X: int(x), Y: int(y), W: int(w), H: int(h)}, true
}

// elemsRect: izlenen öğelerin hepsini kapsayan güncel dikdörtgen (kaybolanlar yok sayılır); any: biri bulundu,
// all: hepsi bulundu.
func elemsRect(els []unsafe.Pointer) (u store.XRayRect, any, all bool) {
	all = len(els) > 0
	for _, el := range els {
		if r, ok := elemRect(el); ok {
			u = watch.Union(u, r)
		} else {
			all = false
		}
	}
	return u, u.W > 0 && u.H > 0, all
}

// windowRect: pencerenin güncel dikdörtgeni; pencere kapandıysa false.
func windowRect(wid uint32) (store.XRayRect, bool) {
	var x, y, w, h C.double
	if C.evidenceWatchWindowRect(C.uint(wid), &x, &y, &w, &h) == 0 {
		return store.XRayRect{}, false
	}
	return store.XRayRect{X: int(x), Y: int(y), W: int(w), H: int(h)}, true
}
