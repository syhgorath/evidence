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

const (
	screenEvery = time.Second   // kartın durum yazısı en çok bu sıklıkla okunur (erişilebilirlik ağacı pahalı)
	trackMax    = 6 * time.Hour // takip en çok bu kadar sürer
	idleNote    = time.Hour     // bu kadar süre durum değişmezse kayda not düşülür
)

// trackOnTick: takipte örnek aralığında: kare her aralıkta alınmaz (saatler sürer); yalnız durum değişince
// (observe) ve tıklamada. Son durumda (birleşti/kapandı) ya da trackMax dolunca takip biter (false).
func (w *watcher) trackOnTick() bool {
	el := time.Since(w.start)
	if el > trackMax {
		w.rec.Note(el, "6 saat doldu; takip kendiliğinden durdu")
		return false
	}
	w.trackTick()
	if st, ok := w.states.Final(); ok {
		w.rec.Note(el, "takip bitti: "+string(st))
		return false
	}
	if !w.idleNoted && time.Since(w.changedAt) >= idleNote {
		w.idleNoted = true
		w.rec.Note(el, watch.Span(idleNote)+" boyunca durum değişmedi")
	}
	w.showState()
	return true
}

// trackStart: kayıt başlarken: takip kimliği varsa durum izleyicisi ve (kartta PR adresi varsa) GitHub okuyucusu.
func (w *watcher) trackStart() {
	if !w.hasIdent || len(w.t.elems) == 0 {
		return
	}
	w.states = watch.NewStateTracker()
	w.rec.FoldBackground() // saatler süren kayıtta uygulamanın düzenli işleri özetlenir
	w.changedAt = time.Now()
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
	card, ok := watch.Members[unsafe.Pointer](tree, w.t.elems[0], w.ident)
	if !ok {
		return "", false
	}
	defer releaseAll(card)
	if r, ok, _ := elemsRect(card); ok {
		w.scopeRect = r // takipte çerçeve ve görüntü kartı kapsar (durum yazısı seçilen düğmenin dışında olabilir)
	}
	text := ""
	for _, m := range card {
		text += watch.StateText[unsafe.Pointer](tree, m)
	}
	return text, true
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

// observe: durum satırlarını yazar; durum değiştiyse kontrol noktası karesi alınır.
func (w *watcher) observe(at time.Duration, src watch.Source, st watch.PRState) {
	lines := w.states.Observe(at, src, st)
	for _, line := range lines {
		w.rec.State(at, line)
	}
	if len(lines) > 0 {
		w.changedAt, w.idleNoted = time.Now(), false
		w.rec.ShotStates(w.add(w.sample())) // kontrol noktası: durum değişikliğinin görüntüsü
	}
}
