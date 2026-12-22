package web

// Sistem uçları: ekran yakalama, pano, kısayolla bekleyen görsel, sürüm/kısayol bilgisi, izin, yeniden başlatma.

import (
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

func (s *Server) snap(w http.ResponseWriter, r *http.Request) { s.sendImage(w, s.Capture) }

func (s *Server) clip(w http.ResponseWriter, r *http.Request) { s.sendImage(w, s.Clip) }

func (s *Server) info(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]string{"version": s.Version, "hotkey": s.hotkey, "hotkeyError": s.hotkeyErr})
}

// takePending: bekleyen görseli verir ve siler (POST: bir kez alınır).
func (s *Server) takePending(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	s.mu.Lock()
	data, ok := s.pending[id]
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
	w.Header().Set("Content-Type", http.DetectContentType(data))
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

func (s *Server) permission(w http.ResponseWriter, r *http.Request) {
	st := "unknown"
	if s.PermissionStatus != nil {
		st = s.PermissionStatus()
	}
	writeJSON(w, http.StatusOK, map[string]any{"screen": st, "canRequest": s.RequestPermission != nil, "canRelaunch": s.Relaunch != nil})
}

func (s *Server) permissionRequest(w http.ResponseWriter, r *http.Request) {
	if s.RequestPermission == nil {
		writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "izin isteği yalnız Evidence.app içinde"})
		return
	}
	s.RequestPermission()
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
