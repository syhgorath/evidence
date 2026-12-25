//go:build webview && darwin

package main

// İzlemenin örnekleri: hedefi izleme (taşınan öğe/pencere, çoklu seçim işaretleri), görüntü ve öğeler (yakalama),
// sonuç (kareler ve x-ray). Döngü watch_flow.go'da.

import (
	"slices"
	"time"

	"evidence/internal/capture"
	"evidence/internal/store"
	"evidence/internal/watch"
)

// follow: öğe(ler) ya da pencere taşındıysa çerçeveyi de taşır; çoklu seçimde öğelerin yerini çerçevede işaretler.
func (w *watcher) follow() {
	var r store.XRayRect
	var ok bool
	switch w.mode {
	case modeElem:
		var all bool
		if r, ok, all = elemsRect(w.t.elems); !all && w.refind() {
			r, ok, _ = elemsRect(w.t.elems)
		}
		if ok && w.states != nil && w.scopeRect.W > 0 {
			r = watch.Union(r, w.scopeRect)
		}
		if !ok && !w.elemLost {
			w.elemLost = true
			if w.recording {
				w.rec.Note(time.Since(w.start), "izlenen öğe kayboldu; aynı yer izleniyor")
			}
		}
	case modeWindow:
		r, ok = windowRect(w.t.wid)
	}
	if ok && r != w.rect {
		w.rect = r
		w.dispatch(func() { watchShow(r) })
	}
	w.markElems()
}

// markElems: birden çok öğe izlenirken her birinin güncel yeri çerçevenin içinde işaretlenir (değiştiyse).
func (w *watcher) markElems() {
	if len(w.t.elems) < 2 && w.states == nil { // takipte tek öğe de kartın içinde işaretlenir
		return
	}
	var marks []store.XRayRect
	for _, el := range w.t.elems {
		if m, ok := elemRect(el); ok {
			marks = append(marks, m)
		}
	}
	if slices.Equal(marks, w.marks) {
		return
	}
	w.marks = marks
	r := w.rect
	w.dispatch(func() { watchSetMarks(r, marks) })
}

// sample: hedefin görüntüsü ve (izin varsa) öğeleri. Pencere kapandıysa Hidden.
func (w *watcher) sample() watch.Sample {
	s := watch.Sample{}
	if w.recording {
		s.At = time.Since(w.start)
	}
	png, sig, err := w.grab()
	if err != nil {
		s.Hidden = true
		return s
	}
	s.PNG, s.Sig = png, sig
	if w.trusted {
		s.Elems = []store.XRayElem{}
		if xr := xrayRegionOf(w.rect, w.t.pid); xr != nil {
			s.Elems = append(s.Elems, xr.Elements...)
		}
	}
	return s
}

// grab: bölge modunda ekranın o dikdörtgeni; öğe/pencere modunda pencerenin kendi görüntüsünden kesit
// (üstüne başka pencere gelse de izlenen pencere görünür).
//
// Bölge de, altında bir pencere varsa o pencerenin görüntüsünden kesilir: ekrandan alınsaydı kullanıcı başka
// masaüstüne ya da uygulamaya geçince o köşede ne varsa (başka uygulamalar, Evidence'ın kendi formu) kayda
// girerdi. Altında pencere yoksa ekrandan alınır, ama kullanıcı çerçevenin masaüstünde değilken örnek alınmaz.
func (w *watcher) grab() ([]byte, watch.Sig, error) {
	if w.t.wid == 0 {
		if !onMain(w.dispatch, watchOnActiveSpace) {
			return nil, watch.Sig{}, errOtherSpace
		}
		b, err := capture.Rect(w.rect.X, w.rect.Y, w.rect.W, w.rect.H)
		if err != nil {
			return nil, watch.Sig{}, err
		}
		_, sig, err := watch.Decode(b)
		return b, sig, err
	}
	win, ok := windowRect(w.t.wid)
	if !ok {
		return nil, watch.Sig{}, errWindowGone
	}
	b, err := capture.Window(w.t.wid)
	if err != nil {
		return nil, watch.Sig{}, err
	}
	return watch.Crop(b, win, w.rect)
}

// result: seçilen kareler ve son durumun x-ray'i (uygulama, pencere, adres, öğeler, son karenin yazıları)
// zaman çizgisiyle; önizlemede maskelenmiş hali görünsün diye temizlenir.
func (w *watcher) result() ([][]byte, *store.XRay) {
	shots, tl := w.rec.Result(watchShots)
	x := xrayRegionOf(w.rect, w.t.pid)
	if x == nil {
		x = &store.XRay{}
	}
	x.Source, x.Region, x.Timeline = "macos-izleme", &w.rect, tl
	if len(shots) > 0 {
		x.Text = ocrLines(shots[len(shots)-1])
	}
	clean, err := store.SanitizeXRay(x)
	if err != nil { // öğeler/yazılar sınırı aştıysa zaman çizgisini kaybetme
		clean, _ = store.SanitizeXRay(&store.XRay{Source: x.Source, App: x.App, Window: x.Window, URL: x.URL, Region: x.Region, Timeline: tl})
	}
	return shots, clean
}
