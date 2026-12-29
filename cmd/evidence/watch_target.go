//go:build webview && darwin

package main

// İzleme hedefi: seçilen öğe/pencere/bölgeden izleyici kurma, hedefin adı (menü ve panel), menüden "ona git".

import (
	"fmt"
	"time"
	"unsafe"

	"evidence/internal/store"
	"evidence/internal/watch"
)

func newWatcher(t watchTarget, dispatch func(func())) *watcher {
	w := &watcher{t: t, rect: t.rect, dispatch: dispatch, rec: watch.New(), trusted: axReadable(t.pid)}
	switch {
	case len(t.elems) > 0:
		w.mode = modeElem
	case t.wid != 0 && sameRect(t.rect, t.wid):
		w.mode = modeWindow
	}
	if w.mode == modeElem && w.trusted {
		w.ident, w.hasIdent = watch.Anchor[unsafe.Pointer](axTree{t.pid}, t.elems)
	}
	w.title = w.describeTarget()
	return w
}

// describeTarget: "Uygulama › hedef" (öğe: rolü ve yazısı; pencere: başlığı; bölge: boyutu).
func (w *watcher) describeTarget() string {
	app, target := "", fmt.Sprintf("bölge %d×%d", w.rect.W, w.rect.H)
	xr := xrayRegionOf(w.rect, w.t.pid)
	if xr != nil && xr.App != nil {
		app = xr.App.Name
	}
	switch {
	case w.hasIdent:
		target = w.ident.Key
	case w.mode == modeElem:
		w.elemName = w.elemDesc()
		target = w.elemName
	case w.mode == modeWindow && xr != nil && xr.Window != "":
		target = xr.Window
	}
	if app == "" {
		return target
	}
	return app + " › " + target
}

// elemDesc: seçilen (ilk) öğenin rolü ve yazısı; yazısı yoksa ortasındaki öğenin.
func (w *watcher) elemDesc() string {
	if w.trusted {
		if n := (axTree{w.t.pid}).Info(w.t.elem()); n.Text != "" {
			name := []rune(n.Text)
			return watch.DescribeElem(store.XRayElem{Role: n.Role, Title: string(name[:min(len(name), maxElemName)])})
		}
	}
	return w.clickDesc(w.rect.X+w.rect.W/2, w.rect.Y+w.rect.H/2)
}

// maxElemName: öğe adının en çok bu kadar harfi (panel, not ve başlık için).
const maxElemName = 80

// noteTarget: kayda izlenenin adı; öğe sonradan kaybolsa da bulgunun başlığı bundan üretilir (suggestTitle).
func (w *watcher) noteTarget() {
	switch {
	case w.hasIdent:
		w.rec.Note(0, "takip edilen: "+w.ident.Key)
	case w.mode == modeElem && w.elemName != "":
		w.rec.Note(0, "izlenen: "+w.elemName)
	}
}

// watchGoto: menüdeki izleme satırı: izlenen uygulamayı öne getirir, çerçeveyi gösterir (ana iş parçacığında).
func watchGoto() {
	curMu.Lock()
	w := curWatcher
	curMu.Unlock()
	if w != nil {
		watchGotoTarget(w.t.pid, w.t.elem())
	}
}

func sameRect(r store.XRayRect, wid uint32) bool {
	win, ok := windowRect(wid)
	near := func(a, b int) bool { return a-b <= 2 && b-a <= 2 }
	return ok && near(r.X, win.X) && near(r.Y, win.Y) && near(r.W, win.W) && near(r.H, win.H)
}

// refindEvery: kaybolan öğe en çok bu sıklıkla yeniden aranır (pencerenin ağacını gezmek pahalı).
const refindEvery = time.Second

// refind: izlenen öğelerden biri kaybolduysa (arayüz yeniden çizildi, kart başka yere geçti) takip kimliğiyle
// pencerede yeniden arar; bulursa öğeleri değiştirir ve kayda not düşer.
func (w *watcher) refind() bool {
	if !w.hasIdent || time.Since(w.refindAt) < refindEvery {
		return false
	}
	w.refindAt = time.Now()
	win, ok := windowRect(w.t.wid)
	if !ok {
		return false
	}
	tree := axTree{w.t.pid}
	root, ok := tree.window(win)
	if !ok {
		return false
	}
	defer tree.Release(root)
	els, ok := watch.Refind[unsafe.Pointer](tree, root, w.ident)
	if !ok {
		return false
	}
	releaseAll(w.t.elems)
	w.t.elems, w.elemLost, w.marks = els, false, nil
	if w.recording {
		w.rec.Note(time.Since(w.start), w.ident.Key+" yeni yerinde bulundu")
	}
	return true
}
