package store

// Okuma: tek bulgu, liste, projeler ve görsel dosyaları.

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
)

func (s *Store) findingDir(project string, id int) (string, error) {
	dir, err := s.projectDir(project)
	if err != nil {
		return "", err
	}
	if id <= 0 {
		return "", ErrNotFound
	}
	return filepath.Join(dir, strconv.Itoa(id)), nil
}

// Get: tek bulgu.
func (s *Store) Get(project string, id int) (*Finding, error) {
	fdir, err := s.findingDir(project, id)
	if err != nil {
		return nil, err
	}
	return readFinding(fdir)
}

// ImagePath: bulgunun görselinin tam yolu (adı listede olmalı; yol dışına çıkılamaz).
func (s *Store) ImagePath(f *Finding, name string) (string, error) {
	for _, n := range f.Images {
		if n == name {
			fdir, err := s.findingDir(f.Project, f.ID)
			if err != nil {
				return "", err
			}
			return filepath.Join(fdir, filepath.Base(n)), nil
		}
	}
	return "", ErrNotFound
}

// ReadImage: görselin baytları.
func (s *Store) ReadImage(f *Finding, name string) ([]byte, error) {
	p, err := s.ImagePath(f, name)
	if err != nil {
		return nil, err
	}
	fh, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer fh.Close()
	return io.ReadAll(io.LimitReader(fh, maxImage+1))
}

// List: projedeki bulgular, no sırasıyla. statuses boşsa hepsi.
func (s *Store) List(project string, statuses ...string) ([]*Finding, error) {
	dir, err := s.projectDir(project)
	if err != nil {
		return nil, err
	}
	ents, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	want := map[string]bool{}
	for _, st := range statuses {
		want[st] = true
	}
	var out []*Finding
	for _, e := range ents {
		if _, err := strconv.Atoi(e.Name()); err != nil || !e.IsDir() {
			continue
		}
		f, err := readFinding(filepath.Join(dir, e.Name()))
		if err != nil {
			continue // bozuk kayıt listeyi düşürmesin
		}
		if len(want) == 0 || want[f.Status] {
			out = append(out, f)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// Projects: depodaki proje adları.
func (s *Store) Projects() ([]string, error) {
	ents, err := os.ReadDir(filepath.Join(s.Root, "projects"))
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range ents {
		if e.IsDir() && ValidProject(e.Name()) {
			out = append(out, e.Name())
		}
	}
	return out, nil
}
