//go:build webview && darwin

package main

import "C"

//export evidenceHotkeyFired
func evidenceHotkeyFired(slot C.int) {
	// Ana döngüyü bekletmemek için iş ayrı goroutine'de (bölge seçimi saniyeler sürer).
	go fireHotkey(int(slot))
}

//export evidenceMenuWatch
func evidenceMenuWatch() {
	go fireMenuWatch()
}

//export evidenceMenuCapture
func evidenceMenuCapture() {
	go fireMenuCapture()
}

//export evidenceSelectionDone
func evidenceSelectionDone(ok C.int, x, y, w, h C.double) {
	go selectionDone(ok != 0, ok == 2, float64(x), float64(y), float64(w), float64(h))
}

//export evidenceWatchStopPressed
func evidenceWatchStopPressed() { watchStopPressed() }

//export evidenceWatchClicked
func evidenceWatchClicked(x, y C.double) { watchClicked(float64(x), float64(y)) }

//export evidenceMenuWatchGoto
func evidenceMenuWatchGoto() { watchGoto() }

//export evidenceMenuWatchStop
func evidenceMenuWatchStop() { watchStopPressed() }

//export evidenceWatchDetailPressed
func evidenceWatchDetailPressed() { watchDetailPressed() }

//export evidenceWatchStartPressed
func evidenceWatchStartPressed() { watchStartPressed() }
