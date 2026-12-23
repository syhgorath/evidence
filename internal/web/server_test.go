package web

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"

	"evidence/internal/capture"
	"evidence/internal/store"
)

func pngBytes(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 3, 3)))
	return b.Bytes()
}

type env struct {
	srv    *Server
	ts     *httptest.Server
	client *http.Client
	base   string
}

// setup: gerçek dinleyiciyle (Host denetimi dahil) sunucu ve açılış adresinden geçmiş oturumlu istemci.
func setup(t *testing.T) *env {
	t.Helper()
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return setupWithStore(t, st)
}

// setupWithStore: aynı depoyla yeni bir sunucu (yeniden açılışı taklit eder: yeni port, yeni oturum).
func setupWithStore(t *testing.T, st *store.Store) *env {
	t.Helper()
	s := New(st)
	ln, openURL, err := s.Listen()
	if err != nil {
		t.Fatal(err)
	}
	ts := &httptest.Server{Listener: ln, Config: &http.Server{Handler: s.Handler()}}
	ts.Start()
	t.Cleanup(ts.Close)
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar}
	r, err := c.Get(openURL)
	if err != nil || r.StatusCode != 200 {
		t.Fatalf("açılış: %v %v", err, r)
	}
	r.Body.Close()
	return &env{srv: s, ts: ts, client: c, base: "http://" + s.host}
}

func (e *env) do(t *testing.T, method, path string, body []byte, ct string) (*http.Response, []byte) {
	t.Helper()
	req, _ := http.NewRequest(method, e.base+path, bytes.NewReader(body))
	if ct != "" {
		req.Header.Set("Content-Type", ct)
	}
	r, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	var buf bytes.Buffer
	buf.ReadFrom(r.Body)
	return r, buf.Bytes()
}

func TestAuthAndGuards(t *testing.T) {
	e := setup(t)
	// oturumsuz istemci
	r, err := http.Get(e.base + "/api/projects")
	if err != nil || r.StatusCode != http.StatusUnauthorized {
		t.Fatalf("oturumsuz 401 bekleniyordu: %v", r.StatusCode)
	}
	// açılış jetonu tek kullanımlık
	r, _ = http.Get(e.base + "/open?t=" + "yanlis")
	if r.StatusCode != http.StatusForbidden {
		t.Fatalf("yanlış jeton: %d", r.StatusCode)
	}
	if e.srv.openToken != "" {
		t.Fatal("kullanılan jeton silinmeli")
	}
	// yanlış Host (DNS rebinding)
	req, _ := http.NewRequest("GET", e.base+"/api/projects", nil)
	req.Host = "evil.example:80"
	r, _ = e.client.Do(req)
	if r.StatusCode != http.StatusForbidden {
		t.Fatalf("yanlış host: %d", r.StatusCode)
	}
	// başka kökenden yazma
	req, _ = http.NewRequest("POST", e.base+"/api/status", strings.NewReader(`{}`))
	req.Header.Set("Origin", "http://evil.example")
	r, _ = e.client.Do(req)
	if r.StatusCode != http.StatusForbidden {
		t.Fatalf("yabancı köken: %d", r.StatusCode)
	}
	// oturumla çalışır, CSP var
	r, body := e.do(t, "GET", "/api/projects", nil, "")
	if r.StatusCode != 200 || strings.TrimSpace(string(body)) != "[]" || r.Header.Get("Content-Security-Policy") == "" {
		t.Fatalf("projeler: %d %s", r.StatusCode, body)
	}
	r, body = e.do(t, "GET", "/", nil, "")
	if r.StatusCode != 200 || !bytes.Contains(body, []byte("Yeni bulgu")) {
		t.Fatalf("index: %d", r.StatusCode)
	}
}

