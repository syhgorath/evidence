package main

// Pencereli uygulamanın ayarları: kısayolu canlı değiştirme, oturum açılışında başlatma, pencereyi gizleme.
// Yerel (Cocoa/Carbon) çağrılar ana iş parçacığında yapılır (dispatch).

import (
	"errors"
	"sync"

	"evidence/internal/store"
	"evidence/internal/web"
)

// onMain: f'yi ana iş parçacığında çalıştırıp sonucunu bekler.
func onMain[T any](dispatch func(func()), f func() T) T {
	ch := make(chan T, 1)
	dispatch(func() { ch <- f() })
	return <-ch
}

// hotkeyState: geçerli kısayol (ayarlar ekranı ve yeniden kayıt için).
type hotkeyState struct {
	mu    sync.Mutex
	spec  string // "ctrl+alt+e"; kapalıysa "off"
	label string
	err   string
}

func (h *hotkeyState) set(spec, label, errMsg string) {
	h.mu.Lock()
	h.spec, h.label, h.err = spec, label, errMsg
	h.mu.Unlock()
}

func (h *hotkeyState) get() (string, string, string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.spec, h.label, h.err
}

// wireSettings: arayüz sunucusuna ayar kancalarını bağlar.
func wireSettings(srv *web.Server, st *store.Store, hk *hotkeyState, dispatch func(func()), capture func()) {
	srv.GetSettings = func() web.Settings {
		spec, label, errMsg := hk.get()
		return web.Settings{
			Supported: true, Hotkey: spec, HotkeyLabel: label, HotkeyError: errMsg,
			HotkeyFromEnv: hotkeyFromEnv(),
			LoginItem:     onMain(dispatch, loginItemStatus),
		}
	}
	srv.SaveHotkey = func(spec string) (string, error) {
		return applyHotkey(srv, st, hk, dispatch, capture, spec)
	}
	srv.SetLoginItem = func(on bool) error {
		return onMain(dispatch, func() error { return setLoginItem(on) })
	}
	srv.HideWindow = func() { dispatch(hideApp) }
}

// applyHotkey: yeni kısayolu doğrular, ana iş parçacığında kaydeder; başarılıysa config.json'a yazar.
// Kayıt başarısızsa eski kısayol geri yüklenir.
func applyHotkey(srv *web.Server, st *store.Store, hk *hotkeyState, dispatch func(func()), capture func(), spec string) (string, error) {
	newSpec, err := parseHotkey(spec)
	off := errors.Is(err, errHotkeyOff)
	if err != nil && !off {
		return "", err
	}
	oldSpec, _, _ := hk.get()
	if off {
		onMain(dispatch, func() error { unregisterHotkey(); return nil })
	} else if err := onMain(dispatch, func() error { return registerHotkey(newSpec, capture) }); err != nil {
		if old, perr := parseHotkey(oldSpec); perr == nil {
			onMain(dispatch, func() error { return registerHotkey(old, capture) })
		}
		return "", err
	}
	if err := saveHotkeySetting(st.Root, spec); err != nil {
		return "", err
	}
	label := newSpec.Label
	if off {
		spec, label = "off", ""
	}
	hk.set(spec, label, "")
	srv.SetHotkey(label, "")
	return label, nil
}
