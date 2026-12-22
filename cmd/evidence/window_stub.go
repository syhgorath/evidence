//go:build !webview

package main

// Varsayılan derleme (CGO'suz): gömülü pencere, menü çubuğu simgesi ve global kısayol yok;
// arayüz varsayılan tarayıcıda açılır. İzin durumu bilinmez (süreç bir .app değildir).

func windowSupported() bool { return false }

func runWindow(url, title string, hooks windowHooks) {}

func screenPermission() string      { return "unknown" }
func requestScreenPermission() bool { return false }
func terminateApp()                 {}
func setStatus(fixed, active int)   {}
