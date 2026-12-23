package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Global kısayol tanımı: "ctrl+alt+e" biçiminde. Carbon RegisterEventHotKey'in beklediği
// sanal tuş kodu ve değiştirici maskesine çevrilir (bkz. hotkey_darwin.go).

const defaultHotkey = "ctrl+alt+e"

// defaultWatchHotkey: izleme modu (docs/izleme.md); şimdilik ayarlardan değişmez.
const defaultWatchHotkey = "ctrl+alt+r"

// Carbon değiştirici maskeleri (Events.h).
const (
	carbonCmd     = 0x0100
	carbonShift   = 0x0200
	carbonOption  = 0x0800
	carbonControl = 0x1000
)

// ANSI düzenindeki sanal tuş kodları (kVK_ANSI_*). Fiziksel konuma göredir: Türkçe Q klavyede de aynı tuşlar.
var keyCodes = map[string]uint32{
	"a": 0x00, "s": 0x01, "d": 0x02, "f": 0x03, "h": 0x04, "g": 0x05, "z": 0x06, "x": 0x07,
	"c": 0x08, "v": 0x09, "b": 0x0B, "q": 0x0C, "w": 0x0D, "e": 0x0E, "r": 0x0F, "y": 0x10,
	"t": 0x11, "1": 0x12, "2": 0x13, "3": 0x14, "4": 0x15, "6": 0x16, "5": 0x17, "9": 0x19,
	"7": 0x1A, "8": 0x1C, "0": 0x1D, "o": 0x1F, "u": 0x20, "i": 0x22, "p": 0x23, "l": 0x25,
	"j": 0x26, "k": 0x28, "n": 0x2D, "m": 0x2E,
	"f1": 0x7A, "f2": 0x78, "f3": 0x63, "f4": 0x76, "f5": 0x60, "f6": 0x61, "f7": 0x62, "f8": 0x64,
	"f9": 0x65, "f10": 0x6D, "f11": 0x67, "f12": 0x6F, "space": 0x31,
}

type hotkeySpec struct {
	KeyCode uint32
	Mods    uint32
	Label   string // ⌃⌥E
}

var errHotkeyOff = errors.New("kısayol kapalı")

// parseHotkey: "ctrl+alt+e", "cmd+shift+2" ... En az bir değiştirici zorunlu (tek tuş her yazımı yakalardı).
// "off" kısayolu kapatır.
func parseHotkey(s string) (hotkeySpec, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "off" || s == "none" || s == "kapali" {
		return hotkeySpec{}, errHotkeyOff
	}
	parts := strings.Split(s, "+")
	key := strings.TrimSpace(parts[len(parts)-1])
	code, ok := keyCodes[key]
	if !ok {
		return hotkeySpec{}, fmt.Errorf("bilinmeyen tuş %q (a-z, 0-9, f1-f12, space)", key)
	}
	var h hotkeySpec
	h.KeyCode = code
	var label string
	seen := map[string]bool{}
	for _, m := range parts[:len(parts)-1] {
		m = strings.TrimSpace(m)
		switch m {
		case "ctrl", "control":
			m = "ctrl"
		case "alt", "opt", "option":
			m = "alt"
		case "cmd", "command":
			m = "cmd"
		case "shift":
		default:
			return hotkeySpec{}, fmt.Errorf("bilinmeyen değiştirici %q (ctrl, alt, cmd, shift)", m)
		}
		if seen[m] {
			return hotkeySpec{}, fmt.Errorf("%q iki kez yazılmış", m)
		}
		seen[m] = true
	}
	if len(seen) == 0 {
		return hotkeySpec{}, errors.New("en az bir değiştirici gerekli (ör. ctrl+alt+e)")
	}
	// macOS'un sıralamasıyla etiket: ⌃⌥⇧⌘
	for _, m := range []struct {
		name, sym string
		mask      uint32
	}{{"ctrl", "⌃", carbonControl}, {"alt", "⌥", carbonOption}, {"shift", "⇧", carbonShift}, {"cmd", "⌘", carbonCmd}} {
		if seen[m.name] {
			h.Mods |= m.mask
			label += m.sym
		}
	}
	h.Label = label + strings.ToUpper(key)
	return h, nil
}

// uiConfig: depo kökündeki config.json (isteğe bağlı).
type uiConfig struct {
	Hotkey string `json:"hotkey,omitempty"`
}

// hotkeySetting: EVIDENCE_HOTKEY > config.json > varsayılan.
func hotkeySetting(storeRoot string) string {
	if v := strings.TrimSpace(os.Getenv("EVIDENCE_HOTKEY")); v != "" {
		return v
	}
	if b, err := os.ReadFile(filepath.Join(storeRoot, "config.json")); err == nil {
		var c uiConfig
		if json.Unmarshal(b, &c) == nil && strings.TrimSpace(c.Hotkey) != "" {
			return c.Hotkey
		}
	}
	return defaultHotkey
}

// saveHotkeySetting: config.json'daki "hotkey"i yazar; dosyadaki diğer alanlar korunur.
func saveHotkeySetting(storeRoot, spec string) error {
	p := filepath.Join(storeRoot, "config.json")
	cfg := map[string]any{}
	if b, err := os.ReadFile(p); err == nil {
		if err := json.Unmarshal(b, &cfg); err != nil {
			return fmt.Errorf("%s bozuk: %w", p, err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	cfg["hotkey"] = spec
	b, _ := json.MarshalIndent(cfg, "", "  ")
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

// hotkeyFromEnv: kısayol ortam değişkeniyle mi belirlendi (arayüzden değişiklik o zaman kalıcı olmaz).
func hotkeyFromEnv() bool { return strings.TrimSpace(os.Getenv("EVIDENCE_HOTKEY")) != "" }
