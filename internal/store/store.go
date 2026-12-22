// Package store: bulgu kayıt deposu. Dış bağımlılık yok; her bulgu bir klasördür:
//
//	<kök>/projects/<proje>/<no>/finding.json
//	<kök>/projects/<proje>/<no>/shot-1.png ...
//
// Yazmalar geçici dosya + rename ile atomiktir; aynı projede eşzamanlı yazanlar
// proje klasöründeki .lock dosyası üzerinden sıraya girer (flock).
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Durumlar. Akış: open → in_progress → fixed → verified. fixed'ten reopen ile open'a dönülür.
const (
	StatusOpen       = "open"
	StatusInProgress = "in_progress"
	StatusFixed      = "fixed"
	StatusVerified   = "verified"
	StatusWontFix    = "wontfix"
)

var Statuses = []string{StatusOpen, StatusInProgress, StatusFixed, StatusVerified, StatusWontFix}

// Kim yaptı: kullanıcı ya da AI. AI hiçbir zaman verified/wontfix yazamaz (MCP katmanı zorlar).
const (
	ByUser = "user"
	ByAI   = "ai"
)

const (
	maxTitle = 200
	maxText  = 20000
	maxNote  = 4000
	maxImage = 20 << 20 // 20 MiB
	maxShots = 10
)

var (
	projectRe = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,39}$`)
	ctxKeyRe  = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_.-]{0,39}$`)
)

var (
	ErrNotFound   = errors.New("bulgu bulunamadı")
	ErrBadProject = errors.New("geçersiz proje adı (küçük harf, rakam, . _ -; en çok 40)")
	ErrBadInput   = errors.New("geçersiz girdi")
)

// Event: bulgunun geçmişindeki tek satır.
type Event struct {
	At     time.Time `json:"at"`
	By     string    `json:"by"`
	Status string    `json:"status,omitempty"` // boşsa yalnız not
	Note   string    `json:"note,omitempty"`
}

// Finding: tek bir kayıt.
type Finding struct {
	ID          int               `json:"id"`
	Project     string            `json:"project"`
	Title       string            `json:"title"`
	Description string            `json:"description,omitempty"`
	Expected    string            `json:"expected,omitempty"`
	Steps       string            `json:"steps,omitempty"`
	Context     map[string]string `json:"context,omitempty"` // ekran, url, sürüm, konsol...
	Status      string            `json:"status"`
	Source      string            `json:"source"` // user | ai
	Images      []string          `json:"images,omitempty"`
	NextShot    int               `json:"next_shot,omitempty"` // sonraki görsel numarası: adlar hiç yinelenmez (önbellek güvenliği)
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	History     []Event           `json:"history"`
}

// New: oluşturma girdisi.
type New struct {
	Title       string
	Description string
	Expected    string
	Steps       string
	Context     map[string]string
	Source      string
	Images      []Image
}

// Image: eklenecek görsel (içerik ve uzantı).
type Image struct {
	Data []byte
	Ext  string // .png | .jpg
}

// Store: kök klasördeki depo.
type Store struct {
	Root string
	now  func() time.Time
}

// Format: bu sürümün yazdığı depo biçimi. Biçim değişirse artırılır ve Open eski biçimi taşır;
// daha yeni biçimli bir depo, onu bozmamak için açılmaz.
const Format = 1

const metaFile = "store.json"

type storeMeta struct {
	Format int `json:"format"`
}

// ErrNewerFormat: depo daha yeni bir evidence sürümüyle oluşturulmuş.
var ErrNewerFormat = errors.New("depo daha yeni bir evidence sürümüyle oluşturulmuş; evidence'ı güncelleyin")

// Open: kökü (yoksa) oluşturur ve biçimini denetler.
func Open(root string) (*Store, error) {
	if root == "" {
		return nil, errors.New("depo kökü boş")
	}
	if err := os.MkdirAll(filepath.Join(root, "projects"), 0o700); err != nil {
		return nil, err
	}
	mp := filepath.Join(root, metaFile)
	b, err := os.ReadFile(mp)
	switch {
	case errors.Is(err, os.ErrNotExist):
		mb, _ := json.Marshal(storeMeta{Format: Format})
		if err := writeAtomic(mp, append(mb, '\n')); err != nil {
			return nil, err
		}
	case err != nil:
		return nil, err
	default:
		var m storeMeta
		if err := json.Unmarshal(b, &m); err != nil || m.Format < 1 {
			return nil, fmt.Errorf("%s bozuk", mp)
		}
		if m.Format > Format {
			return nil, fmt.Errorf("%w (depo biçimi %d, desteklenen %d)", ErrNewerFormat, m.Format, Format)
		}
	}
	return &Store{Root: root, now: func() time.Time { return time.Now().UTC().Truncate(time.Second) }}, nil
}

