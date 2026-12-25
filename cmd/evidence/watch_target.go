//go:build webview && darwin

package main

// İzleme hedefi: seçilen öğe/pencere/bölgeden izleyici kurma, hedefin adı (menü ve panel), menüden "ona git".

import (
	"fmt"

	"evidence/internal/store"
	"evidence/internal/watch"
)

func newWatcher(t watchTarget, dispatch func(func())) *watcher {
	w := &watcher{t: t, rect: t.rect, dispatch: dispatch, rec: watch.New(), trusted: accessibilityPermission(false) == "granted"}
	switch {
	case len(t.elems) > 0:
		w.mode = modeElem
	case t.wid != 0 && sameRect(t.rect, t.wid):
		w.mode = modeWindow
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
	case w.mode == modeElem:
		target = w.clickDesc(w.rect.X+w.rect.W/2, w.rect.Y+w.rect.H/2)
	case w.mode == modeWindow && xr != nil && xr.Window != "":
		target = xr.Window
	}
	if app == "" {
		return target
	}
	return app + " › " + target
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
