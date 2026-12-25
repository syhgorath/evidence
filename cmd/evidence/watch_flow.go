//go:build webview && darwin

package main

// İzleme modu ("MR", docs/izleme.md): kısayol/menü → öğe ya da bölge seçimi → silik çerçeve "hazır" bekler →
// çerçevenin içindeki ilk tıklamayla kayıt başlar → Durdur → özet (yeni bulgu formu, kareler ve zaman çizgisi).
// Örnekler watchTick aralığıyla alınır; karşılaştırma ve olaylar internal/watch'ta.

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"evidence/internal/capture"
	"evidence/internal/store"
	"evidence/internal/watch"
	"evidence/internal/web"
)

const (
	watchTick     = 300 * time.Millisecond
	watchMax      = 5 * time.Minute  // kayıt en çok bu kadar sürer
	watchArmedMax = 10 * time.Minute // "hazır" bu kadar beklerse izleme kendiliğinden kapanır
	watchShots    = 10               // bulgunun görsel sınırı
)

type watchMode int

const (
	modeRegion watchMode = iota // ekranda sabit dikdörtgen
	modeWindow                  // pencere (taşınırsa çerçeve de taşınır)
	modeElem                    // arayüz öğesi
)

var (
	watchActive atomic.Bool
	curMu       sync.Mutex
	curWatcher  *watcher // menüdeki "ona git" için
)

var (
	errWindowGone = errors.New("izlenen pencere yok")
	errOtherSpace = errors.New("kullanıcı başka masaüstünde")
)

type watcher struct {
	t         watchTarget
	mode      watchMode
	rect      store.XRayRect
	trusted   bool
	dispatch  func(func())
	rec       *watch.Recorder
	recording bool
	start     time.Time
	armedAt   time.Time
	armed     *watch.Sample // hazır beklerken son örnek: tıklamadan önceki durum
	elemLost  bool
	ident     watch.Ident // takip kimliği (seçilen öğelerden; "PR #387"); hasIdent yoksa boş
	hasIdent  bool
	refindAt  time.Time           // son yeniden arama
	states    *watch.StateTracker // takip durumu (track_darwin.go); kimlik yoksa nil
	gh        *ghPoller           // GitHub durumu okuyucusu; kartta PR adresi yoksa nil
	ghFailed  bool
	screenAt  time.Time                           // kartın durum yazısının son okunuşu
	marks     []store.XRayRect                    // çoklu seçimde çerçevede işaretli öğe yerleri
	quiet     bool                                // Detay formunda Tamam: bulgu kaydedildi, form açılmaz
	onDetail  func(shots [][]byte, x *store.XRay) // Detay: o ana kadarki hali forma gönderir
	title     string                              // menü ve panelde: "Google Chrome › Button "Merge""
	probe     *procProbe                          // süreç, bağlantı ve günlük gözlemcisi (probe_flow.go); nil olabilir
}

// watchFlow: tek izleme. İzleme sürerken yeniden çağrılırsa (⌃⌥R'ye ikinci basış) seçim ekranındaysa vazgeçer,
// izleme sürüyorsa durdurur.
func watchFlow(srv *web.Server, front func(js string), dispatch func(func())) {
	if screenPermission() == "denied" {
		front("window.evidenceNeedPermission && evidenceNeedPermission()")
		return
	}
	if dispatch == nil {
		return
	}
	if !watchActive.CompareAndSwap(false, true) {
		if selectionActive() {
			dispatch(cancelSelection)
		} else {
			watchStopPressed()
		}
		return
	}
	defer watchActive.Store(false)
	app := onMain(dispatch, frontmostApp)
	visible := onMain(dispatch, windowVisible)
	giveBack := func() {
		if visible {
			dispatch(restoreWindows)
		} else {
			dispatch(hideApp)
		}
	}
	t, err := selectWatchTarget(dispatch)
	if err != nil {
		giveBack()
		return
	}
	runWatch(t, dispatch, func(shots [][]byte, x *store.XRay, live bool) {
		id := srv.AddPendingShots(shots, x)
		opts := map[string]any{"app": app, "returnAfter": !visible, "watch": true}
		if live {
			opts["live"] = true
		}
		front(quickCaptureJS(id, opts))
	}, giveBack)
}

// watchOutput: izlemenin sonucu forma gider; live: Detay'dan (izleme sürüyor).
type watchOutput func(shots [][]byte, x *store.XRay, live bool)

// runWatch: seçilmiş hedefi izler ve sonucu out'a verir (hedefin öğeleri runWatch'ındır, sonunda bırakılır): Detay'da o ana kadarkini (live), Durdur'da son hali.
// Detay formunda Kaydet'le bittiyse ya da kayıt hiç başlamadıysa form açılmaz (boşsa giveBack). Uçtan uca
// test (watch_e2e_darwin_test.go) seçimden sonrasını bununla sürer.
func runWatch(t watchTarget, dispatch func(func()), out watchOutput, giveBack func()) {
	w := newWatcher(t, dispatch)
	defer func() { releaseAll(w.t.elems) }() // öğeler izleyicinindir (yeniden bulmada değişir)
	w.onDetail = func(shots [][]byte, x *store.XRay) { out(shots, x, true) }
	w.run()
	if w.quiet {
		return // Detay formunda kaydedildi; formu arayüz kapattı
	}
	if !w.recording || w.rec.Empty() {
		giveBack()
		return
	}
	shots, x := w.result()
	out(shots, x, false)
}

