package web

import (
	"bytes"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"evidence/internal/store"
)

func TestProjectSettingsAPI(t *testing.T) {
	e := setup(t)
	e.srv.Store.Create("app", store.New{Title: "bir"})
	repo := filepath.Join(t.TempDir(), "My App")
	os.MkdirAll(repo, 0o755)
	os.WriteFile(filepath.Join(repo, store.ConfigFile), []byte(`{"project":"app"}`), 0o644)

	r, b := e.do(t, "GET", "/api/project?project=app", nil, "")
	if r.StatusCode != 200 || !bytes.Contains(b, []byte(`"findings":1`)) || !bytes.Contains(b, []byte(`"repo":""`)) {
		t.Fatalf("bilgi: %d %s", r.StatusCode, b)
	}
	if r, _ = e.do(t, "GET", "/api/project?project=yok", nil, ""); r.StatusCode != 200 {
		// olmayan proje: boş özet (kenar çubuğunda görünmeyen ad yine de hata vermesin)
		t.Fatalf("olmayan proje: %d", r.StatusCode)
	}

	if r, _ = e.do(t, "POST", "/api/project/repo", jsonBody(t, map[string]string{"project": "app", "repo": "göreli"}), "application/json"); r.StatusCode != 400 {
		t.Fatalf("göreli yol: %d", r.StatusCode)
	}
	r, b = e.do(t, "POST", "/api/project/repo", jsonBody(t, map[string]string{"project": "app", "repo": repo}), "application/json")
	var info projectSettings
	json.Unmarshal(b, &info)
	if r.StatusCode != 200 || info.Repo != repo || !strings.Contains(info.Link, " link -repo '"+repo+"'") {
		t.Fatalf("klasör bağla: %d %s", r.StatusCode, b)
	}

	if r, _ = e.do(t, "POST", "/api/project/rename", jsonBody(t, map[string]string{"project": "app", "name": "Kötü"}), "application/json"); r.StatusCode != 400 {
		t.Fatalf("geçersiz ad: %d", r.StatusCode)
	}
	e.srv.Store.Create("dolu", store.New{Title: "x"})
	if r, _ = e.do(t, "POST", "/api/project/rename", jsonBody(t, map[string]string{"project": "app", "name": "dolu"}), "application/json"); r.StatusCode != 409 {
		t.Fatalf("dolu ad: %d", r.StatusCode)
	}
	if r, _ = e.do(t, "POST", "/api/project/rename", jsonBody(t, map[string]string{"project": "yok", "name": "z"}), "application/json"); r.StatusCode != 404 {
		t.Fatalf("olmayan proje: %d", r.StatusCode)
	}
	r, b = e.do(t, "POST", "/api/project/rename", jsonBody(t, map[string]string{"project": "app", "name": " yeni "}), "application/json")
	if r.StatusCode != 200 || !bytes.Contains(b, []byte(`"project":"yeni"`)) || !bytes.Contains(b, []byte(store.ConfigFile)) {
		t.Fatalf("yeniden adlandır: %d %s", r.StatusCode, b)
	}
	if cfg, _ := os.ReadFile(filepath.Join(repo, store.ConfigFile)); !bytes.Contains(cfg, []byte(`"yeni"`)) {
		t.Fatalf(".evidence.json: %s", cfg)
	}
}

