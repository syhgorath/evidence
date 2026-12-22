package web

// Var olan bulgunun görselleri: ekleme, kaldırma, değiştirme (ör. gizleme sonrası).

import (
	"net/http"

	"evidence/internal/store"
)

func (s *Server) addImages(w http.ResponseWriter, r *http.Request) {
	if err := parseMultipart(w, r); err != nil {
		writeErr(w, err)
		return
	}
	defer r.MultipartForm.RemoveAll()
	imgs, err := readImages(r, "images")
	if err != nil {
		writeErr(w, err)
		return
	}
	project, id := formRef(r)
	f, err := s.Store.AddImages(project, id, store.ByUser, imgs)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

func (s *Server) removeImage(w http.ResponseWriter, r *http.Request) {
	var in ref
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	f, err := s.Store.RemoveImage(in.Project, in.ID, store.ByUser, in.Name)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

func (s *Server) replaceImage(w http.ResponseWriter, r *http.Request) {
	if err := parseMultipart(w, r); err != nil {
		writeErr(w, err)
		return
	}
	defer r.MultipartForm.RemoveAll()
	imgs, err := readImages(r, "image")
	if err != nil {
		writeErr(w, err)
		return
	}
	if len(imgs) != 1 {
		writeErr(w, store.ErrBadInput)
		return
	}
	project, id := formRef(r)
	f, err := s.Store.ReplaceImage(project, id, store.ByUser, r.FormValue("name"), imgs[0], r.FormValue("reason"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}
