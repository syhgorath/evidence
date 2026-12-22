package main

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestParseHotkey(t *testing.T) {
	ok := []struct {
		in    string
		code  uint32
		mods  uint32
		label string
	}{
		{"ctrl+alt+e", 0x0E, carbonControl | carbonOption, "⌃⌥E"},
		{" Cmd + Shift + 2 ", 0x13, carbonCmd | carbonShift, "⇧⌘2"},
		{"option+command+control+shift+f5", 0x60, carbonCmd | carbonShift | carbonOption | carbonControl, "⌃⌥⇧⌘F5"},
		{"alt+space", 0x31, carbonOption, "⌥SPACE"},
	}
	for _, c := range ok {
		h, err := parseHotkey(c.in)
		if err != nil || h.KeyCode != c.code || h.Mods != c.mods || h.Label != c.label {
			t.Errorf("%q: %+v %v", c.in, h, err)
		}
	}
	for _, bad := range []string{"e", "ctrl+", "ctrl+ğ", "hyper+e", "ctrl+ctrl+e", ""} {
		if _, err := parseHotkey(bad); err == nil {
			t.Errorf("%q kabul edilmemeli", bad)
		}
	}
	if _, err := parseHotkey("off"); !errors.Is(err, errHotkeyOff) {
		t.Errorf("off: %v", err)
	}
}

func TestHotkeySetting(t *testing.T) {
	root := t.TempDir()
	t.Setenv("EVIDENCE_HOTKEY", "")
	if got := hotkeySetting(root); got != defaultHotkey {
		t.Fatalf("varsayılan: %q", got)
	}
	os.WriteFile(filepath.Join(root, "config.json"), []byte(`{"hotkey":"cmd+shift+e"}`), 0o600)
	if got := hotkeySetting(root); got != "cmd+shift+e" {
		t.Fatalf("config: %q", got)
	}
	t.Setenv("EVIDENCE_HOTKEY", "off")
	if got := hotkeySetting(root); got != "off" {
		t.Fatalf("ortam değişkeni öncelikli olmalı: %q", got)
	}
}

func TestAppBundle(t *testing.T) {
	// test ikilisi bir .app içinde değil
	if b := appBundle(); b != "" {
		t.Fatalf("beklenmeyen paket: %q", b)
	}
}
