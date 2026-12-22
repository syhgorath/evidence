package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Çöp: silinen bulgu klasörü <kök>/trash/<proje>/<no>/ altına taşınır (aynı dosya sisteminde rename).
// Numara sayacı (.next) sayesinde aynı numara yeni bulguya verilmez; geri alma çakışmaz.
// Kalıcı silme yalnız çöpten yapılır.

const deletedFile = ".deleted" // silinme zamanı (RFC3339)

// TrashItem: çöpteki bulgu özeti.
type TrashItem struct {
	Project   string    `json:"project"`
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	Images    int       `json:"images"`
	DeletedAt time.Time `json:"deleted_at"`
}

func (s *Store) trashDir(project string, id int) (string, error) {
	if !ValidProject(project) {
		return "", ErrBadProject
	}
	if id <= 0 {
		return "", ErrNotFound
	}
	return filepath.Join(s.Root, "trash", project, strconv.Itoa(id)), nil
}

// Delete: bulguyu çöpe taşır.
func (s *Store) Delete(project string, id int) error {
	unlock, err := s.lock(project)
	if err != nil {
		return err
	}
	defer unlock()
	fdir, err := s.findingDir(project, id)
	if err != nil {
		return err
	}
	if _, err := readFinding(fdir); err != nil {
		return err
	}
	tdir, _ := s.trashDir(project, id)
	if _, err := os.Stat(tdir); err == nil {
		return fmt.Errorf("çöpte aynı numaralı bulgu var (#%d); önce onu kalıcı silin", id)
	}
	if err := os.MkdirAll(filepath.Dir(tdir), 0o700); err != nil {
		return err
	}
	// Sayacı taşımadan önce kaydet: klasör hâlâ yerinde olduğu için tarama bu numarayı sayar
	// (eski depolarda .next olmayabilir).
	dir, _ := s.projectDir(project)
	next, err := s.nextID(dir)
	if err != nil {
		return err
	}
	if err := writeNext(dir, next); err != nil {
		return err
	}
	if err := os.Rename(fdir, tdir); err != nil {
		return err
	}
	return writeAtomic(filepath.Join(tdir, deletedFile), []byte(s.now().Format(time.RFC3339)+"\n"))
}

// Trash: çöpteki bulgular, en son silinen önce.
func (s *Store) Trash() ([]TrashItem, error) {
	root := filepath.Join(s.Root, "trash")
	projects, err := os.ReadDir(root)
	if errors.Is(err, os.ErrNotExist) {
		return []TrashItem{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := []TrashItem{}
	for _, p := range projects {
		if !p.IsDir() || !ValidProject(p.Name()) {
			continue
		}
		ents, _ := os.ReadDir(filepath.Join(root, p.Name()))
		for _, e := range ents {
			id, err := strconv.Atoi(e.Name())
			if err != nil || !e.IsDir() {
				continue
			}
			tdir := filepath.Join(root, p.Name(), e.Name())
			f, err := readFinding(tdir)
			if err != nil {
				continue
			}
			it := TrashItem{Project: p.Name(), ID: id, Title: f.Title, Status: f.Status, Images: len(f.Images)}
			if b, err := os.ReadFile(filepath.Join(tdir, deletedFile)); err == nil {
				it.DeletedAt, _ = time.Parse(time.RFC3339, strings.TrimSpace(string(b)))
			}
			out = append(out, it)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].DeletedAt.After(out[j].DeletedAt) })
	return out, nil
}

// Restore: çöpten geri alır; geçmişe yazar.
func (s *Store) Restore(project string, id int) (*Finding, error) {
	unlock, err := s.lock(project)
	if err != nil {
		return nil, err
	}
	defer unlock()
	tdir, err := s.trashDir(project, id)
	if err != nil {
		return nil, err
	}
	f, err := readFinding(tdir)
	if err != nil {
		return nil, err
	}
	fdir, _ := s.findingDir(project, id)
	if _, err := os.Stat(fdir); err == nil {
		return nil, fmt.Errorf("projede aynı numaralı bulgu var (#%d)", id)
	}
	if err := os.Rename(tdir, fdir); err != nil {
		return nil, err
	}
	os.Remove(filepath.Join(fdir, deletedFile))
	now := s.now()
	f.UpdatedAt = now
	f.History = append(f.History, Event{At: now, By: ByUser, Note: "çöpten geri alındı"})
	if err := s.save(fdir, f); err != nil {
		return nil, err
	}
	return f, nil
}

// Purge: çöpteki bulguyu kalıcı siler (geri alınamaz).
func (s *Store) Purge(project string, id int) error {
	unlock, err := s.lock(project)
	if err != nil {
		return err
	}
	defer unlock()
	tdir, err := s.trashDir(project, id)
	if err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(tdir, "finding.json")); err != nil {
		return ErrNotFound
	}
	return os.RemoveAll(tdir)
}

// PurgeAll: çöpü boşaltır; silinen bulgu sayısını döner.
func (s *Store) PurgeAll() (int, error) {
	items, err := s.Trash()
	if err != nil {
		return 0, err
	}
	n := 0
	for _, it := range items {
		if err := s.Purge(it.Project, it.ID); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// Fold: arama için metni katlar (Türkçe büyük/küçük harf, ı/i, İ/i, ş/s gibi aksanlar eşlenmez).
func Fold(s string) string {
	s = strings.ToLowerSpecial(unicode.TurkishCase, s)
	return strings.ReplaceAll(s, "ı", "i")
}

// Match: sorgudaki her sözcük bulgunun başlık, metin, bağlam, etiket ya da notlarında geçiyorsa true.
// "#12" bulgu numarasıyla eşleşir.
func Match(f *Finding, query string) bool {
	words := strings.Fields(Fold(query))
	if len(words) == 0 {
		return true
	}
	var b strings.Builder
	for _, v := range []string{f.Title, f.Description, f.Expected, f.Steps} {
		b.WriteString(v)
		b.WriteByte('\n')
	}
	for k, v := range f.Context {
		b.WriteString(k + "=" + v + "\n")
	}
	for _, e := range f.History {
		b.WriteString(e.Note)
		b.WriteByte('\n')
	}
	b.WriteString(strings.Join(f.Tags, " "))
	hay := Fold(b.String())
	for _, w := range words {
		if strings.HasPrefix(w, "#") {
			if n, err := strconv.Atoi(w[1:]); err == nil {
				if n != f.ID {
					return false
				}
				continue
			}
		}
		if !strings.Contains(hay, w) {
			return false
		}
	}
	return true
}
