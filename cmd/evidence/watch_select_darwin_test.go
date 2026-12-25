//go:build webview && darwin

package main

// Takip adım 1 (docs/izleme.md "Takip"): Başla düğmesi ve çoklu seçim; hedef uygulama watch_e2e_darwin_test.go'da.

import (
	"testing"
	"time"
	"unsafe"

	"evidence/internal/store"
	"evidence/internal/watch"
)

// Başla: çerçeveye tıklamadan kaydı başlatır; hazırken Başla, kayıt sürerken Detay görünür. Durdur'da tıklamasız
// kayıt forma gider.
func TestWatchE2EStartButton(t *testing.T) {
	tg := startE2ETarget(t)
	w := startE2EWatch(t, tg)
	if u := uiNow(); !u.start || u.detail {
		t.Fatalf("hazırken Başla görünmeli, Detay gizli olmalı: %+v", u)
	}
	watchStartPressed()
	waitFor(t, "Başla'dan sonra Detay görünür, Başla gizlenir", func() bool { u := uiNow(); return u.detail && !u.start })
	time.Sleep(3 * watchTick)
	watchStopPressed()
	select {
	case f := <-w.outs:
		if f.live || f.shots == 0 || countKind(f.x, store.TLClick) != 0 {
			t.Fatalf("Durdur: live=%v kare=%d tıklama=%d; beklenen son hal, kare>0, tıklama yok", f.live, f.shots, countKind(f.x, store.TLClick))
		}
	case <-w.gaveBack:
		t.Fatal("Başla kaydı başlatmadı: Durdur'da kayıt yok sayıldı")
	case <-time.After(e2eWait):
		t.Fatal("form açılmadı")
	}
	w.ended(t)
}

func requireAX(t *testing.T) {
	t.Helper()
	if accessibilityPermission(false) != "granted" {
		t.Skip("erişilebilirlik izni yok; öğe seçimi testi atlandı")
	}
}

func center(r store.XRayRect) (int, int) { return r.X + r.W/2, r.Y + r.H/2 }

// near: iki dikdörtgen en çok 2 nokta farkla aynı (yuvarlama).
func near(a, b store.XRayRect) bool {
	d := func(x, y int) bool { return x-y <= 2 && y-x <= 2 }
	return d(a.X, b.X) && d(a.Y, b.Y) && d(a.W, b.W) && d(a.H, b.H)
}

func contains(o, i store.XRayRect) bool {
	return i.X >= o.X && i.Y >= o.Y && i.X+i.W <= o.X+o.W && i.Y+i.H <= o.Y+o.H
}

// Gerçek erişilebilirlik ağacında seçim: fare altındaki düğme vurgulanır, ↑ kartına (iki düğmeyi de kapsayan
// kapsayıcı) çıkar, ↓ düğmeye geri iner.
func TestPickHierarchyAX(t *testing.T) {
	requireAX(t)
	tg := startE2ETarget(t)
	g := tg.where(t)
	hoverOn(t, tg, g["create"])
	var hover, up, down store.XRayRect
	var okUp bool
	onMainThread(func() {
		hover, _ = pickHover()
		okUp = pickLevel(true)
		up, _ = pickHover()
		pickLevel(false)
		down, _ = pickHover()
		pickClose()
	})
	if !near(hover, g["create"]) {
		t.Fatalf("vurgu %v, beklenen Create PR %v", hover, g["create"])
	}
	if !okUp || !contains(up, g["create"]) || !contains(up, g["merge"]) || near(up, hover) {
		t.Fatalf("↑: %v (ok=%v); iki düğmeyi kapsayan kart bekleniyordu", up, okUp)
	}
	if !near(down, g["create"]) {
		t.Fatalf("↓: %v, beklenen Create PR", down)
	}
}

// ⌥ ile iki düğme seçilir; izleme ikisini kapsayan çerçeveyle başlar, içinde iki işaret durur; kart kayınca çerçeve
// de kayar (son halin bölgesi yeni yer).
func TestWatchE2EMultiElementFollow(t *testing.T) {
	requireAX(t)
	tg := startE2ETarget(t)
	g := tg.where(t)
	for _, name := range []string{"create", "merge"} {
		hoverOn(t, tg, g[name])
		onMainThread(func() { pickToggle() })
	}
	var union store.XRayRect
	var ok bool
	var els []unsafe.Pointer
	onMainThread(func() {
		union, ok = pickFinish()
		els = takePicked()
	})
	t.Cleanup(func() { releaseAll(els) })
	if !ok || len(els) != 2 || !near(union, watch.Union(g["create"], g["merge"])) {
		t.Fatalf("seçim: ok=%v öğe=%d kapsayan=%v", ok, len(els), union)
	}
	w := startE2EWatchOn(t, watchTarget{rect: union, pid: tg.pid, wid: tg.wid, elems: els})
	waitFor(t, "çerçevede iki işaret", func() bool { var n int; onMainThread(func() { n = watchMarkCount() }); return n == 2 })
	watchStartPressed()
	tg.say(t, "shift")
	time.Sleep(4 * watchTick)
	watchStopPressed()
	f := w.next(t, "Durdur")
	want := union
	want.X += 10
	if f.x.Region == nil || !near(*f.x.Region, want) {
		t.Fatalf("kart kayınca çerçeve kaymadı: bölge %v, beklenen %v", f.x.Region, want)
	}
	w.ended(t)
}

// hoverOn: fareyi öğenin ortasına götürür ve vurgunun o öğe olmasını bekler (pencere yeni açıldıysa erişilebilirlik
// bir an yanıt vermeyebilir).
func hoverOn(t *testing.T, tg e2eTarget, r store.XRayRect) {
	t.Helper()
	x, y := center(r)
	waitFor(t, "vurgu öğede", func() bool {
		var h store.XRayRect
		onMainThread(func() { pickMove(tg.pid, x, y); h, _ = pickHover() })
		return near(h, r)
	})
}
