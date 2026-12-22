//go:build webview

package main

// Gömülü pencere: macOS'ta WKWebView yerel arayüz adresini gösterir; pencere kapanınca runWindow döner.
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
	if hooks.Hotkey != nil && hooks.OnHotkey != nil {
		// front: ana iş parçacığında uygulamayı öne getirip arayüzde js çalıştırır
		front := func(js string) {
			w.Dispatch(func() {
				activateApp()
				if js != "" {
					w.Eval(js)
				}
			})
		}
		err := registerHotkey(*hooks.Hotkey, func() { hooks.OnHotkey(front) })
		if hooks.OnHotkeyResult != nil {
			hooks.OnHotkeyResult(err)
		}
	}
	w.Navigate(url)
	w.Run()
}
