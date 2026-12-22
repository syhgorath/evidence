package store

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Patch: düzenleme girdisi; nil alan değişmez. Context verilirse tümüyle değiştirilir.
type Patch struct {
	Title       *string
	Description *string
	Expected    *string
	Steps       *string
	Context     map[string]string
	SetContext  bool
	Priority    *string
	Tags        *[]string
}

// mutate: proje kilidi altında bulguyu okur, fn ile değiştirir, kaydeder. fn'in döndürdüğü not
// boşsa (değişiklik yok) kayıt yapılmaz.
func (s *Store) mutate(project string, id int, by string, fn func(fdir string, f *Finding) (string, error)) (*Finding, error) {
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
	note, err := fn(fdir, f)
	if err != nil {
		return nil, err
	}
	if note == "" {
		return f, nil
	}
	now := s.now()
	f.UpdatedAt = now
	f.History = append(f.History, Event{At: now, By: by, Note: note})
	if err := s.save(fdir, f); err != nil {
		return nil, err
	}
	return f, nil
}

// Edit: metin alanlarını ve bağlamı düzenler; geçmişe hangi alanların değiştiği yazılır.
func (s *Store) Edit(project string, id int, by string, p Patch) (*Finding, error) {
	ctx, meta, err := cleanPatch(p)
	if err != nil {
		return nil, err
	}
	return s.mutate(project, id, by, func(_ string, f *Finding) (string, error) {
		var changed []string
		set := func(label string, dst *string, src *string, clean func(string) string) error {
			if src == nil {
				return nil
			}
			v := clean(*src)
			if v != *dst {
				*dst = v
				changed = append(changed, label)
			}
			return nil
		}
		if p.Title != nil && cleanTitle(*p.Title) == "" {
			return "", fmt.Errorf("%w: başlık boş olamaz", ErrBadInput)
		}
		text := func(v string) string { return clean(v, maxText) }
		set("başlık", &f.Title, p.Title, cleanTitle)
		set("açıklama", &f.Description, p.Description, text)
		set("beklenen", &f.Expected, p.Expected, text)
		set("adımlar", &f.Steps, p.Steps, text)
		if p.SetContext && !sameContext(f.Context, ctx) {
			f.Context = ctx
			changed = append(changed, "bağlam")
		}
		changed = append(changed, applyMeta(f, p, meta)...)
		if len(changed) == 0 {
			return "", nil
		}
		return "düzenlendi: " + strings.Join(changed, ", "), nil
	})
}

// patchMeta: temizlenmiş öncelik ve etiketler.
type patchMeta struct {
	priority string
	tags     []string
}

func cleanPatch(p Patch) (map[string]string, patchMeta, error) {
	var ctx map[string]string
	var m patchMeta
	var err error
	if p.SetContext {
		if ctx, err = cleanContext(p.Context); err != nil {
			return nil, m, err
		}
	}
	if p.Priority != nil {
		if m.priority, err = cleanPriority(*p.Priority); err != nil {
			return nil, m, err
		}
	}
	if p.Tags != nil {
		if m.tags, err = cleanTags(*p.Tags); err != nil {
			return nil, m, err
		}
	}
	return ctx, m, nil
}

// applyMeta: öncelik ve etiket değişikliklerini uygular, değişen alan adlarını döner.
func applyMeta(f *Finding, p Patch, m patchMeta) []string {
	var changed []string
	if p.Priority != nil && m.priority != f.Priority {
		f.Priority = m.priority
		changed = append(changed, "öncelik")
	}
	if p.Tags != nil && strings.Join(m.tags, ",") != strings.Join(f.Tags, ",") {
		f.Tags = m.tags
		changed = append(changed, "etiketler")
	}
	return changed
}

func sameContext(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if bv, ok := b[k]; !ok || bv != v {
			return false
		}
	}
	return true
}

// AddImages: görsel ekler (toplam en çok maxShots).
func (s *Store) AddImages(project string, id int, by string, imgs []Image) (*Finding, error) {
	if len(imgs) == 0 {
		return nil, fmt.Errorf("%w: görsel yok", ErrBadInput)
	}
	for _, img := range imgs {
		if _, err := imageExt(img); err != nil {
			return nil, err
		}
	}
	return s.mutate(project, id, by, func(fdir string, f *Finding) (string, error) {
		if len(f.Images)+len(imgs) > maxShots {
			return "", fmt.Errorf("%w: en çok %d görsel", ErrBadInput, maxShots)
		}
		names, err := writeShots(fdir, f, imgs)
		if err != nil {
			for _, n := range names {
				os.Remove(filepath.Join(fdir, n))
			}
			return "", err
		}
		f.Images = append(f.Images, names...)
		return fmt.Sprintf("görsel eklendi: %s", strings.Join(names, ", ")), nil
	})
}

func indexOf(list []string, name string) int {
	for i, n := range list {
		if n == name {
			return i
		}
	}
	return -1
}

// RemoveImage: görseli bulgudan ve diskten siler.
func (s *Store) RemoveImage(project string, id int, by, name string) (*Finding, error) {
	return s.mutate(project, id, by, func(fdir string, f *Finding) (string, error) {
		i := indexOf(f.Images, name)
		if i < 0 {
			return "", ErrNotFound
		}
		f.Images = append(f.Images[:i], f.Images[i+1:]...)
		if err := os.Remove(filepath.Join(fdir, filepath.Base(name))); err != nil && !os.IsNotExist(err) {
			return "", err
		}
		return "görsel kaldırıldı: " + name, nil
	})
}

// ReplaceImage: görseli yenisiyle değiştirir (ör. pikselleştirilmiş hali). Yeni görsel yeni bir ad alır,
// aynı sırada durur; eski dosya silinir — orijinal saklanmaz (gizli bilgi geri getirilemesin).
func (s *Store) ReplaceImage(project string, id int, by, name string, img Image, reason string) (*Finding, error) {
	if _, err := imageExt(img); err != nil {
		return nil, err
	}
	reason = clean(reason, 200)
	return s.mutate(project, id, by, func(fdir string, f *Finding) (string, error) {
		i := indexOf(f.Images, name)
		if i < 0 {
			return "", ErrNotFound
		}
		names, err := writeShots(fdir, f, []Image{img})
		if err != nil {
			return "", err
		}
		f.Images[i] = names[0]
		if err := os.Remove(filepath.Join(fdir, filepath.Base(name))); err != nil && !os.IsNotExist(err) {
			return "", err
		}
		note := fmt.Sprintf("görsel düzenlendi: %s → %s", name, names[0])
		if reason != "" {
			note += " (" + reason + ")"
		}
		return note, nil
	})
}
