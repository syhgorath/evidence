package web

// Bulgu uçları: liste, ayrıntı, görsel okuma, oluşturma, durum ve düzenleme.

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"evidence/internal/store"
)

type projectInfo struct {
	Name   string `json:"name"`
	Active int    `json:"active"`
	Fixed  int    `json:"fixed"`
	Total  int    `json:"total"`
}

func (s *Server) projects(w http.ResponseWriter, r *http.Request) {
	names, err := s.Store.Projects()
	if err != nil {
		writeErr(w, err)
		return
	}
	out := []projectInfo{}
	for _, n := range names {
		all, _ := s.Store.List(n)
		pi := projectInfo{Name: n, Total: len(all)}
		for _, f := range all {
			switch f.Status {
			case store.StatusOpen, store.StatusInProgress:
				pi.Active++
			case store.StatusFixed:
				pi.Fixed++
			}
		}
		out = append(out, pi)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) findings(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	list, err := s.Store.Query(q.Get("project"), q.Get("status"))
	if err != nil {
		writeErr(w, err)
		return
	}
	out := []*store.Finding{}
	for _, f := range list {
		if store.Match(f, q.Get("q")) {
			out = append(out, f)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) lookup(r *http.Request) (*store.Finding, error) {
	q := r.URL.Query()
	id, err := strconv.Atoi(q.Get("id"))
	if err != nil {
		return nil, store.ErrNotFound
	}
	return s.Store.Get(q.Get("project"), id)
}

func (s *Server) finding(w http.ResponseWriter, r *http.Request) {
	f, err := s.lookup(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

func (s *Server) image(w http.ResponseWriter, r *http.Request) {
	f, err := s.lookup(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	b, err := s.Store.ReadImage(f, r.URL.Query().Get("name"))
	if err != nil {
		writeErr(w, err)
		return
	}
	w.Header().Set("Content-Type", http.DetectContentType(b))
	w.Header().Set("Cache-Control", "private, max-age=3600")
	_, _ = w.Write(b)
}

// readImages: çok parçalı formdaki "images" (ya da verilen alan) dosyaları.
func readImages(r *http.Request, field string) ([]store.Image, error) {
	var out []store.Image
	for _, fh := range r.MultipartForm.File[field] {
		f, err := fh.Open()
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(io.LimitReader(f, 21<<20))
		f.Close()
		if err != nil {
			return nil, err
		}
		out = append(out, store.Image{Data: b})
	}
	return out, nil
}

func parseMultipart(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, 120<<20)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		return store.ErrBadInput
	}
	return nil
}

type ref struct {
	Project string `json:"project"`
	ID      int    `json:"id"`
	Name    string `json:"name,omitempty"`
}

func decodeJSON(r *http.Request, v any) error {
	if err := json.NewDecoder(io.LimitReader(r.Body, 256<<10)).Decode(v); err != nil {
		return store.ErrBadInput
	}
	return nil
}

func formRef(r *http.Request) (string, int) {
	id, _ := strconv.Atoi(r.FormValue("id"))
	return r.FormValue("project"), id
}

func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	if err := parseMultipart(w, r); err != nil {
		writeErr(w, err)
		return
	}
	defer r.MultipartForm.RemoveAll()
	in := store.New{
		Title:       r.FormValue("title"),
		Description: r.FormValue("description"),
		Expected:    r.FormValue("expected"),
		Steps:       r.FormValue("steps"),
		Source:      store.ByUser,
		Priority:    r.FormValue("priority"),
		Tags:        splitList(r.FormValue("tags")),
	}
	if x := r.FormValue("xray"); x != "" {
		if err := json.Unmarshal([]byte(x), &in.XRay); err != nil {
			writeErr(w, store.ErrBadInput)
			return
		}
	}
	if c := r.FormValue("context"); c != "" {
		if err := json.Unmarshal([]byte(c), &in.Context); err != nil {
			writeErr(w, store.ErrBadInput)
			return
		}
	}
	imgs, err := readImages(r, "images")
	if err != nil {
		writeErr(w, err)
		return
	}
	in.Images = imgs
	f, err := s.Store.Create(strings.TrimSpace(r.FormValue("project")), in)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, f)
}

func (s *Server) status(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Project string `json:"project"`
		ID      int    `json:"id"`
		Status  string `json:"status"`
		Note    string `json:"note"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&in); err != nil {
		writeErr(w, store.ErrBadInput)
		return
	}
	f, err := s.Store.Update(in.Project, in.ID, store.ByUser, in.Status, in.Note)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

func (s *Server) edit(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ref
		Title       *string           `json:"title"`
		Description *string           `json:"description"`
		Expected    *string           `json:"expected"`
		Steps       *string           `json:"steps"`
		Context     map[string]string `json:"context"`
		SetContext  bool              `json:"set_context"`
		Priority    *string           `json:"priority"`
		Tags        *[]string         `json:"tags"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	f, err := s.Store.Edit(in.Project, in.ID, store.ByUser, store.Patch{
		Title: in.Title, Description: in.Description, Expected: in.Expected, Steps: in.Steps,
		Context: in.Context, SetContext: in.SetContext, Priority: in.Priority, Tags: in.Tags,
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}
