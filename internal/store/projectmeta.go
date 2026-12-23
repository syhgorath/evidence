package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
)

// Proje bilgisi: <kök>/projects/<proje>/project.json. Bulgulardan ayrı, isteğe bağlı; yoksa boş sayılır.
const projectMetaFile = "project.json"

// ProjectMeta: projeye bağlı ayarlar.
type ProjectMeta struct {
	Repo string `json:"repo,omitempty"` // projenin klasörü (mutlak yol); yeniden adlandırmada .evidence.json güncellenir
}

// ProjectStats: projenin diskteki özeti (proje ayarları penceresi için).
type ProjectStats struct {
	Findings   int   `json:"findings"`
	Images     int   `json:"images"`
	Bytes      int64 `json:"bytes"`
	TrashItems int   `json:"trash_items"`
	TrashBytes int64 `json:"trash_bytes"`
}

// ErrNoProject: depoda böyle bir proje yok.
var ErrNoProject = errors.New("proje bulunamadı")

// ProjectMeta: project.json'ı okur (yoksa boş).
func (s *Store) ProjectMeta(project string) (ProjectMeta, error) {
	var m ProjectMeta
	dir, err := s.projectDir(project)
	if err != nil {
		return m, err
	}
	b, err := os.ReadFile(filepath.Join(dir, projectMetaFile))
	if errors.Is(err, os.ErrNotExist) {
		return m, nil
	}
	if err != nil {
		return m, err
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return m, fmt.Errorf("%s/%s bozuk: %w", project, projectMetaFile, err)
	}
	return m, nil
}

// SetProjectRepo: projenin klasörünü kaydeder; boş dize bağı kaldırır. Yol mutlak ve var olan bir klasör olmalı.
func (s *Store) SetProjectRepo(project, repo string) error {
	if repo != "" {
		if !filepath.IsAbs(repo) {
			return fmt.Errorf("%w: proje klasörü mutlak yol olmalı", ErrBadInput)
		}
		repo = filepath.Clean(repo)
		if st, err := os.Stat(repo); err != nil || !st.IsDir() {
			return fmt.Errorf("%w: %s bir klasör değil", ErrBadInput, repo)
		}
	}
	if ok, err := s.projectExists(project); err != nil || !ok {
		return errors.Join(ErrNoProject, err)
	}
	unlock, err := s.lock(project)
	if err != nil {
		return err
	}
	defer unlock()
	m, err := s.ProjectMeta(project)
	if err != nil {
		return err
	}
	m.Repo = repo
	return s.writeProjectMeta(project, m)
}

// EnsureProject: proje klasörünü (boşsa) oluşturur; proje kenar çubuğunda bulgusuz da görünür.
func (s *Store) EnsureProject(project string) error {
	dir, err := s.projectDir(project)
	if err != nil {
		return err
	}
	return os.MkdirAll(dir, 0o700)
}

func (s *Store) writeProjectMeta(project string, m ProjectMeta) error {
	dir, err := s.projectDir(project)
	if err != nil {
		return err
	}
	b, _ := json.MarshalIndent(m, "", "  ")
	return writeAtomic(filepath.Join(dir, projectMetaFile), append(b, '\n'))
}

func (s *Store) projectExists(project string) (bool, error) {
	dir, err := s.projectDir(project)
	if err != nil {
		return false, err
	}
	st, err := os.Stat(dir)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return err == nil && st.IsDir(), err
}

// ProjectStats: bulgu ve görsel sayısı, proje klasörünün ve çöpteki bulgularının boyutu.
func (s *Store) ProjectStats(project string) (ProjectStats, error) {
	var st ProjectStats
	dir, err := s.projectDir(project)
	if err != nil {
		return st, err
	}
	all, err := s.List(project)
	if err != nil {
		return st, err
	}
	st.Findings = len(all)
	for _, f := range all {
		st.Images += len(f.Images)
	}
	st.Bytes = dirSize(dir)
	tdir := filepath.Join(s.Root, "trash", project)
	ents, _ := os.ReadDir(tdir)
	for _, e := range ents {
		if _, err := strconv.Atoi(e.Name()); err == nil && e.IsDir() {
			st.TrashItems++
		}
	}
	st.TrashBytes = dirSize(tdir)
	return st, nil
}

// dirSize: klasördeki dosyaların toplam boyutu (okunamayanlar sayılmaz).
func dirSize(dir string) int64 {
	var n int64
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if info, err := d.Info(); err == nil {
				n += info.Size()
			}
		}
		return nil
	})
	return n
}

// ProjectProbe: klasör için önerilen proje adı (önce klasördeki .evidence.json, yoksa klasör adı).
type ProjectProbe struct {
	Name   string `json:"name"`
	Source string `json:"source"` // "config" (.evidence.json) | "folder"
	Exists bool   `json:"exists"` // bu adla proje zaten var
}

// ProbeRepo: klasörün proje adı önerisi; klasör yoksa ErrBadInput.
func (s *Store) ProbeRepo(repo string) (ProjectProbe, error) {
	var p ProjectProbe
	if !filepath.IsAbs(repo) {
		return p, fmt.Errorf("%w: proje klasörü mutlak yol olmalı", ErrBadInput)
	}
	if st, err := os.Stat(repo); err != nil || !st.IsDir() {
		return p, fmt.Errorf("%w: %s bir klasör değil", ErrBadInput, repo)
	}
	p.Name, p.Source = SlugFromName(filepath.Base(repo)), "folder"
	if b, err := os.ReadFile(filepath.Join(repo, ConfigFile)); err == nil {
		var c ProjectConfig
		if json.Unmarshal(b, &c) == nil && ValidProject(c.Project) {
			p.Name, p.Source = c.Project, "config"
		}
	}
	p.Exists, _ = s.projectExists(p.Name)
	return p, nil
}

// CreateProject: yeni (boş) proje; repo verilirse bağlı klasör olarak kaydedilir. Ad doluysa ErrProjectExists.
func (s *Store) CreateProject(name, repo string) error {
	if !ValidProject(name) {
		return ErrBadProject
	}
	if ok, err := s.projectExists(name); err != nil || ok {
		return errors.Join(ErrProjectExists, err)
	}
	if repo != "" {
		if _, err := s.ProbeRepo(repo); err != nil {
			return err
		}
	}
	if err := s.EnsureProject(name); err != nil {
		return err
	}
	if repo == "" {
		return nil
	}
	return s.SetProjectRepo(name, repo)
}
