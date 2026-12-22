package store

// Öncelik, etiket ve arşiv: bulgunun düzenleme dışı üst verisi.

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// Öncelikler; boş dize "normal" demektir (eski kayıtlar da böyledir).
const (
	PriorityHigh   = "high"
	PriorityNormal = ""
	PriorityLow    = "low"
)

const (
	maxTags   = 10
	maxTagLen = 24
)

// cleanPriority: "high", "normal"/"" ya da "low"; Türkçe karşılıklar da kabul edilir.
func cleanPriority(p string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "high", "yuksek", "yüksek":
		return PriorityHigh, nil
	case "", "normal":
		return PriorityNormal, nil
	case "low", "dusuk", "düşük":
		return PriorityLow, nil
	}
	return "", fmt.Errorf("%w: öncelik high, normal ya da low olmalı", ErrBadInput)
}

// PriorityRank: sıralama için (yüksek önce).
func PriorityRank(p string) int {
	switch p {
	case PriorityHigh:
		return 0
	case PriorityLow:
		return 2
	}
	return 1
}

// cleanTags: küçük harf, harf/rakam/-/_, en çok 24 karakter ve 10 etiket; yinelenenler atılır, sıra korunur.
func cleanTags(in []string) ([]string, error) {
	var out []string
	seen := map[string]bool{}
	for _, raw := range in {
		t := strings.Trim(Fold(strings.TrimSpace(raw)), "#")
		if t == "" || seen[t] {
			continue
		}
		if len([]rune(t)) > maxTagLen || strings.IndexFunc(t, badTagRune) >= 0 {
			return nil, fmt.Errorf("%w: etiket %q (harf, rakam, - ve _; en çok %d karakter)", ErrBadInput, raw, maxTagLen)
		}
		seen[t] = true
		out = append(out, t)
	}
	if len(out) > maxTags {
		return nil, fmt.Errorf("%w: en çok %d etiket", ErrBadInput, maxTags)
	}
	return out, nil
}

func badTagRune(r rune) bool {
	return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '_'
}

// IsClosed: doğrulanmış ya da yapılmayacak.
func IsClosed(status string) bool { return status == StatusVerified || status == StatusWontFix }

// SetArchived: kapanmış bulguyu arşive alır ya da arşivden çıkarır.
func (s *Store) SetArchived(project string, id int, by string, archived bool) (*Finding, error) {
	return s.mutate(project, id, by, func(_ string, f *Finding) (string, error) {
		if f.Archived == archived {
			return "", nil
		}
		if archived && !IsClosed(f.Status) {
			return "", fmt.Errorf("%w: yalnız kapanmış (doğrulandı / yapılmayacak) bulgu arşivlenir", ErrBadInput)
		}
		f.Archived = archived
		if archived {
			return "arşivlendi", nil
		}
		return "arşivden çıkarıldı", nil
	})
}

// ArchiveClosed: projedeki arşivlenmemiş tüm kapanmış bulguları arşive alır; sayısını döner.
func (s *Store) ArchiveClosed(project string) (int, error) {
	list, err := s.List(project, StatusVerified, StatusWontFix)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, f := range list {
		if f.Archived {
			continue
		}
		if _, err := s.SetArchived(project, f.ID, ByUser, true); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// Filters: Query'nin kabul ettiği süzgeçler (durum adları da geçerlidir).
const (
	FilterActive   = "active"   // açık + çalışılıyor (varsayılan)
	FilterAll      = "all"      // arşivlenmemiş hepsi
	FilterArchived = "archived" // yalnız arşiv
)

// Query: süzgece göre bulgular, numara sırasıyla. Arşivlenmiş bulgular yalnız "archived" süzgecinde görünür.
func (s *Store) Query(project, filter string) ([]*Finding, error) {
	var statuses []string
	switch filter {
	case "", FilterActive:
		statuses = []string{StatusOpen, StatusInProgress}
	case FilterAll, FilterArchived:
	default:
		if !ValidStatus(filter) {
			return nil, fmt.Errorf("%w: bilinmeyen süzgeç %q", ErrBadInput, filter)
		}
		statuses = []string{filter}
	}
	list, err := s.List(project, statuses...)
	if err != nil {
		return nil, err
	}
	want := filter == FilterArchived
	out := make([]*Finding, 0, len(list))
	for _, f := range list {
		if f.Archived == want {
			out = append(out, f)
		}
	}
	return out, nil
}

var commitRe = regexp.MustCompile(`^[0-9a-f]{7,40}$`)

const maxFiles = 30

// cleanExtra: dosya adları temizlenir (en çok 30, her biri 300 karakter), commit 7-40 haneli onaltılık olmalı.
func cleanExtra(e EventExtra) (EventExtra, error) {
	var out EventExtra
	seen := map[string]bool{}
	for _, f := range e.Files {
		f = strings.Join(strings.Fields(clean(f, 300)), " ")
		if f == "" || seen[f] {
			continue
		}
		seen[f] = true
		out.Files = append(out.Files, f)
	}
	if len(out.Files) > maxFiles {
		return out, fmt.Errorf("%w: en çok %d dosya", ErrBadInput, maxFiles)
	}
	out.Commit = strings.ToLower(strings.TrimSpace(e.Commit))
	if out.Commit != "" && !commitRe.MatchString(out.Commit) {
		return out, fmt.Errorf("%w: commit 7-40 haneli onaltılık SHA olmalı", ErrBadInput)
	}
	return out, nil
}
