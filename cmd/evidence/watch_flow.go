//go:build webview && darwin

package main

// İzleme modu ("MR", docs/izleme.md): kısayol/menü → öğe ya da bölge seçimi → silik çerçeve "hazır" bekler →
// çerçevenin içindeki ilk tıklamayla kayıt başlar → Durdur → özet (yeni bulgu formu, kareler ve zaman çizgisi).
// Örnekler watchTick aralığıyla alınır; karşılaştırma ve olaylar internal/watch'ta.

import (
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"evidence/internal/capture"
	"evidence/internal/store"
	"evidence/internal/watch"
	"evidence/internal/web"
)

const (
	watchTick  = 300 * time.Millisecond
	watchMax   = 5 * time.Minute
	watchShots = 10 // bulgunun görsel sınırı
)

type watchMode int

const (
	modeRegion watchMode = iota // ekranda sabit dikdörtgen
	modeWindow                  // pencere (taşınırsa çerçeve de taşınır)
	modeElem                    // arayüz öğesi
)

var watchActive atomic.Bool

var errWindowGone = errors.New("izlenen pencere yok")

type watcher struct {
	t         watchTarget
	mode      watchMode
	rect      store.XRayRect
	trusted   bool
	dispatch  func(func())
	rec       *watch.Recorder
	recording bool
	start     time.Time
	armed     *watch.Sample // hazır beklerken son örnek: tıklamadan önceki durum
	elemLost  bool
}

// watchFlow: tek izleme; ikinci kez çağrılırsa bildirim gösterir.
func watchFlow(srv *web.Server, front func(js string), dispatch func(func())) {
	if screenPermission() == "denied" {
		front("window.evidenceNeedPermission && evidenceNeedPermission()")
		return
	}
	if dispatch == nil || !watchActive.CompareAndSwap(false, true) {
		front("window.evidenceToast && evidenceToast(" + jsString("Bir izleme zaten sürüyor") + ", true)")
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
	defer releaseElem(t.elem)
	w := newWatcher(t, dispatch)
	w.run()
	if !w.recording || w.rec.Empty() {
		giveBack()
		return
	}
	shots, x := w.result()
	id := srv.AddPendingShots(shots, x)
	front(quickCaptureJS(id, map[string]any{"app": app, "returnAfter": !visible, "watch": true}))
}

func newWatcher(t watchTarget, dispatch func(func())) *watcher {
	w := &watcher{t: t, rect: t.rect, dispatch: dispatch, rec: watch.New(), trusted: accessibilityPermission(false) == "granted"}
	switch {
	case t.elem != nil:
		w.mode = modeElem
	case t.wid != 0 && sameRect(t.rect, t.wid):
		w.mode = modeWindow
	}
	return w
}

func sameRect(r store.XRayRect, wid uint32) bool {
	win, ok := windowRect(wid)
	near := func(a, b int) bool { return a-b <= 2 && b-a <= 2 }
	return ok && near(r.X, win.X) && near(r.Y, win.Y) && near(r.W, win.W) && near(r.H, win.H)
}

// run: Durdur'a, süre sınırına ya da pencere kaybolana kadar örnek alır.
func (w *watcher) run() {
	stop := make(chan struct{}, 1)
	clicks := make(chan [2]float64, 32)
	setWatchChannels(stop, clicks)
	defer setWatchChannels(nil, nil)
	w.dispatch(func() {
		watchShow(w.rect)
		watchSetState(false, "● Hazır — işlemi başlatın")
		watchStartMonitor()
	})
	defer w.dispatch(func() { watchStopMonitor(); watchHide() })
	tick := time.NewTicker(watchTick)
	defer tick.Stop()
	for {
		select {
		case <-stop:
			return
		case c := <-clicks:
			w.onClick(c)
		case <-tick.C:
			if !w.onTick() {
				return
			}
		}
	}
}

func (w *watcher) onTick() bool {
	w.follow()
	s := w.sample()
	if !w.recording {
		w.armed = &s
		return true
	}
	if time.Since(w.start) > watchMax {
		w.rec.Note(time.Since(w.start), "5 dakika doldu; kayıt kendiliğinden durdu")
		return false
	}
	w.add(s)
	el := time.Since(w.start)
	label := fmt.Sprintf("● Kaydediliyor %d:%02d", int(el.Minutes()), int(el.Seconds())%60)
	w.dispatch(func() { watchSetState(true, label) })
	return true
}

// onClick: çerçeve içindeki tıklama; ilki kaydı başlatır (hazır beklerkenki son örnek "önce" karesi olur).
func (w *watcher) onClick(c [2]float64) {
	x, y := int(c[0]), int(c[1])
	r := w.rect
	if x < r.X || y < r.Y || x >= r.X+r.W || y >= r.Y+r.H {
		return
	}
	if !w.recording {
		w.recording, w.start = true, time.Now()
		if w.armed != nil && len(w.armed.PNG) > 0 {
			before := *w.armed
			before.At = 0
			w.add(before)
		}
		w.dispatch(func() { watchSetState(true, "● Kaydediliyor 0:00") })
	}
	w.rec.Click(time.Since(w.start), w.clickDesc(x, y))
	w.add(w.sample())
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

// follow: öğe ya da pencere taşındıysa çerçeveyi de taşır.
func (w *watcher) follow() {
	var r store.XRayRect
	var ok bool
	switch w.mode {
	case modeElem:
		if r, ok = elemRect(w.t.elem); !ok && !w.elemLost {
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
func (w *watcher) grab() ([]byte, watch.Sig, error) {
	if w.mode == modeRegion || w.t.wid == 0 {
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
