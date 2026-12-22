//go:build !webview

package main

// Varsayılan derleme (CGO'suz): gömülü pencere ve global kısayol yok, arayüz varsayılan tarayıcıda açılır.

func windowSupported() bool { return false }

func runWindow(url, title string, hooks windowHooks) {}
