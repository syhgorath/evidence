//go:build webview && darwin

package main

// Takip adım 1 (docs/izleme.md "Takip"): Başla düğmesi ve çoklu seçim; hedef uygulama watch_e2e_darwin_test.go'da.

import (
	"fmt"
	"strings"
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
// de kayar (son halin bölgesi düğmelerin yeni yeri). Kartta kimlik yok (takip başlamaz): çerçeve yalnız düğmeleri izler.
func TestWatchE2EMultiElementFollow(t *testing.T) {
	requireAX(t)
	tg := startE2ETarget(t)
	tg.say(t, "title Kart")
	tg.say(t, "status hazır")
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
	var h store.XRayRect
	waitForDiag(t, "vurgu öğede", func() bool {
		onMainThread(func() { pickMove(tg.pid, x, y); h, _ = pickHover() })
		return near(h, r)
	}, func() string {
		return fmt.Sprintf("(vurgu %v, öğe %v; noktada en öndeki pencere %d, hedef %d)", h, r, watchTopAt(x, y), tg.wid)
	})
}

// Takip kimliği: "Merge" seçilince kimlik kartın başlığından çıkar ("PR #387"); arayüz yeniden çizilip kart başka
// yerde yeni öğelerle kurulunca düğme kimlik ve yazısıyla yeniden bulunur (ikinci düğme: yazı okunmazsa ilk düğme
// "Create PR" yanlışlıkla seçilir), çerçeve oraya geçer, kayda not düşülür.
func TestWatchE2EIdentityRefind(t *testing.T) {
	requireAX(t)
	tg := startE2ETarget(t)
	g := tg.where(t)
	hoverOn(t, tg, g["merge"])
	var els []unsafe.Pointer
	var ok bool
	onMainThread(func() { _, ok = pickFinish(); els = takePicked() })
	if !ok || len(els) != 1 {
		t.Fatalf("seçim: %v %d", ok, len(els))
	}
	w := startE2EWatchOn(t, watchTarget{rect: g["merge"], pid: tg.pid, wid: tg.wid, elems: els})
	watchStartPressed()
	time.Sleep(2 * watchTick)
	tg.say(t, "rebuild")
	g2 := tg.where(t)
	if near(g2["merge"], g["merge"]) {
		t.Fatal("test hazırlığı: kart yer değiştirmedi")
	}
	time.Sleep(refindEvery + 4*watchTick)
	var marks []store.XRayRect
	onMainThread(func() { marks = append(marks, lastMarks...) })
	if len(marks) != 1 || !near(marks[0], g2["merge"]) {
		t.Fatalf("izlenen öğe yeni Merge değil: işaretler %v, beklenen %v", marks, g2["merge"])
	}
	watchStopPressed()
	f := w.next(t, "Durdur")
	if f.x.Region == nil || !near(*f.x.Region, g2["card"]) || !contains(*f.x.Region, g2["merge"]) {
		t.Fatalf("yeniden kurulan kartta düğme bulunmadı: bölge %v, beklenen kart %v (Merge %v içinde)", f.x.Region, g2["card"], g2["merge"])
	}
	var notes []string
	for _, e := range f.x.Timeline {
		if e.Kind == store.TLNote {
			notes = append(notes, e.Text)
		}
	}
	joined := strings.Join(notes, " | ")
	if !strings.Contains(joined, "takip edilen: PR #387") || !strings.Contains(joined, "PR #387 yeni yerinde bulundu") {
		t.Fatalf("notlar: %s", joined)
	}
	w.ended(t)
}

// Takip durumu: kartın durum yazısı (ekran) ve sahte gh (GitHub) değiştikçe DURUM satırları yazılır: değişiklik,
// geri dönüş ("⟲ … 2. kez"); birleşti görülünce takip kendiliğinden biter (Durdur'a basılmaz). Kare her örnekte
// değil, yalnız durum değişince alınır (hedefin içi sürekli renk değiştirir). gh yalnız salt okuma çağrılır.
func TestWatchE2EStateTracking(t *testing.T) {
	requireAX(t)
	stateFile, logFile := fakeGH(t, `{"state":"OPEN","statusCheckRollup":[{"status":"IN_PROGRESS"}]}`)
	tg := startE2ETarget(t)
	g := tg.where(t)
	hoverOn(t, tg, g["merge"])
	var els []unsafe.Pointer
	onMainThread(func() { pickFinish(); els = takePicked() })
	w := startE2EWatchOn(t, watchTarget{rect: g["merge"], pid: tg.pid, wid: tg.wid, elems: els})
	watchStartPressed()
	step := func(screen, gh string) {
		tg.say(t, "status "+screen)
		if gh != "" {
			writeGHState(t, stateFile, gh)
		}
		time.Sleep(screenEvery + 4*watchTick)
	}
	time.Sleep(screenEvery)
	step("CI sürüyor", "")
	step("CI başarısız", `{"state":"OPEN","statusCheckRollup":[{"status":"COMPLETED","conclusion":"FAILURE"}]}`)
	step("CI sürüyor", `{"state":"OPEN","statusCheckRollup":[{"status":"IN_PROGRESS"}]}`)
	step("birleştirildi", `{"state":"MERGED"}`)
	var f e2eOut
	select { // birleşti görülünce bir iki örnek aralığında biter; 30 sn'lik genel sınırı beklemeye gerek yok
	case f = <-w.outs:
	case <-time.After(10 * time.Second):
		t.Fatalf("takip birleşti'de kendiliğinden bitmedi\n%s", watcherStacks())
	}
	w.ended(t)
	var states []string
	for _, e := range f.x.Timeline {
		if e.Kind == store.TLState {
			states = append(states, e.Text)
		}
	}
	j := strings.Join(states, "\n")
	t.Logf("DURUM satırları:\n%s", j)
	for _, want := range []string{"ekran: açık", "ekran: açık → CI sürüyor", "ekran: CI sürüyor → CI düştü",
		"⟲ ekran: CI düştü → CI sürüyor, 2. kez", "GitHub: CI sürüyor", "→ birleşti"} {
		if !strings.Contains(j, want) {
			t.Errorf("DURUM satırı yok: %q\nsatırlar:\n%s", want, j)
		}
	}
	if !strings.Contains(j, "GitHub:") || !strings.Contains(j, "GitHub: CI sürüyor → CI düştü") {
		t.Errorf("GitHub durumları yazılmadı:\n%s", j)
	}
	var notes []string
	for _, e := range f.x.Timeline {
		if e.Kind == store.TLNote {
			notes = append(notes, e.Text)
		}
	}
	if !strings.Contains(strings.Join(notes, "|"), "takip bitti: birleşti") {
		t.Errorf("bitiş notu yok: %v", notes)
	}
	frames, shotStates := countKind(f.x, store.TLFrame), 0
	for _, e := range f.x.Timeline {
		if e.Kind == store.TLState && e.Shot > 0 {
			shotStates++
		}
	}
	t.Logf("KARE satırı: %d, görsel: %d, görselli DURUM: %d", frames, f.shots, shotStates)
	if frames > 6 {
		t.Errorf("takipte her örnekte kare alınmış: %d KARE satırı", frames)
	}
	if shotStates < 5 || f.shots < 4 {
		t.Errorf("durum değişikliklerinin görüntüsü yok: %d görselli DURUM, %d görsel", shotStates, f.shots)
	}
	ghReadOnlyLog(t, logFile)
}
