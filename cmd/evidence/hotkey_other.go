//go:build webview && !darwin

package main

import (
	"errors"

	"evidence/internal/store"
)

func registerHotkey(h hotkeySpec, fn func()) error {
	return errors.New("global kısayol yalnız macOS'ta")
}

func activateApp()                                                                              {}
func installStatusItem(hotkeyLabel string, onCapture func(), watchLabel string, onWatch func()) {}
func registerWatchHotkey(h hotkeySpec, fn func()) error {
	return errors.New("global kısayol yalnız macOS'ta")
}
func setStatus(fixed, active int)   {}
func showWindow()                   {}
func screenPermission() string      { return "unknown" }
func requestScreenPermission() bool { return false }
func terminateApp()                 {}
func hideApp()                      {}
func windowVisible() bool           { return true }
func windowOnScreen() bool          { return true }
func frontmostApp() string          { return "" }
func loginItemStatus() string       { return "unsupported" }
func setLoginItem(on bool) error    { return errors.New("yalnız macOS") }
func pickFolder() pickedFolder      { return pickedFolder{} }
func unregisterHotkey()             {}

func selectRegion(dispatch func(func())) (store.XRayRect, error) {
	return store.XRayRect{}, errors.New("bölge seçimi yalnız macOS'ta")
}
func restoreWindows()                            {}
func xrayRegion(r store.XRayRect) *store.XRay    { return nil }
func accessibilityPermission(prompt bool) string { return "unknown" }

var errSelectionCancelled = errors.New("seçim iptal edildi")
