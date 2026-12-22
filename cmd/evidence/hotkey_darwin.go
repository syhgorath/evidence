//go:build webview && darwin

package main

// Global kısayol: Carbon RegisterEventHotKey. Erişilebilirlik izni gerektirmez; olay uygulamanın ana
// döngüsünde (webview'in Run'ı) gelir. //export'lu geri çağırma hotkey_export_darwin.go'dadır
// (cgo: //export olan dosyanın önsözünde tanım bulunamaz).

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Carbon
#import <Carbon/Carbon.h>

extern void evidenceHotkeyFired(void);

static OSStatus evidenceHotkeyHandler(EventHandlerCallRef next, EventRef ev, void *ud) {
	evidenceHotkeyFired();
	return noErr;
}

static EventHotKeyRef evidenceHotkeyRef = NULL;

static void evidenceUnregisterHotkey(void) {
	if (evidenceHotkeyRef != NULL) {
		UnregisterEventHotKey(evidenceHotkeyRef);
		evidenceHotkeyRef = NULL;
	}
}

static int evidenceRegisterHotkey(UInt32 keyCode, UInt32 mods) {
	static int installed = 0;
	if (!installed) {
		EventTypeSpec spec = { kEventClassKeyboard, kEventHotKeyPressed };
		OSStatus st = InstallApplicationEventHandler(&evidenceHotkeyHandler, 1, &spec, NULL, NULL);
		if (st != noErr) return (int)st;
		installed = 1;
	}
	if (evidenceHotkeyRef != NULL) {
		UnregisterEventHotKey(evidenceHotkeyRef);
		evidenceHotkeyRef = NULL;
	}
	EventHotKeyID hid = { 'evid', 1 };
	return (int)RegisterEventHotKey(keyCode, mods, hid, GetApplicationEventTarget(), 0, &evidenceHotkeyRef);
}

*/
import "C"

import (
	"fmt"
	"sync"
)

var (
	hotkeyMu sync.Mutex
	hotkeyFn func()
)

// registerHotkey: ana iş parçacığında (webview.New sonrası, Run öncesi) çağrılır.
func registerHotkey(h hotkeySpec, fn func()) error {
	hotkeyMu.Lock()
	hotkeyFn = fn
	hotkeyMu.Unlock()
	if st := C.evidenceRegisterHotkey(C.UInt32(h.KeyCode), C.UInt32(h.Mods)); st != 0 {
		if st == -9878 { // eventHotKeyExistsErr
			return fmt.Errorf("%s başka bir uygulama tarafından kullanılıyor", h.Label)
		}
		return fmt.Errorf("%s kaydedilemedi (Carbon hata %d)", h.Label, int(st))
	}
	return nil
}

func fireHotkey() {
	hotkeyMu.Lock()
	fn := hotkeyFn
	hotkeyMu.Unlock()
	if fn != nil {
		fn()
	}
}

// unregisterHotkey: kısayolu kaldırır (ayarlarda "kapalı"). Ana iş parçacığında.
func unregisterHotkey() { C.evidenceUnregisterHotkey() }

// activateApp: ana iş parçacığında çağrılmalı (webview Dispatch içinden).
// Pencere gizliyse (Dock'tan kalkmışsa) geri getirir.
func activateApp() { showWindow() }
