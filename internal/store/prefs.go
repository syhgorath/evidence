package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Arayüz tercihleri depo kökündeki config.json'da durur (kısayol da orada; cmd/evidence yazar). Tarayıcıdaki
// localStorage her açılışta değişen porta bağlı olduğu için kalıcı tercihler burada tutulur.
const configFile = "config.json"

// Lang: arayüz dili ("tr" varsayılan).
func (s *Store) Lang() string {
	if v, _ := s.pref("lang").(string); v == "en" {
		return "en"
	}
	return "tr"
}

// SetLang: arayüz dilini yazar (yalnız tr ya da en); dosyadaki diğer alanlar korunur.
func (s *Store) SetLang(lang string) error {
	if lang != "tr" && lang != "en" {
		return fmt.Errorf("%w: dil tr ya da en olmalı", ErrBadInput)
	}
	return s.updateConfig(func(cfg map[string]any) { cfg["lang"] = lang })
}

// uiPrefs: arayüzün hatırladığı seçimler ve geçerli değerleri (boş dize: varsayılan).
var uiPrefs = map[string]func(string) bool{
	"project":     func(v string) bool { return v == "" || ValidProject(v) },
	"lastProject": func(v string) bool { return v == "" || ValidProject(v) },
	"filter":      func(v string) bool { return oneOf(v, "", "active", "fixed", "all", "archived") },
	"source":      func(v string) bool { return oneOf(v, "", "user", "ai") },
	"imagesOnly":  func(v string) bool { return oneOf(v, "", "1") },
}

func oneOf(v string, set ...string) bool {
	for _, x := range set {
		if v == x {
			return true
		}
	}
	return false
}

// UIPrefs: config.json "ui" alanındaki geçerli seçimler (geçersiz ya da bilinmeyen değerler atlanır).
func (s *Store) UIPrefs() map[string]string {
	out := map[string]string{}
	ui, _ := s.pref("ui").(map[string]any)
	for k, v := range ui {
		if str, ok := v.(string); ok && uiPrefs[k] != nil && uiPrefs[k](str) {
			out[k] = str
		}
	}
	return out
}

// SetUIPref: tek bir seçimi yazar (ör. seçili proje); dosyadaki diğer alanlar korunur.
func (s *Store) SetUIPref(key, value string) error {
	valid := uiPrefs[key]
	if valid == nil || !valid(value) {
		return fmt.Errorf("%w: tercih %q = %q", ErrBadInput, key, value)
	}
	return s.updateConfig(func(cfg map[string]any) {
		ui, _ := cfg["ui"].(map[string]any)
		if ui == nil {
			ui = map[string]any{}
		}
		ui[key] = value
		cfg["ui"] = ui
	})
}

// updateConfig: config.json'u okur, değiştirir, atomik yazar. Bozuk dosyanın üzerine yazmaz (kısayol kaybolmasın).
func (s *Store) updateConfig(change func(map[string]any)) error {
	s.cfgMu.Lock()
	defer s.cfgMu.Unlock()
	cfg, err := s.readConfig()
	if err != nil {
		return err
	}
	change(cfg)
	b, _ := json.MarshalIndent(cfg, "", "  ")
	return writeAtomic(filepath.Join(s.Root, configFile), append(b, '\n'))
}

func (s *Store) pref(key string) any {
	cfg, _ := s.readConfig()
	return cfg[key]
}

func (s *Store) readConfig() (map[string]any, error) {
	cfg := map[string]any{}
	p := filepath.Join(s.Root, configFile)
	b, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		return map[string]any{}, fmt.Errorf("%s bozuk: %w", p, err)
	}
	return cfg, nil
}
