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
	cfg, err := s.readConfig()
	if err != nil {
		return err
	}
	cfg["lang"] = lang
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
