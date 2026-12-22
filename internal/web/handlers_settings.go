package web

// Ayarlar (yalnız pencereli uygulamada): kısayol, oturum açılışında başlatma, pencereyi gizleme.
// Kancalar boşsa (tarayıcı modu) ayarlar salt okunur bilgi döner, değişiklik 501.

import (
	"net/http"

	"evidence/internal/store"
)

// Settings: ayarlar ekranının gösterdiği durum.
type Settings struct {
	Supported     bool   `json:"supported"`
	Hotkey        string `json:"hotkey"`       // "ctrl+alt+e" ya da "off"
	HotkeyLabel   string `json:"hotkey_label"` // ⌃⌥E
	HotkeyError   string `json:"hotkey_error,omitempty"`
	HotkeyFromEnv bool   `json:"hotkey_from_env"` // EVIDENCE_HOTKEY tanımlı: arayüzden değişiklik kalıcı olmaz
	LoginItem     string `json:"login_item"`      // enabled | disabled | requires_approval | unsupported
}

func notInApp(w http.ResponseWriter) {
	writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "bu ayar yalnız Evidence.app içinde değiştirilebilir"})
}

func (s *Server) settings(w http.ResponseWriter, r *http.Request) {
	if s.GetSettings == nil {
		writeJSON(w, http.StatusOK, Settings{LoginItem: "unsupported"})
		return
	}
	writeJSON(w, http.StatusOK, s.GetSettings())
}

func (s *Server) saveHotkey(w http.ResponseWriter, r *http.Request) {
	if s.SaveHotkey == nil {
		notInApp(w)
		return
	}
	var in struct {
		Hotkey string `json:"hotkey"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	label, err := s.SaveHotkey(in.Hotkey)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"hotkey_label": label})
}

func (s *Server) saveLoginItem(w http.ResponseWriter, r *http.Request) {
	if s.SetLoginItem == nil {
		notInApp(w)
		return
	}
	var in struct {
		Enabled bool `json:"enabled"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.SetLoginItem(in.Enabled); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	s.settings(w, r)
}

func (s *Server) hideWindow(w http.ResponseWriter, r *http.Request) {
	if s.HideWindow != nil {
		s.HideWindow()
	}
	w.WriteHeader(http.StatusNoContent)
}

// mcpConn: arayüzdeki "AI bağlantıları" satırı; outdated, uygulamadan farklı sürümle çalışan bağlantıdır.
type mcpConn struct {
	store.MCPConn
	Outdated bool `json:"outdated"`
}

func (s *Server) mcpConnections(w http.ResponseWriter, r *http.Request) {
	out := []mcpConn{}
	for _, c := range s.Store.MCPConnections() {
		out = append(out, mcpConn{c, s.Version != "" && c.Build != s.Version})
	}
	writeJSON(w, http.StatusOK, out)
}