// DefaultRoot: EVIDENCE_HOME, yoksa ~/Library/Application Support/evidence (macOS) / os.UserConfigDir()/evidence.
func DefaultRoot() (string, error) {
	if v := strings.TrimSpace(os.Getenv("EVIDENCE_HOME")); v != "" {
		return v, nil
	}
	d, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "evidence"), nil
}

// ValidProject: proje adı kuralı.
func ValidProject(p string) bool { return projectRe.MatchString(p) }

// ValidStatus: bilinen durum mu.
func ValidStatus(s string) bool {
	for _, x := range Statuses {
		if x == s {
			return true
		}
	}
	return false
}

func (s *Store) projectDir(project string) (string, error) {
	if !ValidProject(project) {
		return "", ErrBadProject
	}
	return filepath.Join(s.Root, "projects", project), nil
}

// lock: proje klasöründe özel kilit; dönen fonksiyon kilidi bırakır.
func (s *Store) lock(project string) (func(), error) {
	dir, err := s.projectDir(project)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(dir, ".lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		f.Close()
		return nil, err
	}
	return func() { _ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN); f.Close() }, nil
}

func clean(s string, max int) string {
	s = strings.TrimSpace(strings.ToValidUTF8(s, "�"))
	s = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, s)
	if r := []rune(s); len(r) > max {
		s = string(r[:max])
	}
	return s
}

func cleanTitle(s string) string {
	return strings.Join(strings.Fields(clean(s, maxTitle)), " ")
}

func cleanContext(in map[string]string) (map[string]string, error) {
	if len(in) == 0 {
		return nil, nil
	}
	if len(in) > 30 {
		return nil, fmt.Errorf("%w: bağlamda en çok 30 alan olabilir", ErrBadInput)
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		if !ctxKeyRe.MatchString(k) {
			return nil, fmt.Errorf("%w: bağlam anahtarı %q", ErrBadInput, k)
		}
		out[k] = clean(v, maxText)
	}
	return out, nil
}

func imageExt(img Image) (string, error) {
	if len(img.Data) == 0 || len(img.Data) > maxImage {
		return "", fmt.Errorf("%w: görsel boş ya da 20 MiB'den büyük", ErrBadInput)
	}
	switch {
	case len(img.Data) > 8 && string(img.Data[:8]) == "\x89PNG\r\n\x1a\n":
		return ".png", nil
	case len(img.Data) > 3 && img.Data[0] == 0xFF && img.Data[1] == 0xD8 && img.Data[2] == 0xFF:
		return ".jpg", nil
	}
	return "", fmt.Errorf("%w: yalnız PNG ve JPEG desteklenir", ErrBadInput)
}

// writeAtomic: geçici dosya + fsync + rename.
func writeAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(name, 0o600); err != nil {
		return err
	}
	return os.Rename(name, path)
}

// nextID: proje kilidi altında çağrılır. Klasörlerdeki en büyük numara ile .next sayacının büyüğü;
// sayaç, çöpe atılan bulgunun numarasının yeniden verilmesini (geri alırken çakışmayı) önler.
func (s *Store) nextID(dir string) (int, error) {
	ents, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return 0, err
	}
	next := 1
	for _, e := range ents {
		if n, err := strconv.Atoi(e.Name()); err == nil && e.IsDir() && n >= next {
			next = n + 1
		}
	}
	if b, err := os.ReadFile(filepath.Join(dir, ".next")); err == nil {
		if n, err := strconv.Atoi(strings.TrimSpace(string(b))); err == nil && n > next {
			next = n
		}
	}
	return next, nil
}

func writeNext(dir string, next int) error {
	return writeAtomic(filepath.Join(dir, ".next"), []byte(strconv.Itoa(next)+"\n"))
}

// shotNumber: "shot-12.png" → 12.
func shotNumber(name string) int {
	base := strings.TrimSuffix(strings.TrimSuffix(name, ".png"), ".jpg")
	n, err := strconv.Atoi(strings.TrimPrefix(base, "shot-"))
	if err != nil || !strings.HasPrefix(base, "shot-") {
		return 0
	}
	return n
}

