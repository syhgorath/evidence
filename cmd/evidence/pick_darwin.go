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
	selTree      *pickTree // seçicinin ağacı (pencere görüntüsünü tutar)
	pickedElems  []unsafe.Pointer
	pickRects    []store.XRayRect // fare altındaki katmanlar (içten dışa); çizim için saklanır
	pickTrail    string           // katman yolu: `Pencere › Grup › [Düğme "Gönder"]`
	pickRefused  bool             // seçicinin uygulaması öğelerini Evidence'a okutmuyor
)

// refusedText: izin verilmemiş uygulamanın üstünde vurgu yerine yazılır.
const refusedText = "Bu uygulamanın öğeleri okunamıyor: Erişilebilirlik ayarlarında Evidence'a bu uygulama için izin verin · bölge sürükleyebilirsiniz"

// opaqueText: içi okunamayan büyük çizimde (canvas, role=img SVG) yolun sonuna eklenir.
const opaqueText = " · çizimin içi okunamıyor, bölge için sürükleyin"

// pickMove: fare (Quartz) pid'in penceresinin üstünde. Seçim sürerken başka uygulamaya geçilirse (ve henüz ⌥ ile
// seçilmiş öğe yoksa) o uygulamanın ağacına geçilir; öğeler tek uygulamadan seçilir.
func pickMove(pid, x, y int) {
	if selPicker != nil && pid != selPickerPid {
		if len(selPicker.Picked()) > 0 {
			return
		}
		pickClose()
	}
	if selPicker == nil {
		if pid <= 0 {
			return
		}
		if pickRefused = !axReadable(pid); !pickRefused {
			wakeAX(pid, x, y)
		}
		selTree = &pickTree{axTree: axTree{pid}}
		selPicker, selPickerPid = watch.NewPicker[unsafe.Pointer](selTree), pid
	}
	if pickRefused {
		pickTrail = refusedText
		return
	}
	if selPicker.Move(x, y) {
		readLayers()
	}
}

// readLayers: katmanların yerini ve yolunu okur (yalnız öğe ya da seviye değişince; her okuma uygulamaya sorgudur).
func readLayers() {
	pickRects, pickTrail = nil, ""
	if selPicker == nil {
		return
	}
	hs, level := selPicker.Layers()
	t := axTree{selPickerPid}
	var nodes []watch.NodeInfo
	for _, h := range hs {
		r, _ := t.Rect(h)
		pickRects = append(pickRects, r)
		nodes = append(nodes, t.Info(h))
	}
	pickTrail = watch.Trail(nodes, level)
	if len(nodes) > 0 && watch.Opaque(nodes[0].Role, pickRects[0]) {
		pickTrail += opaqueText
	}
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
	move := selPicker.Down
	if up {
		move = selPicker.Up
	}
	if !move() {
		return false
	}
	readLayers()
	return true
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
	selTree.close()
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
		selTree.close()
	}
	readLayers()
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

//export evidencePickLayer
func evidencePickLayer(i C.int, x, y, w, h *C.double) C.int {
	if int(i) >= len(pickRects) {
		return 0
	}
	rectOut(pickRects[i], x, y, w, h)
	return 1
}

// evidencePickTrail: katman yolu (malloc; çağıran free).
//
//export evidencePickTrail
func evidencePickTrail() *C.char { return C.CString(pickTrail) }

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
