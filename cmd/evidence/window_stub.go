//go:build !webview

package main

import "errors"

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
func frontmostApp() string                         { return "" }
func loginItemStatus() string                      { return "unsupported" }
func setLoginItem(on bool) error                   { return errors.New("yalnız Evidence.app içinde") }
func unregisterHotkey()                            {}
func registerHotkey(h hotkeySpec, fn func()) error { return errors.New("yalnız Evidence.app içinde") }
