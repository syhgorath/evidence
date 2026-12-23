package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

// ErrProjectExists: yeni ad zaten kullanılıyor (birleştirme yapılmaz).
var ErrProjectExists = errors.New("bu adla bir proje zaten var")

// RenameResult: yeniden adlandırmanın depo dışındaki etkisi.
type RenameResult struct {
	Project string `json:"project"`
	Config  string `json:"config,omitempty"`  // güncellenen .evidence.json (bağlı klasörde)
	Warning string `json:"warning,omitempty"` // bağlı klasör güncellenemediyse nedeni
}

// RenameProject: projeyi (bulgular, çöpteki bulguları, project.json) yeni ada taşır. Bulguların "project" alanı
// yenilenir; bağlı klasördeki .evidence.json eski adı gösteriyorsa yeni ada yazılır. Yeni ad doluysa reddedilir.
func (s *Store) RenameProject(old, name string) (RenameResult, error) {
	res := RenameResult{Project: name}
	if !ValidProject(old) || !ValidProject(name) {
		return res, ErrBadProject
	}
	if old == name {
		return res, fmt.Errorf("%w: yeni ad eskisiyle aynı", ErrBadInput)
	}
	if ok, err := s.projectExists(old); err != nil || !ok {
		return res, errors.Join(ErrNoProject, err)
	}
	newDir, _ := s.projectDir(name)
	oldTrash, newTrash := filepath.Join(s.Root, "trash", old), filepath.Join(s.Root, "trash", name)
	for _, p := range []string{newDir, newTrash} {
		if _, err := os.Stat(p); !errors.Is(err, os.ErrNotExist) {
			return res, ErrProjectExists
		}
	}
	unlock, err := s.lock(old)
	if err != nil {
		return res, err
	}
	defer unlock()
	meta, err := s.ProjectMeta(old)
	if err != nil {
		return res, err
	}
	oldDir, _ := s.projectDir(old)
	if err := retagFindings(oldDir, name); err != nil {
		return res, err
	}
	if err := os.Rename(oldDir, newDir); err != nil {
		return res, err
	}
	if _, err := os.Stat(oldTrash); err == nil {
		if err := retagFindings(oldTrash, name); err != nil {
			return res, err
		}
		if err := os.Rename(oldTrash, newTrash); err != nil {
			return res, err
		}
	}
	res.Config, res.Warning = relinkRepo(meta.Repo, old, name)
	return res, nil
}

// retagFindings: klasördeki her bulgunun project alanını yazar.
func retagFindings(dir, project string) error {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range ents {
		if _, err := strconv.Atoi(e.Name()); err != nil || !e.IsDir() {
			continue
		}
		fdir := filepath.Join(dir, e.Name())
		f, err := readFinding(fdir)
		if err != nil {
			continue // bozuk kayıt taşımayı durdurmasın; klasörüyle birlikte taşınır
		}
		f.Project = project
		b, _ := json.MarshalIndent(f, "", "  ")
		if err := writeAtomic(filepath.Join(fdir, "finding.json"), append(b, '\n')); err != nil {
			return err
		}
	}
	return nil
}

// relinkRepo: bağlı klasördeki .evidence.json eski adı gösteriyorsa yeni adı yazar. Başka adı gösteriyorsa dokunmaz.
func relinkRepo(repo, old, name string) (string, string) {
	if repo == "" {
		return "", ""
	}
	p := filepath.Join(repo, ConfigFile)
	b, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return "", "bağlı klasörde " + ConfigFile + " yok; AI bu klasörde projeyi klasör adından bulur"
	}
	if err != nil {
		return "", p + " okunamadı: " + err.Error()
	}
	var c map[string]any
	if err := json.Unmarshal(b, &c); err != nil {
		return "", p + " bozuk; elle düzeltin"
	}
	if c["project"] != old {
		return "", fmt.Sprintf("%s başka bir projeyi gösteriyor (%v); değiştirilmedi", p, c["project"])
	}
	c["project"] = name // dosyadaki diğer alanlar korunur
	out, _ := json.MarshalIndent(c, "", "  ")
	mode := os.FileMode(0o644)
	if st, err := os.Stat(p); err == nil {
		mode = st.Mode().Perm()
	}
	if err := writeAtomic(p, append(out, '\n')); err != nil {
		return "", p + " yazılamadı: " + err.Error()
	}
	_ = os.Chmod(p, mode) // repo dosyası: izni eskisi gibi kalsın (writeAtomic 0600 yazar)
	return p, ""
}