func TestCreateListStatus(t *testing.T) {
	e := setup(t)
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	mw.WriteField("project", "keylab")
	mw.WriteField("title", "Kart taşıyor")
	mw.WriteField("context", `{"ekran":"sunucular"}`)
	fw, _ := mw.CreateFormFile("images", "a.png")
	fw.Write(pngBytes(t))
	mw.Close()
	r, b := e.do(t, "POST", "/api/findings", body.Bytes(), mw.FormDataContentType())
	if r.StatusCode != http.StatusCreated {
		t.Fatalf("oluşturma: %d %s", r.StatusCode, b)
	}
	var f store.Finding
	json.Unmarshal(b, &f)
	if f.ID != 1 || f.Context["ekran"] != "sunucular" || len(f.Images) != 1 {
		t.Fatalf("bulgu: %+v", f)
	}

	r, b = e.do(t, "GET", "/api/image?project=keylab&id=1&name=shot-1.png", nil, "")
	if r.StatusCode != 200 || r.Header.Get("Content-Type") != "image/png" || !bytes.Equal(b, pngBytes(t)) {
		t.Fatalf("görsel: %d %s", r.StatusCode, r.Header.Get("Content-Type"))
	}
	if r, _ = e.do(t, "GET", "/api/image?project=keylab&id=1&name=finding.json", nil, ""); r.StatusCode != 404 {
		t.Fatalf("listede olmayan dosya: %d", r.StatusCode)
	}

	r, b = e.do(t, "GET", "/api/findings?project=keylab&status=active", nil, "")
	if r.StatusCode != 200 || !bytes.Contains(b, []byte("Kart taşıyor")) {
		t.Fatalf("liste: %s", b)
	}
	if r, _ = e.do(t, "GET", "/api/findings?project=keylab&status=bitti", nil, ""); r.StatusCode != 400 {
		t.Fatalf("geçersiz süzgeç: %d", r.StatusCode)
	}

	r, b = e.do(t, "POST", "/api/status", []byte(`{"project":"keylab","id":1,"status":"verified","note":"tamam"}`), "application/json")
	if r.StatusCode != 200 || !bytes.Contains(b, []byte(`"status":"verified"`)) {
		t.Fatalf("durum: %d %s", r.StatusCode, b)
	}
	got, _ := e.srv.Store.Get("keylab", 1)
	if last := got.History[len(got.History)-1]; last.By != store.ByUser || last.Note != "tamam" {
		t.Fatalf("geçmiş: %+v", last)
	}
	r, b = e.do(t, "GET", "/api/projects", nil, "")
	if !bytes.Contains(b, []byte(`"name":"keylab"`)) {
		t.Fatalf("projeler: %s", b)
	}

	// hatalı girdiler
	if r, _ = e.do(t, "POST", "/api/status", []byte(`{"project":"keylab","id":99,"status":"open"}`), "application/json"); r.StatusCode != 404 {
		t.Fatalf("olmayan bulgu: %d", r.StatusCode)
	}
	if r, _ = e.do(t, "GET", "/api/finding?project=../x&id=1", nil, ""); r.StatusCode != 400 {
		t.Fatalf("geçersiz proje: %d", r.StatusCode)
	}
}

func TestSnapAndClip(t *testing.T) {
	e := setup(t)
	img := pngBytes(t)
	e.srv.Capture = func() ([]byte, error) { return img, nil }
	r, b := e.do(t, "POST", "/api/snap", nil, "")
	if r.StatusCode != 200 || r.Header.Get("Content-Type") != "image/png" || !bytes.Equal(b, img) {
		t.Fatalf("snap: %d", r.StatusCode)
	}
	e.srv.Capture = func() ([]byte, error) { return nil, capture.ErrCancelled }
	if r, b = e.do(t, "POST", "/api/snap", nil, ""); r.StatusCode != http.StatusConflict || !bytes.Contains(b, []byte("izni")) {
		t.Fatalf("iptal: %d %s", r.StatusCode, b)
	}
	e.srv.Clip = func() ([]byte, error) { return nil, errors.New("panoda görsel yok") }
	if r, b = e.do(t, "POST", "/api/clip", nil, ""); r.StatusCode != 500 || !bytes.Contains(b, []byte("panoda")) {
		t.Fatalf("pano: %d %s", r.StatusCode, b)
	}
	// GET ile yakalama tetiklenmez (statik yola düşer, 404)
	called := false
	e.srv.Capture = func() ([]byte, error) { called = true; return img, nil }
	if r, _ = e.do(t, "GET", "/api/snap", nil, ""); r.StatusCode == 200 || called {
		t.Fatalf("GET snap yakalamayı tetiklememeli: %d", r.StatusCode)
	}
}

