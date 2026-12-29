//go:build webview && darwin

package main

// Seçim katmanının (overlay_darwin.go) Go tarafındaki durumu: süren seçim, sonucu ve izleme hedefi.

/*
extern void evidenceStartSelection(int watch);
extern void evidenceTakeSelTarget(int *pid, unsigned int *wid);
extern void evidenceCancelSelection(void);
*/
import "C"

import (
	"errors"
	"sync"
	"time"
	"unsafe"

	"evidence/internal/store"
)

type selection struct {
	ok     bool
	window bool // tek tıklama: tıklanan pencere (sahibi evidenceTakeSelTarget'ta)
	rect   store.XRayRect
}

var (
	selMu sync.Mutex
	selCh chan selection
)

func selectionDone(ok, window bool, x, y, w, h float64) {
	selMu.Lock()
	ch := selCh
	selCh = nil
	selMu.Unlock()
	if ch != nil {
		ch <- selection{ok, window, store.XRayRect{X: int(x + 0.5), Y: int(y + 0.5), W: int(w + 0.5), H: int(h + 0.5)}}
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

// selectRegion: seçim katmanını açar ve kullanıcının seçimini bekler (goroutine'den çağrılır).
func selectRegion(dispatch func(func())) (regionPick, error) {
	s, err := selectWith(dispatch, false)
	if err != nil || !s.window {
		return regionPick{rect: s.rect}, err
	}
	t := takeTarget(dispatch, s.rect)
	return regionPick{rect: s.rect, pid: t.pid, wid: t.wid}, nil
}

// selectWatchTarget: izleme modunda seçim (öğe, pencere ya da bölge).
func selectWatchTarget(dispatch func(func())) (watchTarget, error) {
	s, err := selectWith(dispatch, true)
	if err != nil {
		return watchTarget{}, err
	}
	return takeTarget(dispatch, s.rect), nil
}

func takeTarget(dispatch func(func()), r store.XRayRect) watchTarget {
	var pid C.int
	var wid C.uint
	var els []unsafe.Pointer
	ch := make(chan struct{})
	dispatch(func() { C.evidenceTakeSelTarget(&pid, &wid); els = takePicked(); close(ch) })
	<-ch
	return watchTarget{rect: r, pid: int(pid), wid: uint32(wid), elems: els}
}

func selectWith(dispatch func(func()), watch bool) (selection, error) {
	mode := C.int(0) // 1: izleme; 2: izleme ama öğeler okunamıyor (ipucu izni anlatır)
	if watch {
		mode = 1
		if accessibilityPermission(false) != "granted" {
			mode = 2
		}
	}
	ch := make(chan selection, 1)
	selMu.Lock()
	if selCh != nil {
		selMu.Unlock()
		return selection{}, errors.New("başka bir seçim sürüyor")
	}
	selCh = ch
	selMu.Unlock()
	dispatch(func() { C.evidenceStartSelection(mode) })
	select {
	case s := <-ch:
		if !s.ok {
			return selection{}, errSelectionCancelled
		}
		return s, nil
	case <-time.After(3 * time.Minute):
		dispatch(func() { C.evidenceCancelSelection() })
		return selection{}, errSelectionCancelled
	}
}
