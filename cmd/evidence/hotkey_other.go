//go:build webview && !darwin

package main

import "errors"

func registerHotkey(h hotkeySpec, fn func()) error {
	return errors.New("global kısayol yalnız macOS'ta")
}

func activateApp() {}
