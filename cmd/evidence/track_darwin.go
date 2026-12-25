//go:build webview && darwin

package main

// Takip durumu (docs/izleme.md "Takip" adım 3): takip kimliği olan izlemede kartın ekrandaki durum yazısı saniyede
// bir, GitHub durumu (kartta PR adresi varsa, gh salt okuma) ghEvery'de bir okunur; StateTracker değişiklikleri,
// geri dönüşleri ve ayrışmayı DURUM satırları olarak kayda yazar.

import (
	"time"
	"unsafe"

	"evidence/internal/watch"
)

// screenEvery: kartın durum yazısı en çok bu sıklıkla okunur (erişilebilirlik ağacını gezmek pahalı).
const screenEvery = time.Second

// trackStart: kayıt başlarken: takip kimliği varsa durum izleyicisi ve (kartta PR adresi varsa) GitHub okuyucusu.
func (w *watcher) trackStart() {
	if !w.hasIdent || len(w.t.elems) == 0 {
		return
	}
	w.states = watch.NewStateTracker()
	w.states.DivergeFor = 4*ghEvery + 2*screenEvery // GitHub en çok ghEvery geriden gelir
	text, ok := w.scopeText()
	if !ok {
		return
	}
	w.observeScreen(text)
	if url := watch.PRURL(text, w.ident.Key); url != "" {
		w.gh = startGH(url)
		w.rec.Note(time.Since(w.start), "GitHub durumu okunuyor: "+url)
	} else {
		w.rec.Note(time.Since(w.start), "GitHub durumu okunmuyor: kartta PR adresi yok")
	}
}

// trackTick: örnek aralığında: kartın durum yazısı (screenEvery'de bir).
func (w *watcher) trackTick() {
	if w.states == nil || time.Since(w.screenAt) < screenEvery {
		return
	}
	w.screenAt = time.Now()
	if text, ok := w.scopeText(); ok {
		w.observeScreen(text)
	}
}

// scopeText: kartın (kimliği taşıyan kapsam) düğme dışı yazıları ve bağlantı adresleri.
func (w *watcher) scopeText() (string, bool) {
	tree := axTree{w.t.pid}
	scope, ok := watch.ScopeOf[unsafe.Pointer](tree, w.t.elems[0], w.ident.Up[0])
	if !ok {
		return "", false
	}
	defer tree.Release(scope)
	return watch.StateText[unsafe.Pointer](tree, scope), true
}

func (w *watcher) observeScreen(text string) {
	if st, ok := watch.ScreenState(text); ok {
		w.observe(time.Since(w.start), watch.SrcScreen, st)
	}
}

// onGH: GitHub okuyucusunun sonucu; hata bir kez yazılır.
func (w *watcher) onGH(r ghResult) {
	if !w.recording || w.states == nil {
		return
	}
	at := max(r.at.Sub(w.start), 0)
	if r.err != nil {
		if !w.ghFailed {
			w.ghFailed = true
			w.rec.Note(at, "GitHub okunamadı: "+r.err.Error())
		}
		return
	}
	w.observe(at, watch.SrcGitHub, r.st)
}

func (w *watcher) observe(at time.Duration, src watch.Source, st watch.PRState) {
	for _, line := range w.states.Observe(at, src, st) {
		w.rec.State(at, line)
	}
}
