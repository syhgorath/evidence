package web

// Arşiv ve Markdown dışa aktarma.

import (
	"net/http"
	"strconv"
	"strings"

	"evidence/internal/export"
	"evidence/internal/store"
)

// splitList: "a, b,c" → [a b c] (boşlar atılır).
func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func (s *Server) archive(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ref
		Archived bool `json:"archived"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	f, err := s.Store.SetArchived(in.Project, in.ID, store.ByUser, in.Archived)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

func (s *Server) archiveClosed(w http.ResponseWriter, r *http.Request) {
	var in ref
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	n, err := s.Store.ArchiveClosed(in.Project)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"archived": n})
}

// exportMarkdown: ?project&id=12 tek bulgu; ?project&status=…&ids=1,2 süzgeçteki (ve verilirse yalnız o numaralı)
// bulgular. Görsel yolları yerel dosya yollarıdır.
func (s *Server) exportMarkdown(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	img := func(f *store.Finding, name string) string {
		p, _ := s.Store.ImagePath(f, name)
		return p
	}
	var md string
	if q.Get("id") != "" {
		f, err := s.lookup(r)
		if err != nil {
			writeErr(w, err)
			return
		}
		md = export.Finding(f, img)
	} else {
		list, err := s.Store.Query(q.Get("project"), q.Get("status"))
		if err != nil {
			writeErr(w, err)
			return
		}
		md = export.List(q.Get("project"), q.Get("status"), onlyIDs(list, q.Get("ids")), img)
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(md))
}

// onlyIDs: ids boşsa liste olduğu gibi; değilse yalnız o numaralar (arayüzdeki aramayla süzülmüş liste).
func onlyIDs(list []*store.Finding, ids string) []*store.Finding {
	if strings.TrimSpace(ids) == "" {
		return list
	}
	want := map[int]bool{}
	for _, p := range splitList(ids) {
		if n, err := strconv.Atoi(p); err == nil {
			want[n] = true
		}
	}
	var out []*store.Finding
	for _, f := range list {
		if want[f.ID] {
			out = append(out, f)
		}
	}
	return out
}
