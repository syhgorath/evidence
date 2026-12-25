//go:build webview && darwin

package main

// İlk aşamanın (gerçek denemelerde bulunan) çerçeve hatalarının geriye dönük testleri; hedef uygulama
// watch_e2e_darwin_test.go'da. Her biri testdata/mutants.txt'de bir mutantla korunur.

import (
	"bytes"
	"image"
	_ "image/png"
	"testing"
	"time"
)

func uiNow() watchUI {
	var u watchUI
	onMainThread(func() { u = watchInspect() })
	return u
}

// Önüne pencere gelince çerçeve gizlenir, panel (Durdur) hep kalır; neredeyse saydam pencere örtmez; örtü
// kalkınca çerçeve geri gelir. Eski hatalar: çerçeve önüne gelen pencerelerin (Evidence dahil) üstünde kalıyordu
// (84535f2); örtülünce panel de gizleniyor, Durdur'a ulaşılamıyordu (ebb660c).
func TestWatchE2ECoverHidesFrameKeepsPanel(t *testing.T) {
	tg := startE2ETarget(t)
	startE2EWatch(t, tg)
	waitFor(t, "çerçeve görünür", func() bool { return uiNow().frame })
	tg.say(t, "cover")
	waitFor(t, "örtülünce çerçeve gizlenir", func() bool { return !uiNow().frame })
	if !uiNow().panel {
		t.Fatal("örtülünce panel (Durdur) de gizlendi")
	}
	tg.say(t, "ghost")
	waitFor(t, "saydam pencere örtmez: çerçeve görünür", func() bool { return uiNow().frame })
	time.Sleep(3 * watchTick)
	if !uiNow().frame {
		t.Fatal("neredeyse saydam pencere çerçeveyi gizledi")
	}
	tg.say(t, "cover")
	waitFor(t, "yeniden örtülünce gizlenir", func() bool { return !uiNow().frame })
	tg.say(t, "uncover")
	waitFor(t, "örtü kalkınca çerçeve geri gelir", func() bool { return uiNow().frame })
}

// Bölge izlemesinin karesi, altındaki pencerenin kendi görüntüsünden alınır: önüne başka pencere gelse de izlenen
// pencerenin içi kaydedilir. Eski hata: bölge ekrandan alınıyordu; başka uygulama/masaüstü kayda giriyordu (08c6098).
func TestWatchGrabRegionUsesWindowImage(t *testing.T) {
	tg := startE2ETarget(t)
	r := tg.rect
	r.X, r.Y, r.W, r.H = r.X+40, r.Y+60, 80, 50 // pencerenin içinde bir bölge (bölge modu)
	w := newWatcher(watchTarget{rect: r, pid: tg.pid, wid: tg.wid}, mainDispatch)
	if w.mode != modeRegion {
		t.Fatalf("bölge modu bekleniyordu: %v", w.mode)
	}
	tg.say(t, "cover")
	time.Sleep(500 * time.Millisecond)
	png, _, err := w.grab()
	if err != nil {
		t.Fatalf("bölge alınamadı: %v", err)
	}
	img, _, err := image.Decode(bytes.NewReader(png))
	if err != nil {
		t.Fatal(err)
	}
	b := img.Bounds()
	cr, cg, cb, _ := img.At(b.Min.X+b.Dx()/2, b.Min.Y+b.Dy()/2).RGBA()
	if cg>>8 > cr>>8+60 && cg>>8 > cb>>8+60 {
		t.Fatalf("bölgenin karesinde öndeki (yeşil) pencere var, izlenen pencere değil: rgb(%d,%d,%d)", cr>>8, cg>>8, cb>>8)
	}
}
