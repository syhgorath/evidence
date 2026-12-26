//go:build webview && darwin

package main

// Seçicinin ağacı: noktadaki öğeyi pencere ağacının anlık görüntüsüyle düzeltir (watch.Deeper).

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework ApplicationServices
#import <Cocoa/Cocoa.h>
#import <ApplicationServices/ApplicationServices.h>
#include <stdlib.h>
#include <string.h>

typedef struct { void *el; double x, y, w, h; int parent; char role[32]; } evSnapNode;

static void evSnapWalk(AXUIElementRef el, int parent, int depth, evSnapNode *out, int max, int *n, CFAbsoluteTime end) {
	if (*n >= max || depth > 80 || CFAbsoluteTimeGetCurrent() > end) return;
	NSArray *names = @[(id)kAXRoleAttribute, (id)kAXPositionAttribute, (id)kAXSizeAttribute, (id)kAXChildrenAttribute];
	CFArrayRef vals = NULL;
	if (AXUIElementCopyMultipleAttributeValues(el, (CFArrayRef)names, 0, &vals) != kAXErrorSuccess || vals == NULL) return;
	int me = (*n)++;
	evSnapNode *o = &out[me];
	memset(o, 0, sizeof *o);
	o->el = (void *)CFRetain(el);
	o->parent = parent;
	id role = [(NSArray *)vals objectAtIndex:0], kids = [(NSArray *)vals objectAtIndex:3];
	if ([role isKindOfClass:[NSString class]]) strlcpy(o->role, [role UTF8String], sizeof o->role);
	CFTypeRef pv = CFArrayGetValueAtIndex(vals, 1), sv = CFArrayGetValueAtIndex(vals, 2);
	CGPoint p; CGSize s; // okunamayan değer hata taşıyan AXValue'dur: AXValueGetValue 0 döner
	if (CFGetTypeID(pv) == AXValueGetTypeID() && CFGetTypeID(sv) == AXValueGetTypeID() &&
	    AXValueGetValue(pv, kAXValueCGPointType, &p) && AXValueGetValue(sv, kAXValueCGSizeType, &s)) {
		o->x = p.x; o->y = p.y; o->w = s.width; o->h = s.height;
	}
	if ([kids isKindOfClass:[NSArray class]])
		for (id k in kids) evSnapWalk((AXUIElementRef)k, me, depth + 1, out, max, n, end);
	CFRelease(vals);
}

// evidenceAXSnapshot: el'in penceresinin ağacı (ön sıralı; en çok max öğe, 0,25 sn). Öğeler çağıranındır.
static int evidenceAXSnapshot(void *el, evSnapNode *out, int max) {
	int n = 0;
	@autoreleasepool {
		CFTypeRef win = NULL;
		if (AXUIElementCopyAttributeValue((AXUIElementRef)el, kAXWindowAttribute, &win) != kAXErrorSuccess || win == NULL) return 0;
		evSnapWalk((AXUIElementRef)win, -1, 0, out, max, &n, CFAbsoluteTimeGetCurrent() + 0.25);
		CFRelease(win);
	}
	return n;
}
*/
import "C"

import (
	"time"
	"unsafe"

	"evidence/internal/store"
	"evidence/internal/watch"
)

const (
	maxSnap = 4000            // görüntüdeki en çok öğe
	snapAge = 1 * time.Second // bundan eskiyse yeniden okunur (sayfa değişmiş olabilir)
)

// pickTree: axTree, At düzeltilmiş hâliyle. Yalnız ana iş parçacığında; bitince close.
type pickTree struct {
	axTree
	els   []unsafe.Pointer
	nodes []watch.SnapNode
	at    time.Time
}

func (t *pickTree) At(x, y int) (unsafe.Pointer, bool) {
	el, ok := t.axTree.At(x, y)
	if !ok {
		return nil, false
	}
	if hit := t.index(el); hit >= 0 {
		if i := watch.Deeper(t.nodes, hit, x, y); i != hit {
			t.Release(el)
			return t.Retain(t.els[i]), true
		}
	}
	return el, true
}

// index: öğenin görüntüdeki sırası; görüntü eskiyse ya da öğe yoksa yeniden okunur. Bulunamazsa -1.
func (t *pickTree) index(el unsafe.Pointer) int {
	if time.Since(t.at) < snapAge {
		if i := t.find(el); i >= 0 {
			return i
		}
		if time.Since(t.at) < snapAge/4 {
			return -1 // az önce okundu: art arda okuma fareyi takıltır
		}
	}
	t.read(el)
	return t.find(el)
}

func (t *pickTree) find(el unsafe.Pointer) int {
	for i, e := range t.els {
		if t.Same(e, el) {
			return i
		}
	}
	return -1
}

func (t *pickTree) read(el unsafe.Pointer) {
	t.close()
	buf := make([]C.evSnapNode, maxSnap)
	n := int(C.evidenceAXSnapshot(el, &buf[0], maxSnap))
	for _, b := range buf[:n] {
		t.els = append(t.els, b.el)
		t.nodes = append(t.nodes, watch.SnapNode{Role: C.GoString(&b.role[0]), Parent: int(b.parent),
			Rect: store.XRayRect{X: int(b.x), Y: int(b.y), W: int(b.w), H: int(b.h)}})
	}
	t.at = time.Now()
}

func (t *pickTree) close() {
	releaseAll(t.els)
	t.els, t.nodes, t.at = nil, nil, time.Time{}
}
