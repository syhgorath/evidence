package web

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"strings"
	"testing"
	"time"
)

func (e *env) ingestReq(t *testing.T, token, body string) (*http.Response, []byte) {
	t.Helper()
	req, _ := http.NewRequest("POST", e.base+"/api/ingest", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	r, err := http.DefaultClient.Do(req) // çerezsiz: alım çerez değil anahtar ister
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	var buf bytes.Buffer
	buf.ReadFrom(r.Body)
	return r, buf.Bytes()
}

func TestIngest(t *testing.T) {
	e := setup(t)
	url, tok := e.srv.IngestInfo()
	if url != e.base || len(tok) != 64 {
		t.Fatalf("bilgi: %q %q", url, tok)
	}
	if r, _ := e.ingestReq(t, "", `{}`); r.StatusCode != 401 {
		t.Fatalf("anahtarsız: %d", r.StatusCode)
	}
	if r, _ := e.ingestReq(t, "yanlis", `{}`); r.StatusCode != 401 {
		t.Fatalf("yanlış anahtar: %d", r.StatusCode)
	}
	// oturum çerezi alım için yetmez
	if r, _ := e.do(t, "POST", "/api/ingest", []byte(`{"project":"k","direct":true,"title":"x"}`), "application/json"); r.StatusCode != 401 {
		t.Fatalf("çerezle alım: %d", r.StatusCode)
	}
	if r, _ := e.ingestReq(t, tok, `{"project":"../x"}`); r.StatusCode != 400 {
		t.Fatalf("geçersiz proje: %d", r.StatusCode)
	}

	img := base64.StdEncoding.EncodeToString(pngBytes(t))
	body := `{"project":"keylab","source":"keylab","direct":true,"title":"Kart taşıyor","image":"` + img + `",` +
		`"context":{"ekran":"sunucu: web1","surum":"4.0.16"},` +
		`"xray":{"extra":[{"title":"Başarısız istekler","lines":["GET /api/servers → 500","Authorization: Bearer gizli"]}]}}`
	r, b := e.ingestReq(t, tok, body)
	if r.StatusCode != 201 || !bytes.Contains(b, []byte(`"id":1`)) {
		t.Fatalf("doğrudan: %d %s", r.StatusCode, b)
	}
	f, _ := e.srv.Store.Get("keylab", 1)
	if len(f.Images) != 1 || f.Context["ekran"] != "sunucu: web1" || f.XRay == nil {
		t.Fatalf("kayıt: %+v", f)
	}
	if lines := f.XRay.Extra[0].Lines; lines[1] != "Authorization: •••" {
		t.Fatalf("maskelenmeli: %v", lines)
	}

	// form akışı: pencere yoksa 503, varsa kancaya verilir ve hemen döner
	if r, _ = e.ingestReq(t, tok, `{"project":"keylab","source":"keylab"}`); r.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("pencere yok: %d", r.StatusCode)
	}
	got := make(chan IngestRequest, 1)
	e.srv.Ingest = func(req IngestRequest, _ []byte) { got <- req }
	if r, b = e.ingestReq(t, tok, `{"project":"keylab","source":"keylab","title":"t","xray":{"extra":[{"title":"Konsol","lines":["x"]}]}}`); r.StatusCode != 202 {
		t.Fatalf("form akışı: %d %s", r.StatusCode, b)
	}
	select {
	case req := <-got:
		if req.Project != "keylab" || req.XRay == nil || req.XRay.Extra[0].Title != "Konsol" {
			t.Fatalf("kancaya giden: %+v", req)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("kanca çağrılmadı")
	}
}
