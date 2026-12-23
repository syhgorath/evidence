package store

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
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

func TestUIPrefs(t *testing.T) {
	s := newStore(t)
	p := filepath.Join(s.Root, "config.json")
	os.WriteFile(p, []byte(`{"hotkey":"ctrl+alt+k","lang":"en","ui":{"filter":"bozuk","eski":"x"}}`), 0o600)
	if got := s.UIPrefs(); len(got) != 0 {
		t.Fatalf("geçersiz ve bilinmeyen değerler atlanmalı: %v", got)
	}
	for k, v := range map[string]string{"project": "keylab", "filter": "fixed", "source": "ai", "imagesOnly": "1", "lastProject": ""} {
		if err := s.SetUIPref(k, v); err != nil {
			t.Fatalf("%s=%s: %v", k, v, err)
		}
	}
	for k, v := range map[string]string{"project": "Kötü Ad", "filter": "bitti", "source": "x", "imagesOnly": "evet", "renk": "mavi"} {
		if err := s.SetUIPref(k, v); !errors.Is(err, ErrBadInput) {
			t.Errorf("%s=%s kabul edildi: %v", k, v, err)
		}
	}
	got := s.UIPrefs()
	if got["project"] != "keylab" || got["filter"] != "fixed" || got["source"] != "ai" || got["imagesOnly"] != "1" {
		t.Fatalf("tercihler: %v", got)
	}
	if s.Lang() != "en" {
		t.Fatal("dil korunmadı")
	}
	if b, _ := os.ReadFile(p); !strings.Contains(string(b), `"hotkey": "ctrl+alt+k"`) {
		t.Fatalf("kısayol korunmadı: %s", b)
	}
}

// Arayüz art arda tercih yazar (süzgeç + kaynak); oku-değiştir-yaz yarışında biri kaybolmamalı.
func TestUIPrefsConcurrent(t *testing.T) {
	s := newStore(t)
	keys := []string{"project", "filter", "source", "imagesOnly", "lastProject"}
	vals := []string{"a", "all", "user", "1", "b"}
	var wg sync.WaitGroup
	for i := range keys {
		wg.Add(1)
		go func(i int) { defer wg.Done(); s.SetUIPref(keys[i], vals[i]) }(i)
	}
	wg.Wait()
	if got := s.UIPrefs(); len(got) != len(keys) {
		t.Fatalf("kaybolan tercih var: %v", got)
	}
}