func jsonBody(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestShellQuote(t *testing.T) {
	for in, want := range map[string]string{
		"/usr/bin/evidence": "/usr/bin/evidence",
		"/a b/c":            "'/a b/c'",
		"/it's":             `'/it'\''s'`,
		"":                  "''",
	} {
		if got := shellQuote(in); got != want {
			t.Errorf("shellQuote(%q) = %s, beklenen %s", in, got, want)
		}
	}
}

func TestLangAPI(t *testing.T) {
	e := setup(t)
	if _, b := e.do(t, "GET", "/api/lang", nil, ""); !bytes.Contains(b, []byte(`"lang":"tr"`)) {
		t.Fatalf("varsayılan: %s", b)
	}
	if r, _ := e.do(t, "POST", "/api/lang", []byte(`{"lang":"fr"}`), "application/json"); r.StatusCode != 400 {
		t.Fatalf("geçersiz dil: %d", r.StatusCode)
	}
	if r, b := e.do(t, "POST", "/api/lang", []byte(`{"lang":"en"}`), "application/json"); r.StatusCode != 200 || !bytes.Contains(b, []byte(`"lang":"en"`)) {
		t.Fatalf("kaydet: %d %s", r.StatusCode, b)
	}
	if _, b := e.do(t, "GET", "/api/lang", nil, ""); !bytes.Contains(b, []byte(`"lang":"en"`)) {
		t.Fatalf("kalıcı değil: %s", b)
	}
}

// Tercihler sunucu yeniden açılınca (yeni port, yeni localStorage) da durmalı: depo aynı, sunucu yeni.
func TestPrefsSurviveRestart(t *testing.T) {
	e := setup(t)
	if r, _ := e.do(t, "POST", "/api/prefs", []byte(`{"key":"project","value":"keylab"}`), "application/json"); r.StatusCode != 204 {
		t.Fatalf("kaydet: %d", r.StatusCode)
	}
	e.do(t, "POST", "/api/prefs", []byte(`{"key":"filter","value":"archived"}`), "application/json")
	if r, _ := e.do(t, "POST", "/api/prefs", []byte(`{"key":"filter","value":"x"}`), "application/json"); r.StatusCode != 400 {
		t.Fatalf("geçersiz değer: %d", r.StatusCode)
	}
	e2 := setupWithStore(t, e.srv.Store)
	_, b := e2.do(t, "GET", "/api/prefs", nil, "")
	if !bytes.Contains(b, []byte(`"project":"keylab"`)) || !bytes.Contains(b, []byte(`"filter":"archived"`)) {
		t.Fatalf("yeni sunucu tercihleri görmedi: %s", b)
	}
}

// İzleme modu: birden çok kare ve zaman çizgisi bir kez alınır; eski "image" alanı ilk kare.
func TestPendingShots(t *testing.T) {
	e := setup(t)
	p := pngBytes(t)
	x := &store.XRay{Timeline: []store.TimelineEvent{{T: 0, Kind: store.TLClick, Text: `Button "Merge"`, Shot: 1}}}
	id := e.srv.AddPendingShots([][]byte{p, p}, x)
	r, b := e.do(t, "POST", "/api/pending?id="+id, nil, "")
	var out struct {
		Image  string `json:"image"`
		Images []struct {
			Data string `json:"data"`
			Mime string `json:"mime"`
		} `json:"images"`
		XRay *store.XRay `json:"xray"`
	}
	json.Unmarshal(b, &out)
	if r.StatusCode != 200 || len(out.Images) != 2 || out.Images[1].Mime != "image/png" || out.Image != out.Images[0].Data {
		t.Fatalf("%d %s", r.StatusCode, b)
	}
	if out.XRay == nil || len(out.XRay.Timeline) != 1 {
		t.Fatalf("zaman çizgisi: %s", b)
	}
	if r, _ = e.do(t, "POST", "/api/pending?id="+id, nil, ""); r.StatusCode != 404 {
		t.Fatalf("ikinci kez alınmamalı: %d", r.StatusCode)
	}
}

func TestProjectCreateAPI(t *testing.T) {
	e := setup(t)
	repo := filepath.Join(t.TempDir(), "GitArc")
	os.MkdirAll(repo, 0o755)
	r, b := e.do(t, "GET", "/api/project/probe?repo="+url.QueryEscape(repo), nil, "")
	if r.StatusCode != 200 || !bytes.Contains(b, []byte(`"name":"gitarc"`)) || !bytes.Contains(b, []byte(`"source":"folder"`)) {
		t.Fatalf("öneri: %d %s", r.StatusCode, b)
	}
	if r, _ = e.do(t, "GET", "/api/project/probe?repo=goreli", nil, ""); r.StatusCode != 400 {
		t.Fatalf("göreli: %d", r.StatusCode)
	}
	r, b = e.do(t, "POST", "/api/project/create", jsonBody(t, map[string]string{"name": "gitarc", "repo": repo}), "application/json")
	if r.StatusCode != 200 || !bytes.Contains(b, []byte(`"repo":"`+repo+`"`)) {
		t.Fatalf("oluştur: %d %s", r.StatusCode, b)
	}
	if _, b = e.do(t, "GET", "/api/projects", nil, ""); !bytes.Contains(b, []byte(`"name":"gitarc"`)) {
		t.Fatalf("listede yok: %s", b)
	}
	if r, _ = e.do(t, "POST", "/api/project/create", jsonBody(t, map[string]string{"name": "gitarc"}), "application/json"); r.StatusCode != 409 {
		t.Fatalf("dolu ad: %d", r.StatusCode)
	}
	if r, _ = e.do(t, "POST", "/api/pick-folder", nil, ""); r.StatusCode != 501 {
		t.Fatalf("tarayıcı modunda klasör seçici yok: %d", r.StatusCode)
	}
	e.srv.PickFolder = func() (string, bool) { return repo, true }
	if r, b = e.do(t, "POST", "/api/pick-folder", nil, ""); r.StatusCode != 200 || !bytes.Contains(b, []byte("GitArc")) {
		t.Fatalf("seçici: %d %s", r.StatusCode, b)
	}
	e.srv.PickFolder = func() (string, bool) { return "", false }
	if r, _ = e.do(t, "POST", "/api/pick-folder", nil, ""); r.StatusCode != 204 {
		t.Fatalf("vazgeç: %d", r.StatusCode)
	}
}

func TestWatchFinishAPI(t *testing.T) {
	e := setup(t)
	if r, _ := e.do(t, "POST", "/api/watch/finish", []byte(`{}`), "application/json"); r.StatusCode != 204 {
		t.Fatalf("izleme yokken: %d", r.StatusCode)
	}
	called := 0
	e.srv.WatchFinish = func() { called++ }
	if r, _ := e.do(t, "POST", "/api/watch/finish", []byte(`{}`), "application/json"); r.StatusCode != 204 || called != 1 {
		t.Fatalf("bitir: %d, çağrı %d", r.StatusCode, called)
	}
}
