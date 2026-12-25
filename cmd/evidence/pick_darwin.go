//go:build webview && darwin

package main

// Seçim ekranının öğe seçimi (izleme modu): seçim katmanı (overlay_darwin.go) fare, tuş ve tıklamaları buraya
// verir; mantık watch.Picker'da (↑ kapsayıcı, ↓ geri, ⌥ tıklama ekle/çıkar). Hepsi ana iş parçacığında çağrılır.
// Bitmiş seçimin öğeleri selectWatchTarget'a takePicked ile geçer.

/*
#include <stdlib.h>
*/
import "C"

import (
	"time"
	"unsafe"

	"evidence/internal/store"
	"evidence/internal/watch"
)

var (
	selPicker    *watch.Picker[unsafe.Pointer]
	selPickerPid int
	pickedElems  []unsafe.Pointer
)

// pickMove: fare (Quartz) pid'in penceresinin üstünde. Seçim sürerken başka uygulamaya geçilirse (ve henüz ⌥ ile
// seçilmiş öğe yoksa) o uygulamanın ağacına geçilir; öğeler tek uygulamadan seçilir.
func pickMove(pid, x, y int) {
	if selPicker != nil && pid != selPickerPid {
		if len(selPicker.Picked()) > 0 {
			return
		}
		selPicker.Close()
		selPicker = nil
	}
	if selPicker == nil {
		if pid <= 0 {
			return
		}
		wakeAX(pid, x, y)
		selPicker, selPickerPid = watch.NewPicker[unsafe.Pointer](axTree{pid}), pid
	}
	selPicker.Move(x, y)
}

// wakeAX: web içerikli uygulamalar (WKWebView) erişilebilirlik ağacını ilk sorguda kurar ve o sorgu boş döner;
// uygulamaya ilk dokunuşta ağaç kurulana kadar kısa aralıklarla yeniden sorulur (en çok ~0,5 sn, uygulama başına
// bir kez; ağacı hiç olmayan uygulamada da bu kadar bekler).
func wakeAX(pid, x, y int) {
	t := axTree{pid}
	for i := 0; i < 10; i++ {
		if el, ok := t.At(x, y); ok {
			t.Release(el)
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func pickLevel(up bool) bool {
	if selPicker == nil {
		return false
	}
	if up {
		return selPicker.Up()
	}
	return selPicker.Down()
}

func pickToggle() bool { return selPicker != nil && selPicker.Toggle() }

func pickHover() (store.XRayRect, bool) {
	if selPicker == nil {
		return store.XRayRect{}, false
	}
	return selPicker.Hover()
}

func pickPicked() []store.XRayRect {
	if selPicker == nil {
		return nil
	}
	return selPicker.Picked()
}

// pickFinish: seçimi bitirir; öğeler takePicked için saklanır. Öğe yoksa false (çağıran pencereyi seçer).
func pickFinish() (store.XRayRect, bool) {
	if selPicker == nil {
		return store.XRayRect{}, false
	}
	hs, union, ok := selPicker.Finish()
	selPicker = nil
	if !ok {
		for _, h := range hs {
			releaseElem(h)
		}
		return store.XRayRect{}, false
	}
	releaseAll(pickedElems)
	pickedElems = hs
	return union, true
}

// pickClose: seçim katmanı kapandı (bitti ya da vazgeçildi): yarım seçim bırakılır.
func pickClose() {
	if selPicker != nil {
		selPicker.Close()
		selPicker = nil
	}
}

// takePicked: son seçimin öğeleri (çağıranın; releaseAll) ve sıfırlama.
func takePicked() []unsafe.Pointer {
	hs := pickedElems
	pickedElems = nil
	return hs
}

func releaseAll(hs []unsafe.Pointer) {
	for _, h := range hs {
		releaseElem(h)
	}
}

func rectOut(r store.XRayRect, x, y, w, h *C.double) {
	*x, *y, *w, *h = C.double(r.X), C.double(r.Y), C.double(r.W), C.double(r.H)
}

//export evidencePickMove
func evidencePickMove(pid C.int, x, y C.double) { pickMove(int(pid), int(x), int(y)) }

//export evidencePickLevel
func evidencePickLevel(up C.int) C.int { return boolC(pickLevel(up == 1)) }

//export evidencePickToggle
func evidencePickToggle() C.int { return boolC(pickToggle()) }

//export evidencePickHover
func evidencePickHover(x, y, w, h *C.double) C.int {
	r, ok := pickHover()
	rectOut(r, x, y, w, h)
	return boolC(ok)
}

//export evidencePickRect
func evidencePickRect(i C.int, x, y, w, h *C.double) C.int {
	rs := pickPicked()
	if int(i) >= len(rs) {
		return 0
	}
	rectOut(rs[i], x, y, w, h)
	return 1
}

//export evidencePickFinish
func evidencePickFinish(x, y, w, h *C.double) C.int {
	r, ok := pickFinish()
	rectOut(r, x, y, w, h)
	return boolC(ok)
}

//export evidencePickClose
func evidencePickClose() { pickClose() }

func boolC(b bool) C.int {
	if b {
		return 1
	}
	return 0
}