// run: Durdur'a, süre sınırına ya da pencere kaybolana kadar örnek alır.
func (w *watcher) run() {
	sig := &watchSignals{stop: make(chan struct{}, 1), detail: make(chan struct{}, 1), finish: make(chan struct{}, 1), start: make(chan struct{}, 1),
		clicks: make(chan [2]float64, 32)}
	setWatchSignals(sig)
	curMu.Lock()
	curWatcher = w
	curMu.Unlock()
	defer func() {
		setWatchSignals(nil)
		curMu.Lock()
		curWatcher = nil
		curMu.Unlock()
	}()
	w.armedAt = time.Now()
	w.probe = startProbe(probeTarget(w.t.pid, xrayRegionOf(w.rect, w.t.pid)))
	defer w.probe.stop()
	defer func() { w.gh.stop() }() // okuyucu kayıt başlarken kurulur
	r, wid := w.rect, w.t.wid
	w.dispatch(func() {
		watchSetAnchor(wid) // önüne başka pencere gelince çerçeve gizlenir
		watchShow(r)
		watchStartMonitor()
	})
	w.showState()
	defer w.dispatch(func() { watchStopMonitor(); watchHide(); setWatchMenu("") })
	tick := time.NewTicker(watchTick)
	defer tick.Stop()
	for {
		select {
		case <-sig.stop:
			return
		case <-sig.finish:
			w.quiet = true
			return
		case <-sig.detail:
			if w.recording && !w.rec.Empty() && w.onDetail != nil {
				w.onDetail(w.result())
			}
		case <-sig.start:
			w.begin()
		case c := <-sig.clicks:
			w.onClick(c)
		case e := <-w.probe.ch():
			w.onProbe(e)
		case r := <-w.gh.ch():
			w.onGH(r)
		case <-tick.C:
			if !w.onTick() {
				return
			}
		}
	}
}

func (w *watcher) onTick() bool {
	w.follow()
	r := w.rect
	w.dispatch(func() { watchRaise(r) }) // önüne başka pencere (Evidence dahil) geldiyse çerçeve gizlenir
	s := w.sample()
	if !w.recording {
		w.armed = &s
		return time.Since(w.armedAt) < watchArmedMax
	}
	if time.Since(w.start) > watchMax {
		w.rec.Note(time.Since(w.start), "5 dakika doldu; kayıt kendiliğinden durdu")
		return false
	}
	w.add(s)
	w.trackTick()
	w.showState()
	return true
}

// showState: panel ve menü çubuğu satırı. Metin döngünün goroutine'inde hazırlanır, ana iş parçacığına yalnız
// sonuç geçer (kayıt durumu orada okunmaz).
func (w *watcher) showState() {
	rec, state, short := w.recording, "● Hazır — Başla ya da içine tıklayın", "Hazır"
	if rec {
		el := time.Since(w.start)
		clock := fmt.Sprintf("%d:%02d", int(el.Minutes()), int(el.Seconds())%60)
		state, short = "● Kaydediliyor "+clock, "● "+clock
	}
	// menü satırı dar: kısa durum önde, hedef sonda (uzunsa hedef kesilir, süre görünür kalır)
	panel, menu := state+" · "+w.title, short+"  "+w.title
	w.dispatch(func() {
		watchSetState(rec, panel)
		setWatchMenu(menu)
	})
}

// onClick: çerçeve içindeki tıklama; ilki kaydı başlatır (hazır beklerkenki son örnek "önce" karesi olur).
func (w *watcher) onClick(c [2]float64) {
	x, y := int(c[0]), int(c[1])
	r := w.rect
	if x < r.X || y < r.Y || x >= r.X+r.W || y >= r.Y+r.H {
		return
	}
	w.begin()
	w.rec.Click(time.Since(w.start), w.clickDesc(x, y))
	w.add(w.sample())
}

// begin: kaydı başlatır (Başla ya da çerçevenin içindeki ilk tıklama); hazır beklerkenki son örnek "önce" karesi.
func (w *watcher) begin() {
	if w.recording {
		return
	}
	w.recording, w.start = true, time.Now()
	w.probeStart()
	if w.hasIdent {
		w.rec.Note(0, "takip edilen: "+w.ident.Key)
	}
	w.trackStart()
	if w.armed != nil && len(w.armed.PNG) > 0 {
		before := *w.armed
		before.At = 0
		w.add(before)
	}
	w.showState()
}

func (w *watcher) clickDesc(x, y int) string {
	if !w.trusted {
		return "tıklama"
	}
	if xr := xrayRegionOf(store.XRayRect{X: x, Y: y, W: 1, H: 1}, w.t.pid); xr != nil && len(xr.Elements) > 0 {
		return watch.DescribeElem(xr.Elements[0])
	}
	return "tıklama"
}

func (w *watcher) add(s watch.Sample) {
	if idx := w.rec.Add(s); idx >= 0 && len(s.PNG) > 0 {
		w.rec.Text(idx, ocrLines(s.PNG))
	}
}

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
	if len(w.t.elems) < 2 {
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
