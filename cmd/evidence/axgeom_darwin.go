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
// Seçim ağacı (watch.Picker için): öğe tutamakları AXUIElementRef; dönenler çağıranındır (evidenceWatchRelease).
static void *evidenceAXAt(int pid, double x, double y) {
	if (pid <= 0 || !AXIsProcessTrusted()) return NULL;
	AXUIElementRef app = AXUIElementCreateApplication(pid);
	AXUIElementSetMessagingTimeout(app, 0.5);
	AXUIElementRef el = NULL;
	if (AXUIElementCopyElementAtPosition(app, x, y, &el) != kAXErrorSuccess) el = NULL;
	CFRelease(app);
	return (void *)el;
}

static void *evidenceAXParent(void *el) {
	CFTypeRef p = NULL;
	if (AXUIElementCopyAttributeValue((AXUIElementRef)el, kAXParentAttribute, &p) != kAXErrorSuccess) return NULL;
	return (void *)p;
}

static int evidenceAXSame(void *a, void *b) { return CFEqual((CFTypeRef)a, (CFTypeRef)b) ? 1 : 0; }
static void *evidenceAXRetain(void *el) { CFRetain((CFTypeRef)el); return el; }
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

// elemsRect: izlenen öğelerin hepsini kapsayan güncel dikdörtgen (kaybolanlar yok sayılır); hiçbiri yoksa false.
func elemsRect(els []unsafe.Pointer) (store.XRayRect, bool) {
	var u store.XRayRect
	for _, el := range els {
		if r, ok := elemRect(el); ok {
			u = watch.Union(u, r)
		}
	}
	return u, u.W > 0 && u.H > 0
}

// windowRect: pencerenin güncel dikdörtgeni; pencere kapandıysa false.
func windowRect(wid uint32) (store.XRayRect, bool) {
	var x, y, w, h C.double
	if C.evidenceWatchWindowRect(C.uint(wid), &x, &y, &w, &h) == 0 {
		return store.XRayRect{}, false
	}
	return store.XRayRect{X: int(x), Y: int(y), W: int(w), H: int(h)}, true
}

// axTree: bir uygulamanın erişilebilirlik ağacı (watch.Tree). Ana iş parçacığında ya da arka planda kullanılabilir.
type axTree struct{ pid int }

func (t axTree) At(x, y int) (unsafe.Pointer, bool) {
	el := C.evidenceAXAt(C.int(t.pid), C.double(x), C.double(y))
	return el, el != nil
}

func (axTree) Parent(h unsafe.Pointer) (unsafe.Pointer, bool) {
	p := C.evidenceAXParent(h)
	return p, p != nil
}

func (axTree) Rect(h unsafe.Pointer) (store.XRayRect, bool) { return elemRect(h) }
func (axTree) Same(a, b unsafe.Pointer) bool                { return C.evidenceAXSame(a, b) == 1 }
func (axTree) Retain(h unsafe.Pointer) unsafe.Pointer       { return C.evidenceAXRetain(h) }
func (axTree) Release(h unsafe.Pointer)                     { releaseElem(h) }
