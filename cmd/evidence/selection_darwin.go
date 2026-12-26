//go:build webview && darwin

package main

// Seçim katmanının (overlay_darwin.go) Go tarafındaki durumu: süren seçim, sonucu ve izleme hedefi.

import (
	"errors"
	"sync"
	"unsafe"

	"evidence/internal/store"
)

type selection struct {
	ok   bool
	rect store.XRayRect
}

var (
	selMu sync.Mutex
	selCh chan selection
)

func selectionDone(ok bool, x, y, w, h float64) {
	selMu.Lock()
	ch := selCh
	selCh = nil
	selMu.Unlock()
	if ch != nil {
		ch <- selection{ok, store.XRayRect{X: int(x + 0.5), Y: int(y + 0.5), W: int(w + 0.5), H: int(h + 0.5)}}
	}
}

// errSelectionCancelled: kullanıcı Esc ile vazgeçti (ya da tıklanan yerde pencere yoktu).
var errSelectionCancelled = errors.New("seçim iptal edildi")

// watchTarget: izleme seçiminin hedefi. elems doluysa öğe(ler) izlenir; çerçeve hepsini kapsar (releaseAll).
type watchTarget struct {
	rect  store.XRayRect
	pid   int
	wid   uint32
	elems []unsafe.Pointer
}

// elem: ilk öğe (yoksa nil): tıklama tarifi, "ona git".
func (t watchTarget) elem() unsafe.Pointer {
	if len(t.elems) == 0 {
		return nil
	}
	return t.elems[0]
}

// selectionActive: bölge seçimi sürüyor mu (⌃⌥R seçim ekranındayken vazgeçirir).
func selectionActive() bool {
	selMu.Lock()
	defer selMu.Unlock()
	return selCh != nil
}
