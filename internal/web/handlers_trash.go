package web

// Silme ve çöp: çöpe taşıma, listeleme, geri alma, kalıcı silme.

import (
	"net/http"
)

func (s *Server) deleteFinding(w http.ResponseWriter, r *http.Request) {
	var in ref
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.Store.Delete(in.Project, in.ID); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "çöpe taşındı"})
}

func (s *Server) trash(w http.ResponseWriter, r *http.Request) {
	items, err := s.Store.Trash()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) restore(w http.ResponseWriter, r *http.Request) {
	var in ref
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	f, err := s.Store.Restore(in.Project, in.ID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

// purge: {"project","id"} tek bulguyu, {"all":true} tüm çöpü kalıcı siler.
func (s *Server) purge(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ref
		All bool `json:"all"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	if in.All {
		n, err := s.Store.PurgeAll()
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]int{"purged": n})
		return
	}
	if err := s.Store.Purge(in.Project, in.ID); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"purged": 1})
}
