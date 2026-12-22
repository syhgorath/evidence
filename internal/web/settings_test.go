package web

import (
	"bytes"
	"errors"
	"net/http"
	"testing"
)

func TestSettingsEndpoints(t *testing.T) {
	e := setup(t)
	// tarayıcı modu: salt okunur, değişiklik 501
	r, b := e.do(t, "GET", "/api/settings", nil, "")
	if r.StatusCode != 200 || !bytes.Contains(b, []byte(`"supported":false`)) || !bytes.Contains(b, []byte(`"login_item":"unsupported"`)) {
		t.Fatalf("kancasız: %s", b)
	}
	for _, p := range []string{"/api/settings/hotkey", "/api/settings/login-item"} {
		if r, _ = e.do(t, "POST", p, []byte(`{}`), "application/json"); r.StatusCode != http.StatusNotImplemented {
			t.Fatalf("%s kancasız: %d", p, r.StatusCode)
		}
	}
	if r, _ = e.do(t, "POST", "/api/window/hide", nil, ""); r.StatusCode != http.StatusNoContent {
		t.Fatalf("hide kancasız: %d", r.StatusCode)
	}

	var saved string
	login, hidden := "disabled", 0
	e.srv.GetSettings = func() Settings {
		return Settings{Supported: true, Hotkey: saved, HotkeyLabel: "⌃⌥E", LoginItem: login}
	}
	e.srv.SaveHotkey = func(spec string) (string, error) {
		if spec == "bozuk" {
			return "", errors.New("bilinmeyen tuş")
		}
		saved = spec
		return "⇧⌘E", nil
	}
	e.srv.SetLoginItem = func(on bool) error {
		if on {
			login = "enabled"
		}
		return nil
	}
	e.srv.HideWindow = func() { hidden++ }

	if r, b = e.do(t, "POST", "/api/settings/hotkey", []byte(`{"hotkey":"shift+cmd+e"}`), "application/json"); r.StatusCode != 200 || saved != "shift+cmd+e" || !bytes.Contains(b, []byte("⇧⌘E")) {
		t.Fatalf("kısayol: %d %s", r.StatusCode, b)
	}
	if r, b = e.do(t, "POST", "/api/settings/hotkey", []byte(`{"hotkey":"bozuk"}`), "application/json"); r.StatusCode != 400 || !bytes.Contains(b, []byte("bilinmeyen tuş")) {
		t.Fatalf("hatalı kısayol: %d %s", r.StatusCode, b)
	}
	if r, b = e.do(t, "POST", "/api/settings/login-item", []byte(`{"enabled":true}`), "application/json"); r.StatusCode != 200 || !bytes.Contains(b, []byte(`"login_item":"enabled"`)) {
		t.Fatalf("oturum açılışı: %d %s", r.StatusCode, b)
	}
	if e.do(t, "POST", "/api/window/hide", nil, ""); hidden != 1 {
		t.Fatalf("hide çağrılmalı: %d", hidden)
	}
}
