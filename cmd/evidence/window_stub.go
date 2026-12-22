//go:build !webview

package main

// Varsayılan derleme (CGO'suz): gömülü pencere yok, arayüz varsayılan tarayıcıda açılır.

func windowSupported() bool { return false }

func runWindow(url, title string) {}
