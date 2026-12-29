//go:build !webview

package main

import (
	"errors"

	"evidence/internal/store"
	"evidence/internal/web"
)

// Varsayılan derleme (CGO'suz): gömülü pencere, menü çubuğu simgesi ve global kısayol yok;
// arayüz varsayılan tarayıcıda açılır. İzin durumu bilinmez (süreç bir .app değildir).

func windowSupported() bool { return false }

func runWindow(url, title string, hooks windowHooks) {}

func screenPermission() string                     { return "unknown" }
func requestScreenPermission() bool                { return false }
func terminateApp()                                {}
func setStatus(fixed, active int)                  {}
func hideApp()                                     {}
func windowVisible() bool                          { return true }
func windowOnScreen() bool                         { return true }
func frontmostApp() string                         { return "" }
func loginItemStatus() string                      { return "unsupported" }
func setLoginItem(on bool) error                   { return errors.New("yalnız Evidence.app içinde") }
func unregisterHotkey()                            {}
func registerHotkey(h hotkeySpec, fn func()) error { return errors.New("yalnız Evidence.app içinde") }

func selectRegion(dispatch func(func())) (regionPick, error) {
	return regionPick{}, errors.New("bölge seçimi yalnız Evidence.app içinde")
}
func restoreWindows()                                    {}
func xrayRegionOf(r store.XRayRect, pid int) *store.XRay { return nil }
func windowCovered(wid uint32) bool                      { return false }
func accessibilityPermission(prompt bool) string         { return "unknown" }

var errSelectionCancelled = errors.New("seçim iptal edildi")

func watchFlow(srv *web.Server, front func(js string), dispatch func(func())) {}
func pickFolder() pickedFolder                                                { return pickedFolder{} }
func watchFinishQuiet()                                                       {}
