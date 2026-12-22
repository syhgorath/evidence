//go:build webview && darwin

package main

import "C"

//export evidenceHotkeyFired
func evidenceHotkeyFired() {
	// Ana döngüyü bekletmemek için iş ayrı goroutine'de (bölge seçimi saniyeler sürer).
	go fireHotkey()
}

//export evidenceMenuCapture
func evidenceMenuCapture() {
	go fireMenuCapture()
}

//export evidenceSelectionDone
func evidenceSelectionDone(ok C.int, x, y, w, h C.double) {
	go selectionDone(ok == 1, float64(x), float64(y), float64(w), float64(h))
}
