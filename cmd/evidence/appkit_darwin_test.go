//go:build webview && darwin

package main

// AppKit pencereleri yalnız ana iş parçacığında kurulur: test ikilisinin ana goroutine'i ana iş parçacığına
// kilitlenir, testler ayrı goroutine'de koşar ve AppKit işlerini onMainThread ile ona yollar.

import (
	"os"
	"runtime"
	"testing"

	"evidence/internal/store"
)

func init() { runtime.LockOSThread() }

// mainThread: ana iş parçacığının kuyruğu (sıralı; uygulamadaki webview Dispatch gibi beklemeden ekler).
var mainThread = make(chan func(), 256)

// mainDispatch: uygulamadaki dispatch'in test karşılığı.
func mainDispatch(f func()) { mainThread <- f }

func TestMain(m *testing.M) {
	done := make(chan int)
	go func() { done <- m.Run() }()
	for {
		select {
		case f := <-mainThread:
			f()
		case code := <-done:
			os.Exit(code)
		}
	}
}

func onMainThread(f func()) {
	ok := make(chan struct{})
	mainThread <- func() { f(); close(ok) }
	<-ok
}

// Form açılırken (Detay, Durdur sonrası özet) uygulama pencereleri öne getirilir; gizlenmiş izleme çerçevesi
// ve paneli bununla yeniden belirmemeli (önceden her açılışta bulunulan masaüstünde donmuş halde kalıyordu).
func TestShowWindowKeepsWatchFrameHidden(t *testing.T) {
	var shown, after bool
	onMainThread(func() {
		watchShow(store.XRayRect{X: 0, Y: 0, W: 8, H: 8})
		shown = watchVisible()
		watchHide()
		orderFrontWindows()
		after = watchVisible()
		watchHide()
	})
	if !shown {
		t.Fatal("watchShow çerçeveyi göstermedi; test bir şey ölçmüyor")
	}
	if after {
		t.Fatal("gizlenmiş izleme çerçevesi/paneli, pencereler öne getirilince yeniden göründü")
	}
}

// Çerçeve yalnız seçimin yapıldığı masaüstünde durur (eski hata 7cf2b19: tüm masaüstlerinde görünüp kullanıcının
// peşinden geliyordu); panel her temada koyu (68199b3: açık temada Durdur okunmuyordu).
func TestWatchWindowSettings(t *testing.T) {
	var u watchUI
	onMainThread(func() {
		watchShow(store.XRayRect{X: 0, Y: 0, W: 8, H: 8})
		u = watchInspect()
		watchHide()
	})
	if u.allSpaces {
		t.Error("çerçeve tüm masaüstlerinde: kullanıcı başka masaüstüne geçince peşinden gelir")
	}
	if !u.dark {
		t.Error("panel koyu görünümde değil: açık temada Durdur okunmaz")
	}
}

// Panel çerçevenin üstünde, sığmazsa altında, o da sığmazsa (ekranı dolduran pencere) içinde sağ üstte; her
// durumda görünür alanda. Eski hata (ebb660c): tam pencere seçilince panel ekran dışına düşüyordu.
func TestWatchPanelPosition(t *testing.T) {
	vis := [4]float64{0, 50, 1440, 825} // Cocoa: Dock üstü, menü çubuğu altı (üst kenar 875)
	cases := []struct {
		name   string
		r      [4]float64
		wx, wy float64
	}{
		{"üstte", [4]float64{400, 300, 300, 200}, 310, 504},
		{"altta (üstü sığmaz)", [4]float64{400, 300, 300, 575}, 310, 268},
		{"içeride sağ üst (ekranı dolduran)", [4]float64{0, 50, 1440, 825}, 1040, 837},
		{"sağdan taşan", [4]float64{1300, 300, 400, 200}, 1046, 504},
	}
	for _, c := range cases {
		x, y := watchPanelIn(c.r, vis)
		if x != c.wx || y != c.wy {
			t.Errorf("%s: panel (%v, %v), beklenen (%v, %v)", c.name, x, y, c.wx, c.wy)
		}
		if x < vis[0] || y < vis[1] || x+390 > vis[0]+vis[2] || y+28 > vis[1]+vis[3] {
			t.Errorf("%s: panel görünür alanın dışında (%v, %v)", c.name, x, y)
		}
	}
}

// Durdur'dan önce yapılıp döngü meşgulken bekleyen tıklama kayda girer (eski hata: select Durdur'u önce seçerse
// son tıklama kayboluyordu; uçtan uca testte aralıklı görüldü).
func TestDrainClicksBeforeStop(t *testing.T) {
	r := store.XRayRect{X: 10, Y: 10, W: 100, H: 100}
	w := newWatcher(watchTarget{rect: r}, mainDispatch)
	clicks := make(chan [2]float64, 4)
	clicks <- [2]float64{50, 50}
	clicks <- [2]float64{60, 60}
	w.drainClicks(clicks)
	_, tl := w.rec.Result(10)
	n := 0
	for _, e := range tl {
		if e.Kind == store.TLClick {
			n++
		}
	}
	if n != 2 || len(clicks) != 0 {
		t.Fatalf("bekleyen tıklamalar işlenmedi: %d tıklama, kanalda %d", n, len(clicks))
	}
}

// Evidence başka uygulamanın arkasında açıkken izleme seçiminden vazgeçilince penceresi geri gelir (gerçek kullanım,
// GitArc, 2026-12-29: Durdur'dan sonra pencere kayboluyordu).
func TestWatchCancelKeepsBackgroundWindow(t *testing.T) {
	var active, before, during, after bool
	onMainThread(func() { testWindow(true); active, before = windowVisible(), windowOnScreen() })
	defer onMainThread(func() { testWindow(false) })
	if active || !before {
		t.Skipf("pencere arkada açılamadı (etkin=%v, açık=%v)", active, before)
	}
	giveBack := giveBackFunc(mainDispatch)
	done := make(chan error, 1)
	go func() { _, err := selectWatchTarget(mainDispatch); done <- err }()
	waitFor(t, "seçim katmanı açıldı", func() (open bool) { onMainThread(func() { open, _ = selTracksMouse() }); return open })
	onMainThread(func() { during = windowOnScreen(); cancelSelection() })
	<-done
	giveBack()
	onMainThread(func() { after = windowOnScreen() })
	if during || !after {
		t.Fatalf("pencere seçim sürerken açık=%v, vazgeçince açık=%v; beklenen false, true", during, after)
	}
}

// Vurgu çerçevesi öğenin dışındadır (içine çizilince küçük karttaki yazıyı örtüyordu); ekran kenarında ekranda kalır.
func TestFrameAroundKeepsText(t *testing.T) {
	screen := [4]float64{0, 0, 1440, 900}
	for r, want := range map[[4]float64][4]float64{
		{100, 100, 70, 8}: {98, 98, 74, 12},
		{0, 0, 1440, 900}: screen,
		{0, 200, 50, 20}:  {0, 198, 52, 24},
	} {
		if got := frameAround(r, screen, 2); got != want {
			t.Errorf("%v çerçevesi %v, beklenen %v", r, got, want)
		}
	}
}
