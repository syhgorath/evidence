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

func TestCreateWithXRayAndAccessibility(t *testing.T) {
	e := setup(t)
	xr := `{"source":"macos","app":{"name":"Safari"},"url":"http://x/?t=a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8",` +
		`"elements":[{"role":"AXTextField","subrole":"AXSecureTextField","value":"gizli"},{"role":"AXButton","title":"Kaydet","dom_id":"save"}],"text":["Sunucular"]}`
	body, ct := multipartBody(t, map[string]string{"project": "k", "title": "x-ray'li", "xray": xr}, nil)
	r, b := e.do(t, "POST", "/api/findings", body, ct)
	if r.StatusCode != 201 {
		t.Fatalf("oluştur: %d %s", r.StatusCode, b)
	}
	f, _ := e.srv.Store.Get("k", 1)
	if f.XRay == nil || f.XRay.App.Name != "Safari" || f.XRay.Elements[0].Value != "" || !strings.Contains(f.XRay.URL, "t=•••") {
		t.Fatalf("x-ray temizlenmeli: %+v", f.XRay)
	}
	body, ct = multipartBody(t, map[string]string{"project": "k", "title": "y", "xray": "{bozuk"}, nil)
	if r, _ = e.do(t, "POST", "/api/findings", body, ct); r.StatusCode != 400 {
		t.Fatalf("bozuk x-ray: %d", r.StatusCode)
	}
	if _, b = e.do(t, "GET", "/api/permission", nil, ""); !bytes.Contains(b, []byte(`"accessibility":"unknown"`)) {
		t.Fatalf("izin: %s", b)
	}
	asked := 0
	e.srv.AccessibilityStatus = func() string { return "denied" }
	e.srv.RequestAccessibility = func() { asked++ }
	e.srv.RequestPermission = func() { t.Fatal("ekran izni istenmemeli") }
	if r, b = e.do(t, "POST", "/api/permission/request?kind=accessibility", nil, ""); r.StatusCode != 200 || asked != 1 || !bytes.Contains(b, []byte(`"accessibility":"denied"`)) {
		t.Fatalf("erişilebilirlik isteği: %d %d %s", r.StatusCode, asked, b)
	}
	// pencereli modda snap bekleyen yakalama döner
	e.srv.CaptureX = func() ([]byte, *store.XRay, error) { return pngBytes(t), &store.XRay{Window: "W"}, nil }
	if r, b = e.do(t, "POST", "/api/snap", nil, ""); r.StatusCode != 200 || !bytes.Contains(b, []byte(`"pending"`)) {
		t.Fatalf("snap: %d %s", r.StatusCode, b)
	}
}
