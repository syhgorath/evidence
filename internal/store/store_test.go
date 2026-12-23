package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func tinyPNG(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func newStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestCreateGetList(t *testing.T) {
	s := newStore(t)
	f, err := s.Create("keylab", New{Title: "  Buton   kayık\n", Description: "x\x01y", Images: []Image{{Data: tinyPNG(t)}}})
	if err != nil {
		t.Fatal(err)
	}
	if f.ID != 1 || f.Title != "Buton kayık" || f.Description != "x y" || f.Status != StatusOpen || f.Source != ByUser {
		t.Fatalf("beklenmeyen: %+v", f)
	}
	if len(f.Images) != 1 || f.Images[0] != "shot-1.png" {
		t.Fatalf("görsel: %v", f.Images)
	}
	f2, _ := s.Create("keylab", New{Title: "ikinci", Source: ByAI})
	if f2.ID != 2 || f2.Source != ByAI {
		t.Fatalf("ikinci: %+v", f2)
	}
	got, err := s.Get("keylab", 1)
	if err != nil || got.Title != "Buton kayık" {
		t.Fatalf("get: %v %+v", err, got)
	}
	b, err := s.ReadImage(got, "shot-1.png")
	if err != nil || !bytes.Equal(b, tinyPNG(t)) {
		t.Fatalf("görsel okunamadı: %v", err)
	}
	if _, err := s.ReadImage(got, "../finding.json"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("listede olmayan ad reddedilmeli: %v", err)
	}
	all, _ := s.List("keylab")
	if len(all) != 2 {
		t.Fatalf("liste: %d", len(all))
	}
	if _, err := s.Get("keylab", 99); !errors.Is(err, ErrNotFound) {
		t.Fatalf("yok: %v", err)
	}
	if l, err := s.List("bos"); err != nil || len(l) != 0 {
		t.Fatalf("boş proje: %v %v", l, err)
	}
}

func TestValidation(t *testing.T) {
	s := newStore(t)
	cases := []struct {
		project string
		in      New
	}{
		{"Keylab", New{Title: "x"}},
		{"../x", New{Title: "x"}},
		{"ok", New{Title: "   "}},
		{"ok", New{Title: "x", Images: []Image{{Data: []byte("GIF89a....")}}}},
		{"ok", New{Title: "x", Context: map[string]string{"kötü anahtar": "v"}}},
	}
	for i, c := range cases {
		if _, err := s.Create(c.project, c.in); err == nil {
			t.Errorf("%d: hata bekleniyordu", i)
		}
	}
	if _, err := os.Stat(filepath.Join(s.Root, "projects", "ok", "1")); !os.IsNotExist(err) {
		t.Fatalf("başarısız kayıt klasör bırakmamalı")
	}
}

func TestUpdateHistory(t *testing.T) {
	s := newStore(t)
	s.Create("p", New{Title: "x"})
	if _, err := s.Update("p", 1, ByAI, StatusInProgress, ""); err != nil {
		t.Fatal(err)
	}
	f, err := s.Update("p", 1, ByAI, StatusFixed, "düzelttim")
	if err != nil {
		t.Fatal(err)
	}
	if f.Status != StatusFixed || len(f.History) != 3 || f.History[2].By != ByAI || f.History[2].Note != "düzelttim" {
		t.Fatalf("geçmiş: %+v", f.History)
	}
	// aynı durum tekrar yazılmaz; yalnız not kalır
	f, _ = s.Update("p", 1, ByUser, StatusFixed, "not")
	if f.History[3].Status != "" || f.History[3].Note != "not" {
		t.Fatalf("tekrar: %+v", f.History[3])
	}
	if _, err := s.Update("p", 1, ByUser, "bitti", ""); err == nil {
		t.Fatal("bilinmeyen durum reddedilmeli")
	}
	if _, err := s.Update("p", 1, ByUser, "", "  "); err == nil {
		t.Fatal("boş güncelleme reddedilmeli")
	}
	if l, _ := s.List("p", StatusOpen); len(l) != 0 {
		t.Fatal("süzgeç")
	}
}

func TestConcurrentCreateUniqueIDs(t *testing.T) {
	s := newStore(t)
	const n = 40
	var wg sync.WaitGroup
	ids := make(chan int, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// her goroutine ayrı Store: ayrı süreçlerdeki gibi yalnız dosya kilidine güvenilir
			s2, _ := Open(s.Root)
			f, err := s2.Create("p", New{Title: "x"})
			if err != nil {
				t.Error(err)
				return
			}
			ids <- f.ID
		}()
	}
	wg.Wait()
	close(ids)
	seen := map[int]bool{}
	for id := range ids {
		if seen[id] {
			t.Fatalf("tekrarlanan no: %d", id)
		}
		seen[id] = true
	}
	if len(seen) != n {
		t.Fatalf("%d kayıt bekleniyordu, %d", n, len(seen))
	}
}

func TestResolveProject(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, "My Repo")
	sub := filepath.Join(repo, "a", "b")
	os.MkdirAll(sub, 0o755)
	if p, src, err := ResolveProject(sub); err != nil || p != "b" || src != "klasör adı" {
		t.Fatalf("yedek ad: %q %q %v", p, src, err)
	}
	if _, err := WriteProjectConfig(repo, "keylab"); err != nil {
		t.Fatal(err)
	}
	if _, err := WriteProjectConfig(repo, "keylab"); !errors.Is(err, os.ErrExist) {
		t.Fatalf("üzerine yazmamalı: %v", err)
	}
	if p, _, err := ResolveProject(sub); err != nil || p != "keylab" {
		t.Fatalf("yukarı arama: %q %v", p, err)
	}
	if SlugFromName("My Repo!") != "my-repo" {
		t.Fatal(SlugFromName("My Repo!"))
	}
}

func TestFormatGuard(t *testing.T) {
	root := t.TempDir()
	if _, err := Open(root); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(root, "store.json"))
	if string(b) != "{\"format\":1}\n" {
		t.Fatalf("store.json: %q", b)
	}
	if _, err := Open(root); err != nil {
		t.Fatalf("aynı biçim açılmalı: %v", err)
	}
	os.WriteFile(filepath.Join(root, "store.json"), []byte(`{"format":2}`), 0o600)
	if _, err := Open(root); !errors.Is(err, ErrNewerFormat) {
		t.Fatalf("yeni biçim reddedilmeli: %v", err)
	}
	os.WriteFile(filepath.Join(root, "store.json"), []byte(`bozuk`), 0o600)
	if _, err := Open(root); err == nil {
		t.Fatal("bozuk meta reddedilmeli")
	}
}

// Ortak örnekler: aynı dosya arayüzdeki slug.js testinde de kullanılır (jstest/slug.test.mjs).
func TestSlugFromNameCases(t *testing.T) {
	b, err := os.ReadFile("testdata/slug_cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases [][2]string
	if err := json.Unmarshal(b, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		if got := SlugFromName(c[0]); got != c[1] {
			t.Errorf("SlugFromName(%q) = %q, beklenen %q", c[0], got, c[1])
		}
		if c[1] != "" && !ValidProject(c[1]) {
			t.Errorf("%q geçerli proje adı değil", c[1])
		}
	}
}
