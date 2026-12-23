package web

// Sistem uçları: ekran yakalama, pano, kısayolla bekleyen görsel, sürüm/kısayol bilgisi, izin, yeniden başlatma.

import (
	"encoding/base64"
	"net/http"

	"evidence/internal/store"
)

func (s *Server) sendImage(w http.ResponseWriter, get func() ([]byte, error)) {
	if !s.snapping.TryLock() {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "başka bir yakalama sürüyor"})
		return
	}
	defer s.snapping.Unlock()
	b, err := get()
	if err != nil {
		writeErr(w, err)
		return
	}
	w.Header().Set("Content-Type", http.DetectContentType(b))
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(b)
}

// snap: pencereli uygulamada bölge seçimi + x-ray → bekleyen yakalama kimliği; tarayıcı modunda doğrudan görsel.
func (s *Server) snap(w http.ResponseWriter, r *http.Request) {
	if s.CaptureX == nil {
		s.sendImage(w, s.Capture)
		return
	}
	if !s.snapping.TryLock() {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "başka bir yakalama sürüyor"})
		return
	}
	defer s.snapping.Unlock()
	data, xray, err := s.CaptureX()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"pending": s.AddPending(data, xray)})
}

func (s *Server) clip(w http.ResponseWriter, r *http.Request) { s.sendImage(w, s.Clip) }

func (s *Server) info(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]string{"version": s.Version, "hotkey": s.hotkey, "hotkeyError": s.hotkeyErr})
}

// takePending: bekleyen görseli ve x-ray'i JSON olarak verir ve siler (POST: bir kez alınır).
func (s *Server) takePending(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	s.mu.Lock()
	pc, ok := s.pending[id]
	if ok {
		delete(s.pending, id)
		for i, k := range s.pendingKeys {
			if k == id {
				s.pendingKeys = append(s.pendingKeys[:i], s.pendingKeys[i+1:]...)
				break
			}
		}
	}
	s.mu.Unlock()
	if !ok {
		writeErr(w, store.ErrNotFound)
		return
	}
	type img struct {
		Data string `json:"data"`
		Mime string `json:"mime"`
	}
	imgs := []img{}
	for _, b := range pc.shots {
		imgs = append(imgs, img{base64.StdEncoding.EncodeToString(b), http.DetectContentType(b)})
	}
	out := map[string]any{"xray": pc.xray, "images": imgs}
	if len(imgs) > 0 { // eski biçim: ilk görsel (tek görselli yakalama)
		out["image"], out["mime"] = imgs[0].Data, imgs[0].Mime
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) permission(w http.ResponseWriter, r *http.Request) {
	st := "unknown"
	if s.PermissionStatus != nil {
		st = s.PermissionStatus()
	}
	ax := "unknown"
	if s.AccessibilityStatus != nil {
		ax = s.AccessibilityStatus()
	}
	writeJSON(w, http.StatusOK, map[string]any{"screen": st, "accessibility": ax,
		"canRequest": s.RequestPermission != nil, "canRelaunch": s.Relaunch != nil})
}

func (s *Server) permissionRequest(w http.ResponseWriter, r *http.Request) {
	if s.RequestPermission == nil {
		writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "izin isteği yalnız Evidence.app içinde"})
		return
	}
	if r.URL.Query().Get("kind") == "accessibility" && s.RequestAccessibility != nil {
		s.RequestAccessibility()
	} else {
		s.RequestPermission()
	}
	s.permission(w, r)
}

func (s *Server) relaunch(w http.ResponseWriter, r *http.Request) {
	if s.Relaunch == nil {
		writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "yeniden başlatma yalnız Evidence.app içinde"})
		return
	}
	if err := s.Relaunch(); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "yeniden başlatılıyor"})
}
