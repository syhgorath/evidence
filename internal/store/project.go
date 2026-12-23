package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// ConfigFile: proje kökündeki eşleme dosyası.
const ConfigFile = ".evidence.json"

// ProjectConfig: .evidence.json içeriği.
type ProjectConfig struct {
	Project string `json:"project"`
}

var nonProject = regexp.MustCompile(`[^a-z0-9._-]+`)

// trLetters: Türkçe harfler proje adında ASCII karşılıklarına çevrilir ("Şifre Yöneticisi" → "sifre-yoneticisi").
// Büyük I, Türkçe kuralıyla ı değil i olur: proje adları çoğunlukla İngilizcedir ("KeyLab" → "keylab").
var trLetters = strings.NewReplacer("ç", "c", "Ç", "c", "ğ", "g", "Ğ", "g", "ı", "i", "I", "i", "İ", "i",
	"ö", "o", "Ö", "o", "ş", "s", "Ş", "s", "ü", "u", "Ü", "u")

// SlugFromName: klasör ya da yazılan addan geçerli bir proje adı üretir ("My App" → "my-app", "KeyLab" → "keylab").
// Arayüzdeki karşılığı assets/js/slug.js; ikisi aynı örneklerle test edilir.
func SlugFromName(name string) string {
	s := nonProject.ReplaceAllString(strings.ToLower(trLetters.Replace(strings.TrimSpace(name))), "-")
	s = strings.Trim(s, "-._")
	if len(s) > 40 {
		s = strings.Trim(s[:40], "-._")
	}
	return s
}

// ResolveProject: dir'den yukarı doğru .evidence.json arar; bulamazsa dir'in adından türetir.
// Dönen ikinci değer kaynağı anlatır (dosya yolu ya da "klasör adı").
func ResolveProject(dir string) (string, string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", "", err
	}
	for d := abs; ; {
		p := filepath.Join(d, ConfigFile)
		b, err := os.ReadFile(p)
		if err == nil {
			var c ProjectConfig
			if err := json.Unmarshal(b, &c); err != nil {
				return "", "", fmt.Errorf("%s bozuk: %w", p, err)
			}
			if !ValidProject(c.Project) {
				return "", "", fmt.Errorf("%s: %w", p, ErrBadProject)
			}
			return c.Project, p, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", "", err
		}
		up := filepath.Dir(d)
		if up == d {
			break
		}
		d = up
	}
	slug := SlugFromName(filepath.Base(abs))
	if !ValidProject(slug) {
		return "", "", fmt.Errorf("%s için proje adı türetilemedi; %s oluşturun", abs, ConfigFile)
	}
	return slug, "klasör adı", nil
}

// WriteProjectConfig: dir/.evidence.json yazar (varsa üzerine yazmaz).
func WriteProjectConfig(dir, project string) (string, error) {
	if !ValidProject(project) {
		return "", ErrBadProject
	}
	p := filepath.Join(dir, ConfigFile)
	b, _ := json.MarshalIndent(ProjectConfig{Project: project}, "", "  ")
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", err
	}
	defer f.Close()
	_, err = f.Write(append(b, '\n'))
	return p, err
}