// writeShots: görselleri bulgunun klasörüne yeni (hiç kullanılmamış) adlarla yazar, adları döner.
func writeShots(fdir string, f *Finding, imgs []Image) ([]string, error) {
	next := f.NextShot
	for _, n := range f.Images {
		if k := shotNumber(n); k >= next {
			next = k + 1
		}
	}
	if next < 1 {
		next = 1
	}
	var names []string
	for _, img := range imgs {
		ext, err := imageExt(img)
		if err != nil {
			return names, err
		}
		name := fmt.Sprintf("shot-%d%s", next, ext)
		if err := writeAtomic(filepath.Join(fdir, name), img.Data); err != nil {
			return names, err
		}
		names = append(names, name)
		next++
	}
	f.NextShot = next
	return names, nil
}

// Create: yeni bulgu (durum open).
func (s *Store) Create(project string, in New) (*Finding, error) {
	title := cleanTitle(in.Title)
	if title == "" {
		return nil, fmt.Errorf("%w: başlık gerekli", ErrBadInput)
	}
	if len(in.Images) > maxShots {
		return nil, fmt.Errorf("%w: en çok %d görsel", ErrBadInput, maxShots)
	}
	ctx, err := cleanContext(in.Context)
	if err != nil {
		return nil, err
	}
	for _, img := range in.Images {
		if _, err := imageExt(img); err != nil {
			return nil, err
		}
	}
	src := in.Source
	if src != ByAI {
		src = ByUser
	}
	unlock, err := s.lock(project)
	if err != nil {
		return nil, err
	}
	defer unlock()
	dir, _ := s.projectDir(project)
	id, err := s.nextID(dir)
	if err != nil {
		return nil, err
	}
	fdir := filepath.Join(dir, strconv.Itoa(id))
	if err := os.Mkdir(fdir, 0o700); err != nil {
		return nil, err
	}
	if err := writeNext(dir, id+1); err != nil {
		os.RemoveAll(fdir)
		return nil, err
	}
	now := s.now()
	f := &Finding{
		ID: id, Project: project, Title: title,
		Description: clean(in.Description, maxText),
		Expected:    clean(in.Expected, maxText),
		Steps:       clean(in.Steps, maxText),
		Context:     ctx, Status: StatusOpen, Source: src,
		CreatedAt: now, UpdatedAt: now,
		History: []Event{{At: now, By: src, Status: StatusOpen, Note: "oluşturuldu"}},
	}
	names, err := writeShots(fdir, f, in.Images)
	if err != nil {
		os.RemoveAll(fdir)
		return nil, err
	}
	f.Images = names
	if err := s.save(fdir, f); err != nil {
		os.RemoveAll(fdir)
		return nil, err
	}
	return f, nil
}

func (s *Store) save(fdir string, f *Finding) error {
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(filepath.Join(fdir, "finding.json"), append(b, '\n'))
}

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

func readFinding(fdir string) (*Finding, error) {
	b, err := os.ReadFile(filepath.Join(fdir, "finding.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	var f Finding
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s bozuk: %w", fdir, err)
	}
	return &f, nil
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

// Update: durum ve/veya not ekler. status boşsa yalnız not eklenir.
func (s *Store) Update(project string, id int, by, status, note string) (*Finding, error) {
	if status != "" && !ValidStatus(status) {
		return nil, fmt.Errorf("%w: bilinmeyen durum %q", ErrBadInput, status)
	}
	note = clean(note, maxNote)
	if status == "" && note == "" {
		return nil, fmt.Errorf("%w: durum ya da not gerekli", ErrBadInput)
	}
	if by != ByAI {
		by = ByUser
	}
	unlock, err := s.lock(project)
	if err != nil {
		return nil, err
	}
	defer unlock()
	fdir, err := s.findingDir(project, id)
	if err != nil {
		return nil, err
	}
	f, err := readFinding(fdir)
	if err != nil {
		return nil, err
	}
	now := s.now()
	if status == f.Status {
		status = "" // aynı durum tekrar yazılmasın, not kalsın
		if note == "" {
			return f, nil
		}
	}
	if status != "" {
		f.Status = status
	}
	f.UpdatedAt = now
	f.History = append(f.History, Event{At: now, By: by, Status: status, Note: note})
	if err := s.save(fdir, f); err != nil {
		return nil, err
	}
	return f, nil
}
