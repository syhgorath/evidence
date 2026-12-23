package store

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProjectMetaAndStats(t *testing.T) {
	s := newStore(t)
	if _, err := s.Create("app", New{Title: "bir", Images: []Image{{Data: tinyPNG(t)}}}); err != nil {
		t.Fatal(err)
	}
	f2, _ := s.Create("app", New{Title: "iki"})
	if err := s.Delete("app", f2.ID); err != nil {
		t.Fatal(err)
	}
	st, err := s.ProjectStats("app")
	if err != nil {
		t.Fatal(err)
	}
	if st.Findings != 1 || st.Images != 1 || st.Bytes == 0 || st.TrashItems != 1 || st.TrashBytes == 0 {
		t.Fatalf("özet: %+v", st)
	}

	repo := t.TempDir()
	for _, bad := range []string{"göreli/yol", filepath.Join(repo, "yok")} {
		if err := s.SetProjectRepo("app", bad); !errors.Is(err, ErrBadInput) {
			t.Errorf("%q kabul edildi: %v", bad, err)
		}
	}
	if err := s.SetProjectRepo("yok", repo); !errors.Is(err, ErrNoProject) {
		t.Errorf("olmayan proje: %v", err)
	}
	if err := s.SetProjectRepo("app", repo+"/"); err != nil {
		t.Fatal(err)
	}
	if m, _ := s.ProjectMeta("app"); m.Repo != repo {
		t.Fatalf("repo: %q", m.Repo)
	}
	if ps, _ := s.Projects(); len(ps) != 1 {
		t.Fatalf("project.json proje sayılmamalı: %v", ps)
	}
	if all, _ := s.List("app"); len(all) != 1 {
		t.Fatalf("project.json bulgu sayılmamalı: %d", len(all))
	}
	if err := s.SetProjectRepo("app", ""); err != nil {
		t.Fatal(err)
	}
	if m, _ := s.ProjectMeta("app"); m.Repo != "" {
		t.Fatalf("bağ kaldırılmadı: %q", m.Repo)
	}
}

