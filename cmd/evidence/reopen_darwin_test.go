//go:build webview && darwin

package main

import (
	"testing"
	"unsafe"

	"evidence/internal/store"
	"evidence/internal/web"
)

// Gizlenmiş pencere Dock'tan geri gelir (gerçek kullanım, 2026-12-29: uygulama öne geliyor, pencere çıkmıyordu).
func TestReopenShowsWindow(t *testing.T) {
	var open, hidden, back bool
	onMainThread(func() {
		handleReopen()
		testWindow(true)
		open = windowOnScreen()
		closeToMenuBar()
		hidden = !windowOnScreen()
		sendReopen()
		back = windowOnScreen()
		closeToMenuBar()
		testWindow(false)
	})
	if !open || !hidden {
		t.Fatalf("test hazırlığı: açık=%v gizli=%v", open, hidden)
	}
	if !back {
		t.Fatal("yeniden açma olayı gizli pencereyi geri getirmedi")
	}
}

// Başla ilk örnekten önce gelirse de kayıtta "önce" karesi vardır (gerçek kullanım, GitArc, 2026-12-29: takipte durum
// değişmeyince kayıt karesiz kalıp Durdur'da atılıyordu).
func TestBeginBeforeFirstSample(t *testing.T) {
	tg := startE2ETarget(t)
	w := newWatcher(watchTarget{rect: tg.rect, pid: tg.pid, wid: tg.wid}, mainDispatch)
	w.begin()
	if w.rec.Empty() {
		t.Fatal("ilk örnekten önce başlayan kayıtta kare yok")
	}
	if _, x := w.result(); countKind(x, store.TLClick) != 0 {
		t.Fatal("tıklama beklenmiyordu")
	}
	onMainThread(func() { setWatchMenu("") })
}

// Kayıt, seçilen öğenin adıyla başlar; bulgunun başlığı ondan üretilir (gerçek kullanım, GitArc, 2026-12-29: düğme
// push'tan sonra kaybolunca başlık altındaki alanın adı oluyordu).
func TestRecordingNamesPickedElement(t *testing.T) {
	requireAX(t)
	tg := startE2ETarget(t)
	tg.say(t, "title Parsel")
	g := tg.where(t)
	hoverOn(t, tg, g["create"])
	var els []unsafe.Pointer
	onMainThread(func() { pickFinish(); els = takePicked() })
	w := newWatcher(watchTarget{rect: g["create"], pid: tg.pid, wid: tg.wid, elems: els}, mainDispatch)
	defer releaseAll(els)
	w.begin()
	_, x := w.result()
	if len(x.Timeline) == 0 || x.Timeline[0].Text != `izlenen: Button "Create PR"` {
		t.Fatalf("ilk satır seçilen öğe değil: %+v", x.Timeline)
	}
	onMainThread(func() { setWatchMenu("") })
}

// Evidence başka uygulamanın arkasında açıkken ⌃⌥E'den ya da adaptörün bölge seçiminden vazgeçilince penceresi geri gelir.
func TestCaptureCancelKeepsBackgroundWindow(t *testing.T) {
	if screenPermission() == "denied" {
		t.Skip("ekran kaydı izni yok")
	}
	front := func(js string) { t.Errorf("vazgeçilince arayüz çağrıldı: %s", js) }
	for name, flow := range map[string]func(){
		"kısayol": func() { quickCapture(nil, front, mainDispatch) },
		"adaptör": func() { ingestFlow(nil, web.IngestRequest{}, nil, mainDispatch, front) },
	} {
		t.Run(name, func(t *testing.T) {
			var active, before, during, after bool
			onMainThread(func() { testWindow(true); active, before = windowVisible(), windowOnScreen() })
			defer onMainThread(func() { testWindow(false) })
			if active || !before {
				t.Skipf("pencere arkada açılamadı (etkin=%v, açık=%v)", active, before)
			}
			done := make(chan struct{})
			go func() { flow(); close(done) }()
			waitFor(t, "bölge seçimi açıldı", selectionActive)
			onMainThread(func() { during = windowOnScreen(); cancelSelection() })
			<-done
			onMainThread(func() { after = windowOnScreen() })
			if during || !after {
				t.Fatalf("pencere seçim sürerken açık=%v, vazgeçince açık=%v; beklenen false, true", during, after)
			}
		})
	}
}
