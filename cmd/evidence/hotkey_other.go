//go:build webview && !darwin

package main

import "errors"

func registerHotkey(h hotkeySpec, fn func()) error {
	return errors.New("global kısayol yalnız macOS'ta")
}

func activateApp()                                           {}
func installStatusItem(hotkeyLabel string, onCapture func()) {}
func setStatus(fixed, active int)                            {}
func showWindow()                                            {}
func screenPermission() string                               { return "unknown" }
func requestScreenPermission() bool                          { return false }
func terminateApp()                                          {}
func hideApp()                                               {}
func windowVisible() bool                                    { return true }
func frontmostApp() string                                   { return "" }
func loginItemStatus() string                                { return "unsupported" }
func setLoginItem(on bool) error                             { return errors.New("yalnız macOS") }
func unregisterHotkey()                                      {}
