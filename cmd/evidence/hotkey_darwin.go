//go:build webview && darwin

package main

// Global kısayol: Carbon RegisterEventHotKey. Erişilebilirlik izni gerektirmez; olay uygulamanın ana
// döngüsünde (webview'in Run'ı) gelir. //export'lu geri çağırma hotkey_export_darwin.go'dadır
// (cgo: //export olan dosyanın önsözünde tanım bulunamaz).

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Carbon
#import <Carbon/Carbon.h>

extern void evidenceHotkeyFired(int slot);

// İki kısayol yuvası: 0 = bulgu yakala (⌃⌥E), 1 = izle (⌃⌥R). Olay hangi yuvanın kimliğiyle geldiyse o çağrılır.
static EventHotKeyRef evidenceHotkeyRefs[2] = {NULL, NULL};

static OSStatus evidenceHotkeyHandler(EventHandlerCallRef next, EventRef ev, void *ud) {
	EventHotKeyID hid;
	if (GetEventParameter(ev, kEventParamDirectObject, typeEventHotKeyID, NULL, sizeof(hid), NULL, &hid) != noErr) return noErr;
	if (hid.signature == 'evid' && hid.id >= 1 && hid.id <= 2) evidenceHotkeyFired((int)hid.id - 1);
	return noErr;
}

static void evidenceUnregisterHotkey(int slot) {
	if (evidenceHotkeyRefs[slot] != NULL) {
		UnregisterEventHotKey(evidenceHotkeyRefs[slot]);
		evidenceHotkeyRefs[slot] = NULL;
	}
}

static int evidenceRegisterHotkey(UInt32 keyCode, UInt32 mods, int slot) {
	static int installed = 0;
	if (!installed) {
		EventTypeSpec spec = { kEventClassKeyboard, kEventHotKeyPressed };
		OSStatus st = InstallApplicationEventHandler(&evidenceHotkeyHandler, 1, &spec, NULL, NULL);
		if (st != noErr) return (int)st;
		installed = 1;
	}
	evidenceUnregisterHotkey(slot);
	EventHotKeyID hid = { 'evid', (UInt32)slot + 1 };
	return (int)RegisterEventHotKey(keyCode, mods, hid, GetApplicationEventTarget(), 0, &evidenceHotkeyRefs[slot]);
}

*/
import "C"

import (
	"fmt"
	"sync"
)

var (
	hotkeyMu  sync.Mutex
	hotkeyFns [2]func()
)

// Kısayol yuvaları.
const (
	slotCapture = 0
	slotWatch   = 1
)

// registerHotkey: bulgu yakalama kısayolu; ana iş parçacığında (webview.New sonrası, Run öncesi) çağrılır.
func registerHotkey(h hotkeySpec, fn func()) error { return registerSlot(slotCapture, h, fn) }

// registerWatchHotkey: izleme kısayolu.
func registerWatchHotkey(h hotkeySpec, fn func()) error { return registerSlot(slotWatch, h, fn) }

func registerSlot(slot int, h hotkeySpec, fn func()) error {
	hotkeyMu.Lock()
	hotkeyFns[slot] = fn
	hotkeyMu.Unlock()
	if st := C.evidenceRegisterHotkey(C.UInt32(h.KeyCode), C.UInt32(h.Mods), C.int(slot)); st != 0 {
		if st == -9878 { // eventHotKeyExistsErr
			return fmt.Errorf("%s başka bir uygulama tarafından kullanılıyor", h.Label)
		}
		return fmt.Errorf("%s kaydedilemedi (Carbon hata %d)", h.Label, int(st))
	}
	return nil
}

func fireHotkey(slot int) {
	hotkeyMu.Lock()
	fn := hotkeyFns[slot]
	hotkeyMu.Unlock()
	if fn != nil {
		fn()
	}
}

// unregisterHotkey: bulgu yakalama kısayolunu kaldırır (ayarlarda "kapalı"). Ana iş parçacığında.
func unregisterHotkey() { C.evidenceUnregisterHotkey(slotCapture) }

// activateApp: ana iş parçacığında çağrılmalı (webview Dispatch içinden).
// Pencere gizliyse (Dock'tan kalkmışsa) geri getirir.
func activateApp() { showWindow() }
