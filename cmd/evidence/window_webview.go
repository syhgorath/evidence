//go:build webview

package main

// Gömülü pencere: macOS'ta WKWebView yerel arayüz adresini gösterir. Menü çubuğu simgesi kurulur;
// pencereyi kapatmak gizler, ⌘Q ya da menüden "Çık" uygulamadan çıkar (Run döner).
// Derleme: CGO + `-tags webview`. Bağımlılık: github.com/webview/webview_go (MIT), varsayılan derlemeye girmez.

import (
	webview "github.com/webview/webview_go"
)

func windowSupported() bool { return true }

func runWindow(url, title string, hooks windowHooks) {
	w := webview.New(false)
	defer w.Destroy()
	w.SetTitle(title)
	w.SetSize(1240, 800, webview.HintNone)
	installNativeMenu(title) // menü olmadan ⌘C/⌘V/⌘Q çalışmaz

	dispatch := func(f func()) { w.Dispatch(f) }
	// front: ana iş parçacığında uygulamayı öne getirip arayüzde js çalıştırır
	front := func(js string) {
		w.Dispatch(func() {
			activateApp()
			if js != "" {
				w.Eval(js)
			}
		})
	}
	capture := func() {
		if hooks.OnCapture != nil {
			hooks.OnCapture(front)
		}
	}

	watch := func() {
		if hooks.OnWatch != nil {
			hooks.OnWatch(front)
		}
	}
	watchLabel := ""
	if hooks.WatchHotkey != nil && registerWatchHotkey(*hooks.WatchHotkey, watch) == nil {
		watchLabel = hooks.WatchHotkey.Label
	}
	label := ""
	if hooks.Hotkey != nil {
		err := registerHotkey(*hooks.Hotkey, capture)
		if err == nil {
			label = hooks.Hotkey.Label
		}
		if hooks.OnHotkeyResult != nil {
			hooks.OnHotkeyResult(err)
		}
	}
	installStatusItem(label, capture, watchLabel, watch)
	if hooks.OnReady != nil {
		hooks.OnReady(dispatch, capture, front)
	}
	w.Navigate(url)
	w.Run()
}
