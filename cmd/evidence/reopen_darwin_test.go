//go:build webview && darwin

package main

import (
	"testing"

	"evidence/internal/store"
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
