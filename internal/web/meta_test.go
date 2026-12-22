package web

import (
	"bytes"
	"strings"
	"testing"

	"evidence/internal/store"
)

func TestArchiveExportPriorityAPI(t *testing.T) {
	e := setup(t)
	body, ct := multipartBody(t, map[string]string{"project": "k", "title": "Önemli", "priority": "high", "tags": "ui, css"}, nil)
	r, b := e.do(t, "POST", "/api/findings", body, ct)
	if r.StatusCode != 201 || !bytes.Contains(b, []byte(`"priority":"high"`)) || !bytes.Contains(b, []byte(`"tags":["ui","css"]`)) {
		t.Fatalf("oluştur: %d %s", r.StatusCode, b)
	}
	body, ct = multipartBody(t, map[string]string{"project": "k", "title": "x", "priority": "acil"}, nil)
	if r, _ = e.do(t, "POST", "/api/findings", body, ct); r.StatusCode != 400 {
		t.Fatalf("geçersiz öncelik: %d", r.StatusCode)
	}
	e.srv.Store.Create("k", store.New{Title: "İkinci"})

	r, b = e.do(t, "POST", "/api/finding/edit", []byte(`{"project":"k","id":2,"priority":"low","tags":["api"]}`), "application/json")
	if r.StatusCode != 200 || !bytes.Contains(b, []byte(`"priority":"low"`)) || !bytes.Contains(b, []byte("düzenlendi: öncelik, etiketler")) {
		t.Fatalf("düzenle: %d %s", r.StatusCode, b)
	}

	// Markdown: tek bulgu ve ids ile süzülmüş liste
	r, b = e.do(t, "GET", "/api/export?project=k&id=1", nil, "")
	if r.StatusCode != 200 || !strings.HasPrefix(r.Header.Get("Content-Type"), "text/markdown") || !bytes.HasPrefix(b, []byte("## #1 Önemli")) {
		t.Fatalf("export tek: %d %s", r.StatusCode, b)
	}
	_, b = e.do(t, "GET", "/api/export?project=k&status=active&ids=2", nil, "")
	if !bytes.HasPrefix(b, []byte("# k: active (1)")) || !bytes.Contains(b, []byte("İkinci")) || bytes.Contains(b, []byte("Önemli")) {
		t.Fatalf("export ids: %s", b)
	}
	if r, _ = e.do(t, "GET", "/api/export?project=k&status=bitti", nil, ""); r.StatusCode != 400 {
		t.Fatalf("export geçersiz süzgeç: %d", r.StatusCode)
	}

	// arşiv
	if r, _ = e.do(t, "POST", "/api/finding/archive", []byte(`{"project":"k","id":1,"archived":true}`), "application/json"); r.StatusCode != 400 {
		t.Fatalf("açık bulgu arşivlenmemeli: %d", r.StatusCode)
	}
	e.srv.Store.Update("k", 1, store.ByUser, store.StatusVerified, "")
	e.srv.Store.Update("k", 2, store.ByUser, store.StatusWontFix, "gerek yok")
	if r, b = e.do(t, "POST", "/api/archive-closed", []byte(`{"project":"k"}`), "application/json"); r.StatusCode != 200 || !bytes.Contains(b, []byte(`"archived":2`)) {
		t.Fatalf("kapananları arşivle: %d %s", r.StatusCode, b)
	}
	if _, b = e.do(t, "GET", "/api/findings?project=k&status=all", nil, ""); strings.TrimSpace(string(b)) != "[]" {
		t.Fatalf("all arşivi göstermemeli: %s", b)
	}
	if _, b = e.do(t, "GET", "/api/findings?project=k&status=archived", nil, ""); !bytes.Contains(b, []byte("Önemli")) {
		t.Fatalf("archived: %s", b)
	}
	if r, b = e.do(t, "POST", "/api/finding/archive", []byte(`{"project":"k","id":1,"archived":false}`), "application/json"); r.StatusCode != 200 || !bytes.Contains(b, []byte("arşivden çıkarıldı")) {
		t.Fatalf("arşivden çıkar: %d %s", r.StatusCode, b)
	}
}