func TestPendingAndInfo(t *testing.T) {
	e := setup(t)
	e.srv.Version = "9.9.9"
	e.srv.SetHotkey("⌃⌥E", "")
	r, b := e.do(t, "GET", "/api/info", nil, "")
	if r.StatusCode != 200 || !bytes.Contains(b, []byte(`"version":"9.9.9"`)) || !bytes.Contains(b, []byte("⌃⌥E")) {
		t.Fatalf("info: %s", b)
	}
	img := pngBytes(t)
	id := e.srv.AddPending(img, &store.XRay{Window: "KeyLab"})
	if r, _ = e.do(t, "GET", "/api/pending?id="+id, nil, ""); r.StatusCode == 200 {
		t.Fatal("GET ile alınmamalı")
	}
	r, b = e.do(t, "POST", "/api/pending?id="+id, nil, "")
	var pc struct {
		Image string      `json:"image"`
		Mime  string      `json:"mime"`
		XRay  *store.XRay `json:"xray"`
	}
	json.Unmarshal(b, &pc)
	raw, _ := base64.StdEncoding.DecodeString(pc.Image)
	if r.StatusCode != 200 || !bytes.Equal(raw, img) || pc.Mime != "image/png" || pc.XRay == nil || pc.XRay.Window != "KeyLab" {
		t.Fatalf("pending: %d %s", r.StatusCode, b)
	}
	if r, _ = e.do(t, "POST", "/api/pending?id="+id, nil, ""); r.StatusCode != 404 {
		t.Fatalf("tek kullanımlık olmalı: %d", r.StatusCode)
	}
	// taşanlar en eskiden silinir
	first := e.srv.AddPending(img, nil)
	for i := 0; i < maxPending; i++ {
		e.srv.AddPending(img, nil)
	}
	if r, _ = e.do(t, "POST", "/api/pending?id="+first, nil, ""); r.StatusCode != 404 {
		t.Fatalf("en eski silinmeli: %d", r.StatusCode)
	}
	if len(e.srv.pending) != maxPending || len(e.srv.pendingKeys) != maxPending {
		t.Fatalf("sınır: %d %d", len(e.srv.pending), len(e.srv.pendingKeys))
	}
}

func TestPermissionEndpoints(t *testing.T) {
	e := setup(t)
	// kancasız (tarayıcı modu): bilinmiyor, istek ve yeniden başlatma yok
	r, b := e.do(t, "GET", "/api/permission", nil, "")
	if r.StatusCode != 200 || !bytes.Contains(b, []byte(`"screen":"unknown"`)) || !bytes.Contains(b, []byte(`"canRelaunch":false`)) {
		t.Fatalf("kancasız: %s", b)
	}
	if r, _ = e.do(t, "POST", "/api/permission/request", nil, ""); r.StatusCode != http.StatusNotImplemented {
		t.Fatalf("kancasız istek: %d", r.StatusCode)
	}
	if r, _ = e.do(t, "POST", "/api/relaunch", nil, ""); r.StatusCode != http.StatusNotImplemented {
		t.Fatalf("kancasız yeniden başlatma: %d", r.StatusCode)
	}

	status := "denied"
	requested, relaunched := 0, 0
	e.srv.PermissionStatus = func() string { return status }
	e.srv.RequestPermission = func() { requested++; status = "granted" }
	e.srv.Relaunch = func() error { relaunched++; return nil }
	if _, b = e.do(t, "GET", "/api/permission", nil, ""); !bytes.Contains(b, []byte(`"screen":"denied"`)) || !bytes.Contains(b, []byte(`"canRequest":true`)) {
		t.Fatalf("denied: %s", b)
	}
	r, b = e.do(t, "POST", "/api/permission/request", nil, "")
	if r.StatusCode != 200 || requested != 1 || !bytes.Contains(b, []byte(`"screen":"granted"`)) {
		t.Fatalf("istek: %d %d %s", r.StatusCode, requested, b)
	}
	if r, _ = e.do(t, "POST", "/api/relaunch", nil, ""); r.StatusCode != http.StatusAccepted || relaunched != 1 {
		t.Fatalf("yeniden başlatma: %d %d", r.StatusCode, relaunched)
	}
	if r, _ = e.do(t, "GET", "/api/relaunch", nil, ""); r.StatusCode == 200 || relaunched != 1 {
		t.Fatal("GET yeniden başlatmamalı")
	}
	e.srv.Relaunch = func() error { return errors.New("olmadı") }
	if r, _ = e.do(t, "POST", "/api/relaunch", nil, ""); r.StatusCode != 500 {
		t.Fatalf("hata: %d", r.StatusCode)
	}
}

func multipartBody(t *testing.T, fields map[string]string, files map[string][]byte) ([]byte, string) {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for k, v := range fields {
		mw.WriteField(k, v)
	}
	for field, data := range files {
		fw, _ := mw.CreateFormFile(field, "x.png")
		fw.Write(data)
	}
	mw.Close()
	return body.Bytes(), mw.FormDataContentType()
}

