package store

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLangPref(t *testing.T) {
	s := newStore(t)
	if s.Lang() != "tr" {
		t.Fatalf("varsayılan: %s", s.Lang())
	}
	p := filepath.Join(s.Root, "config.json")
	os.WriteFile(p, []byte(`{"hotkey":"ctrl+alt+k"}`), 0o600)
	if err := s.SetLang("de"); !errors.Is(err, ErrBadInput) {
		t.Fatalf("geçersiz dil: %v", err)
	}
	if err := s.SetLang("en"); err != nil {
		t.Fatal(err)
	}
	if s.Lang() != "en" {
		t.Fatalf("dil: %s", s.Lang())
	}
	if b, _ := os.ReadFile(p); !strings.Contains(string(b), `"hotkey": "ctrl+alt+k"`) {
		t.Fatalf("kısayol korunmadı: %s", b)
	}
	os.WriteFile(p, []byte(`{bozuk`), 0o600)
	if s.Lang() != "tr" {
		t.Fatal("bozuk dosyada varsayılana düşmeli")
	}
	if err := s.SetLang("en"); err == nil {
		t.Fatal("bozuk dosyanın üzerine yazılmamalı (kısayol kaybolur)")
	}
}
