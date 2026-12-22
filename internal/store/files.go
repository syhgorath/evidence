package store

// Depo yardımcıları: girdi temizleme ve doğrulama, atomik yazma, numara ve görsel adı üretimi.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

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
