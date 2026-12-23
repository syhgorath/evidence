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
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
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
	Files  []string  `json:"files,omitempty"`  // düzeltmede değişen dosyalar (AI bildirir)
	Commit string    `json:"commit,omitempty"` // düzeltmenin commit'i (kısa ya da tam SHA)
}

// EventExtra: durum değişikliğine eklenebilen isteğe bağlı bilgiler.
type EventExtra struct {
	Files  []string
	Commit string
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
	Source      string            `json:"source"`             // user | ai
	Priority    string            `json:"priority,omitempty"` // high | low; boş = normal
	Tags        []string          `json:"tags,omitempty"`
	Archived    bool              `json:"archived,omitempty"` // yalnız kapanmış bulgu; listelerde ayrı durur
	XRay        *XRay             `json:"xray,omitempty"`     // ekran görüntüsünün altındaki yapı (bkz. xray.go)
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
	Priority    string
	Tags        []string
	XRay        *XRay
	Images      []Image
}

// Image: eklenecek görsel (içerik ve uzantı).
type Image struct {
	Data []byte
	Ext  string // .png | .jpg
}

// Store: kök klasördeki depo.
type Store struct {
	Root  string
	now   func() time.Time
	cfgMu sync.Mutex // config.json oku-değiştir-yaz (arayüz tercihleri art arda gelebilir)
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

// validateNew: oluşturma girdisini kilit almadan önce denetler ve temizlenmiş halini döner.
func validateNew(in New) (New, error) {
	out := in
	out.Title = cleanTitle(in.Title)
	if out.Title == "" {
		return out, fmt.Errorf("%w: başlık gerekli", ErrBadInput)
	}
	if len(in.Images) > maxShots {
		return out, fmt.Errorf("%w: en çok %d görsel", ErrBadInput, maxShots)
	}
	var err error
	if out.Context, err = cleanContext(in.Context); err != nil {
		return out, err
	}
	if out.Priority, err = cleanPriority(in.Priority); err != nil {
		return out, err
	}
	if out.Tags, err = cleanTags(in.Tags); err != nil {
		return out, err
	}
	if out.XRay, err = SanitizeXRay(in.XRay); err != nil {
		return out, err
	}
	for _, img := range in.Images {
		if _, err := imageExt(img); err != nil {
			return out, err
		}
	}
	return out, nil
}

// Create: yeni bulgu (durum open).
func (s *Store) Create(project string, in New) (*Finding, error) {
	in, err := validateNew(in)
	if err != nil {
		return nil, err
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
		ID: id, Project: project, Title: in.Title,
		Description: clean(in.Description, maxText),
		Expected:    clean(in.Expected, maxText),
		Steps:       clean(in.Steps, maxText),
		Context:     in.Context, Status: StatusOpen, Source: src,
		Priority: in.Priority, Tags: in.Tags, XRay: in.XRay,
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

// Update: durum ve/veya not ekler. status boşsa yalnız not eklenir.
func (s *Store) Update(project string, id int, by, status, note string) (*Finding, error) {
	return s.UpdateWith(project, id, by, status, note, EventExtra{})
}

// UpdateWith: Update + değişen dosyalar ve commit (ör. AI "düzeltildi" derken).
func (s *Store) UpdateWith(project string, id int, by, status, note string, extra EventExtra) (*Finding, error) {
	extra, err := cleanExtra(extra)
	if err != nil {
		return nil, err
	}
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
		if !IsClosed(status) {
			f.Archived = false // yeniden açılan bulgu arşivde kalmaz
		}
	}
	f.UpdatedAt = now
	f.History = append(f.History, Event{At: now, By: by, Status: status, Note: note, Files: extra.Files, Commit: extra.Commit})
	if err := s.save(fdir, f); err != nil {
		return nil, err
	}
	return f, nil
}
