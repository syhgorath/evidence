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