func TestEditImagesTrashSearch(t *testing.T) {
	e := setup(t)
	st := e.srv.Store
	st.Create("keylab", store.New{Title: "Kart taşıyor", Images: []store.Image{{Data: pngBytes(t)}}})
	st.Create("keylab", store.New{Title: "Esc çalışmıyor"})

	// arama
	_, b := e.do(t, "GET", "/api/findings?project=keylab&status=all&q=TAŞIYOR", nil, "")
	if !bytes.Contains(b, []byte("Kart taşıyor")) || bytes.Contains(b, []byte("Esc")) {
		t.Fatalf("arama: %s", b)
	}

	// düzenleme
	r, b := e.do(t, "POST", "/api/finding/edit", []byte(`{"project":"keylab","id":1,"title":"Kart adı taşıyor","context":{"ekran":"sunucular"},"set_context":true}`), "application/json")
	if r.StatusCode != 200 || !bytes.Contains(b, []byte("Kart adı taşıyor")) || !bytes.Contains(b, []byte("düzenlendi: başlık, bağlam")) {
		t.Fatalf("düzenleme: %d %s", r.StatusCode, b)
	}
	if r, _ = e.do(t, "POST", "/api/finding/edit", []byte(`{"project":"keylab","id":1,"title":" "}`), "application/json"); r.StatusCode != 400 {
		t.Fatalf("boş başlık: %d", r.StatusCode)
	}

	// görsel ekle / değiştir / kaldır
	body, ct := multipartBody(t, map[string]string{"project": "keylab", "id": "1"}, map[string][]byte{"images": pngBytes(t)})
	if r, b = e.do(t, "POST", "/api/finding/images", body, ct); r.StatusCode != 200 || !bytes.Contains(b, []byte("shot-2.png")) {
		t.Fatalf("ekle: %d %s", r.StatusCode, b)
	}
	body, ct = multipartBody(t, map[string]string{"project": "keylab", "id": "1", "name": "shot-1.png", "reason": "pikselleştirme"}, map[string][]byte{"image": pngBytes(t)})
	if r, b = e.do(t, "POST", "/api/finding/image/replace", body, ct); r.StatusCode != 200 || !bytes.Contains(b, []byte("shot-3.png")) || bytes.Contains(b, []byte(`"shot-1.png"`)) {
		t.Fatalf("değiştir: %d %s", r.StatusCode, b)
	}
	if r, _ = e.do(t, "GET", "/api/image?project=keylab&id=1&name=shot-1.png", nil, ""); r.StatusCode != 404 {
		t.Fatalf("eski görsel kalmamalı: %d", r.StatusCode)
	}
	if r, b = e.do(t, "POST", "/api/finding/image/remove", []byte(`{"project":"keylab","id":1,"name":"shot-2.png"}`), "application/json"); r.StatusCode != 200 || bytes.Contains(b, []byte(`"shot-2.png"`)) {
		t.Fatalf("kaldır: %d %s", r.StatusCode, b)
	}

	// çöp
	if r, _ = e.do(t, "POST", "/api/finding/delete", []byte(`{"project":"keylab","id":2}`), "application/json"); r.StatusCode != 200 {
		t.Fatalf("sil: %d", r.StatusCode)
	}
	if r, _ = e.do(t, "GET", "/api/finding?project=keylab&id=2", nil, ""); r.StatusCode != 404 {
		t.Fatalf("silinen görünmemeli: %d", r.StatusCode)
	}
	_, b = e.do(t, "GET", "/api/trash", nil, "")
	if !bytes.Contains(b, []byte("Esc çalışmıyor")) {
		t.Fatalf("çöp: %s", b)
	}
	if r, _ = e.do(t, "POST", "/api/trash/restore", []byte(`{"project":"keylab","id":2}`), "application/json"); r.StatusCode != 200 {
		t.Fatalf("geri al: %d", r.StatusCode)
	}
	e.do(t, "POST", "/api/finding/delete", []byte(`{"project":"keylab","id":2}`), "application/json")
	e.do(t, "POST", "/api/finding/delete", []byte(`{"project":"keylab","id":1}`), "application/json")
	if r, _ = e.do(t, "POST", "/api/trash/purge", []byte(`{"project":"keylab","id":2}`), "application/json"); r.StatusCode != 200 {
		t.Fatalf("kalıcı sil: %d", r.StatusCode)
	}
	if r, b = e.do(t, "POST", "/api/trash/purge", []byte(`{"all":true}`), "application/json"); r.StatusCode != 200 || !bytes.Contains(b, []byte(`"purged":1`)) {
		t.Fatalf("boşalt: %d %s", r.StatusCode, b)
	}
	if _, b = e.do(t, "GET", "/api/trash", nil, ""); strings.TrimSpace(string(b)) != "[]" {
		t.Fatalf("çöp boş olmalı: %s", b)
	}
	if r, _ = e.do(t, "POST", "/api/finding/delete", []byte(`{"project":"keylab","id":2}`), "application/json"); r.StatusCode != 404 {
		t.Fatalf("olmayanı silme: %d", r.StatusCode)
	}
}