func TestRenameProject(t *testing.T) {
	s := newStore(t)
	f1, _ := s.Create("eski", New{Title: "kalan"})
	f2, _ := s.Create("eski", New{Title: "silinen"})
	if err := s.Delete("eski", f2.ID); err != nil {
		t.Fatal(err)
	}
	repo := t.TempDir()
	cfg := filepath.Join(repo, ConfigFile)
	if err := os.WriteFile(cfg, []byte(`{"project":"eski","extra":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := s.SetProjectRepo("eski", repo); err != nil {
		t.Fatal(err)
	}

	res, err := s.RenameProject("eski", "yeni")
	if err != nil {
		t.Fatal(err)
	}
	if res.Config != cfg || res.Warning != "" {
		t.Fatalf("sonuç: %+v", res)
	}
	got, err := s.Get("yeni", f1.ID)
	if err != nil || got.Project != "yeni" || got.Title != "kalan" {
		t.Fatalf("taşınan bulgu: %+v %v", got, err)
	}
	if _, err := s.Get("eski", f1.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("eski ad hâlâ var: %v", err)
	}
	tr, _ := s.Trash()
	if len(tr) != 1 || tr[0].Project != "yeni" {
		t.Fatalf("çöp taşınmadı: %+v", tr)
	}
	b, _ := os.ReadFile(cfg)
	if !strings.Contains(string(b), `"project": "yeni"`) || !strings.Contains(string(b), `"extra": 1`) {
		t.Fatalf(".evidence.json: %s", b)
	}
	if st, _ := os.Stat(cfg); st.Mode().Perm() != 0o644 {
		t.Fatalf("repo dosyasının izni değişti: %v", st.Mode().Perm())
	}
	if m, _ := s.ProjectMeta("yeni"); m.Repo != repo {
		t.Fatalf("project.json taşınmadı: %+v", m)
	}
	if f, err := s.Create("yeni", New{Title: "sonraki"}); err != nil || f.ID != 3 {
		t.Fatalf("numara sayacı taşınmadı: %+v %v", f, err)
	}
}

func TestRenameProjectRefuses(t *testing.T) {
	s := newStore(t)
	s.Create("a", New{Title: "x"})
	s.Create("b", New{Title: "y"})
	cases := []struct {
		old, name string
		want      error
	}{
		{"a", "b", ErrProjectExists},
		{"a", "a", ErrBadInput},
		{"a", "Kötü Ad", ErrBadProject},
		{"yok", "c", ErrNoProject},
	}
	for _, c := range cases {
		if _, err := s.RenameProject(c.old, c.name); !errors.Is(err, c.want) {
			t.Errorf("%s→%s: %v, beklenen %v", c.old, c.name, err, c.want)
		}
	}
	if all, _ := s.List("a"); len(all) != 1 {
		t.Fatal("reddedilen ad değiştirme veriyi bozdu")
	}
}

func TestRenameProjectRepoPointsElsewhere(t *testing.T) {
	s := newStore(t)
	s.Create("a", New{Title: "x"})
	repo := t.TempDir()
	cfg := filepath.Join(repo, ConfigFile)
	os.WriteFile(cfg, []byte(`{"project":"baska"}`), 0o644)
	s.SetProjectRepo("a", repo)
	res, err := s.RenameProject("a", "c")
	if err != nil || res.Config != "" || !strings.Contains(res.Warning, "başka bir projeyi") {
		t.Fatalf("%+v %v", res, err)
	}
	if b, _ := os.ReadFile(cfg); !strings.Contains(string(b), "baska") {
		t.Fatalf("başka projeyi gösteren dosya değişti: %s", b)
	}
}

func TestCreateProjectAndProbe(t *testing.T) {
	s := newStore(t)
	repo := filepath.Join(t.TempDir(), "Şifre App")
	os.MkdirAll(repo, 0o755)
	p, err := s.ProbeRepo(repo)
	if err != nil || p.Name != "sifre-app" || p.Source != "folder" || p.Exists {
		t.Fatalf("klasör adı: %+v %v", p, err)
	}
	os.WriteFile(filepath.Join(repo, ConfigFile), []byte(`{"project":"sifre"}`), 0o644)
	if p, _ = s.ProbeRepo(repo); p.Name != "sifre" || p.Source != "config" {
		t.Fatalf(".evidence.json: %+v", p)
	}
	if _, err := s.ProbeRepo("göreli"); !errors.Is(err, ErrBadInput) {
		t.Fatalf("göreli yol: %v", err)
	}
	if err := s.CreateProject("sifre", repo); err != nil {
		t.Fatal(err)
	}
	if ps, _ := s.Projects(); len(ps) != 1 || ps[0] != "sifre" {
		t.Fatalf("projeler: %v", ps)
	}
	if m, _ := s.ProjectMeta("sifre"); m.Repo != repo {
		t.Fatalf("klasör kaydedilmedi: %+v", m)
	}
	if p, _ = s.ProbeRepo(repo); !p.Exists {
		t.Fatal("var olan proje bildirilmeli")
	}
	if err := s.CreateProject("sifre", ""); !errors.Is(err, ErrProjectExists) {
		t.Fatalf("dolu ad: %v", err)
	}
	if err := s.CreateProject("Kötü", ""); !errors.Is(err, ErrBadProject) {
		t.Fatalf("geçersiz ad: %v", err)
	}
	if err := s.CreateProject("bos", filepath.Join(repo, "yok")); !errors.Is(err, ErrBadInput) {
		t.Fatalf("olmayan klasör: %v", err)
	}
	if ok, _ := s.projectExists("bos"); ok {
		t.Fatal("hatalı klasörle proje oluşmamalı")
	}
}
