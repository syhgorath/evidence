//go:build webview

package main

// Gömülü pencere: macOS'ta WKWebView yerel arayüz adresini gösterir; pencere kapanınca runWindow döner.
// Derleme: CGO + `-tags webview`. Bağımlılık: github.com/webview/webview_go (MIT), varsayılan derlemeye girmez.

import (
	webview "github.com/webview/webview_go"
)

func windowSupported() bool { return true }

func runWindow(url, title string) {
	w := webview.New(false)
	defer w.Destroy()
	w.SetTitle(title)
	w.SetSize(1240, 800, webview.HintNone)
	installNativeMenu(title) // menü olmadan ⌘C/⌘V/⌘Q çalışmaz
	w.Navigate(url)
	w.Run()
}
