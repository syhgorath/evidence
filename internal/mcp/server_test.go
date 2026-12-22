package mcp

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"strings"
	"testing"

	"evidence/internal/store"
)

func newServer(t *testing.T) *Server {
	t.Helper()
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return &Server{Store: st, Project: "keylab"}
}

func pngOf(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, h)))
	return buf.Bytes()
}

func callTool(t *testing.T, s *Server, name string, args map[string]any) toolResult {
	t.Helper()
	p, _ := json.Marshal(map[string]any{"name": name, "arguments": args})
	resp := s.Handle(rpcRequest{JSONRPC: "2.0", ID: json.RawMessage("1"), Method: "tools/call", Params: p})
	if resp.Error != nil {
		t.Fatalf("%s: %v", name, resp.Error.Message)
	}
	return resp.Result.(toolResult)
}

func textOf(r toolResult) string { return r.Content[0]["text"].(string) }

// ServeStdio üzerinden gerçek satır akışı: bildirime yanıt yok, initialize sürüm eşleşir.
func TestStdioHandshake(t *testing.T) {
	s := newServer(t)
	in := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`bozuk`,
	}, "\n")
	var out bytes.Buffer
	if err := s.ServeStdio(strings.NewReader(in), &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("3 yanıt bekleniyordu: %q", lines)
	}
	if !strings.Contains(lines[0], `"protocolVersion":"2025-06-18"`) || !strings.Contains(lines[0], "bulgulara bak") {
		t.Fatalf("initialize: %s", lines[0])
	}
	for _, name := range []string{"evidence_list", "evidence_get", "evidence_start", "evidence_fixed", "evidence_comment", "evidence_add"} {
		if !strings.Contains(lines[1], name) {
			t.Errorf("%s listede yok", name)
		}
	}
	if !strings.Contains(lines[2], "-32700") {
		t.Fatalf("parse error: %s", lines[2])
	}
}

func TestFlow(t *testing.T) {
	s := newServer(t)
	s.Store.Create("keylab", store.New{Title: "Kart taşıyor", Images: []store.Image{{Data: pngOf(t, 4, 4)}}})
	s.Store.Create("baska", store.New{Title: "başka proje"})

	r := callTool(t, s, "evidence_list", nil)
	if !strings.Contains(textOf(r), "Kart taşıyor") || strings.Contains(textOf(r), "başka proje") {
		t.Fatalf("liste yalnız bu projeyi göstermeli: %s", textOf(r))
	}

	r = callTool(t, s, "evidence_get", map[string]any{"id": 1})
	if r.IsError || len(r.Content) != 3 || r.Content[2]["type"] != "image" || r.Content[2]["mimeType"] != "image/png" {
		t.Fatalf("get: %+v", r)
	}
	if _, err := base64.StdEncoding.DecodeString(r.Content[2]["data"].(string)); err != nil {
		t.Fatal(err)
	}
	if r = callTool(t, s, "evidence_get", map[string]any{"id": 1, "images": false}); len(r.Content) != 1 {
		t.Fatal("images=false görsel eklememeli")
	}

	callTool(t, s, "evidence_start", map[string]any{"id": "#1"})
	if r = callTool(t, s, "evidence_fixed", map[string]any{"id": 1}); !r.IsError {
		t.Fatal("not olmadan fixed reddedilmeli")
	}
	r = callTool(t, s, "evidence_fixed", map[string]any{"id": 1, "note": "css düzeltildi"})
	if r.IsError || !strings.Contains(textOf(r), "fixed") {
		t.Fatalf("fixed: %s", textOf(r))
	}
	if r = callTool(t, s, "evidence_list", nil); !strings.Contains(textOf(r), `"count": 0`) {
		t.Fatalf("düzeltilen aktif listede olmamalı: %s", textOf(r))
	}

	// kullanıcı doğruladıktan sonra AI durumu değiştiremez, not düşebilir
	s.Store.Update("keylab", 1, store.ByUser, store.StatusVerified, "")
	if r = callTool(t, s, "evidence_start", map[string]any{"id": 1}); !r.IsError {
		t.Fatal("verified bulgu yeniden açılmamalı")
	}
	if r = callTool(t, s, "evidence_comment", map[string]any{"id": 1, "note": "bilgi"}); r.IsError {
		t.Fatalf("comment: %s", textOf(r))
	}

	r = callTool(t, s, "evidence_add", map[string]any{"title": "AI buldu", "context": map[string]any{"file": "a.go", "line": 12}})
	if r.IsError {
		t.Fatal(textOf(r))
	}
	f, _ := s.Store.Get("keylab", 2)
	if f.Source != store.ByAI || f.Context["line"] != "12" {
		t.Fatalf("add: %+v", f)
	}

	for _, bad := range []map[string]any{{"id": 0}, {"id": 1.5}, {"id": "x"}, {}} {
		if r := callTool(t, s, "evidence_get", bad); !r.IsError {
			t.Errorf("geçersiz id kabul edildi: %v", bad)
		}
	}
	if r := callTool(t, s, "yok", nil); !r.IsError {
		t.Fatal("bilinmeyen araç")
	}
}

func TestPrepareImageDownscales(t *testing.T) {
	big := pngOf(t, 3000, 1000)
	out, mime := prepareImage(big)
	if mime != "image/jpeg" {
		t.Fatalf("mime: %s", mime)
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(out))
	if err != nil || cfg.Width != maxEdge || cfg.Height != 1000*maxEdge/3000 {
		t.Fatalf("boyut: %+v %v", cfg, err)
	}
	small := pngOf(t, 10, 10)
	if out, mime := prepareImage(small); !bytes.Equal(out, small) || mime != "image/png" {
		t.Fatal("küçük görsel değişmemeli")
	}
}

func TestPrompt(t *testing.T) {
	s := newServer(t)
	p, _ := json.Marshal(map[string]any{"name": promptName})
	resp := s.Handle(rpcRequest{ID: json.RawMessage("1"), Method: "prompts/get", Params: p})
	if resp.Error != nil || !strings.Contains(mustJSON(resp.Result), "evidence_list") {
		t.Fatalf("prompt: %+v", resp)
	}
}

func mustJSON(v any) string { b, _ := json.Marshal(v); return string(b) }

func TestListQuery(t *testing.T) {
	s := newServer(t)
	s.Store.Create("keylab", store.New{Title: "Kart taşıyor"})
	s.Store.Create("keylab", store.New{Title: "Esc çalışmıyor"})
	r := callTool(t, s, "evidence_list", map[string]any{"query": "KART"})
	if !strings.Contains(textOf(r), "Kart taşıyor") || strings.Contains(textOf(r), "Esc") {
		t.Fatalf("query: %s", textOf(r))
	}
	if r = callTool(t, s, "evidence_list", map[string]any{"query": "#2"}); !strings.Contains(textOf(r), "Esc") || !strings.Contains(textOf(r), `"count": 1`) {
		t.Fatalf("#2: %s", textOf(r))
	}
	// silinen bulgu AI'a görünmez
	s.Store.Delete("keylab", 1)
	if r = callTool(t, s, "evidence_get", map[string]any{"id": 1}); !r.IsError {
		t.Fatal("çöpteki bulgu okunmamalı")
	}
}
