package evidence

// Gerileme mutantları (testdata/mutants.txt): düzeltilmiş her hata için, o hatayı geri getiren küçük bir
// değişiklik ve onu yakalaması gereken test. Her mutant reponun geçici bir kopyasında uygulanır (kaynak
// dosyalara dokunulmaz) ve test DÜŞMELİ; düşmüyorsa test o hatayı artık yakalamıyor demektir. Düşüş, beklenen
// satırla ("--- FAIL: TestX") doğrulanır: derleme hatası "yakaladı" sayılmaz.
//
// TestMutantsWellFormed her `go test`'te koşar (biçim, dosya, değiştirilecek metnin tam bir kez geçmesi);
// TestRegressionMutants yalnız EVIDENCE_MUTANTS=1 ile (scripts/check.sh). Biçim: testdata/mutants.txt başı.

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type mutant struct {
	id, bug, file, goos, run string
	expect                   []string
	old, new                 string
}

// parseMutants: "=== id" ile başlayan bloklar; anahtar satırları, sonra "--- old" ve "--- new" metinleri.
func parseMutants(text string) ([]mutant, error) {
	var out []mutant
	var cur *mutant
	part := "" // "", "old", "new"
	var buf []string
	flush := func() {
		if cur == nil {
			return
		}
		switch part {
		case "old":
			cur.old = strings.Join(buf, "\n")
		case "new":
			cur.new = strings.Join(buf, "\n")
		}
		buf, part = nil, ""
	}
	for i, line := range strings.Split(text, "\n") {
		switch {
		case strings.HasPrefix(line, "=== "):
			flush()
			out = append(out, mutant{id: strings.TrimSpace(line[4:])})
			cur = &out[len(out)-1]
		case cur != nil && (line == "--- old" || line == "--- new"):
			flush()
			part = line[4:]
		case part != "":
			buf = append(buf, line)
		case cur == nil || strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#"):
		default:
			if err := cur.set(line); err != nil {
				return nil, fmt.Errorf("satır %d: %w", i+1, err)
			}
		}
	}
	flush()
	return out, nil
}

func (m *mutant) set(line string) error {
	k, v, ok := strings.Cut(line, ": ")
	if !ok {
		return fmt.Errorf("anahtar: değer bekleniyordu: %q", line)
	}
	switch k {
	case "bug":
		m.bug = v
	case "file":
		m.file = v
	case "goos":
		m.goos = v
	case "run":
		m.run = v
	case "expect":
		m.expect = append(m.expect, v)
	default:
		return fmt.Errorf("bilinmeyen anahtar %q", k)
	}
	return nil
}

func loadMutants(t *testing.T) []mutant {
	t.Helper()
	b, err := os.ReadFile("testdata/mutants.txt")
	if err != nil {
		t.Fatal(err)
	}
	ms, err := parseMutants(string(b))
	if err != nil {
		t.Fatal(err)
	}
	return ms
}

// check: mutant uygulanabilir mi (eski metin dosyada tam bir kez).
func (m mutant) check() error {
	switch {
	case m.id == "" || m.bug == "" || m.file == "" || m.run == "" || len(m.expect) == 0:
		return errors.New("id, bug, file, run ve en az bir expect gerekli")
	case strings.TrimSpace(m.old) == "":
		return errors.New("--- old boş")
	case m.old == m.new:
		return errors.New("old ile new aynı")
	}
	b, err := os.ReadFile(m.file)
	if err != nil {
		return err
	}
	if n := strings.Count(string(b), m.old); n != 1 {
		return fmt.Errorf("%s: değiştirilecek metin %d kez geçiyor (tam 1 olmalı; kod değiştiyse mutantı güncelleyin)", m.file, n)
	}
	return nil
}

func TestMutantsWellFormed(t *testing.T) {
	ms := loadMutants(t)
	if len(ms) == 0 {
		t.Fatal("mutant yok")
	}
	seen := map[string]bool{}
	for _, m := range ms {
		if seen[m.id] {
			t.Errorf("%s: aynı kimlik iki kez", m.id)
		}
		seen[m.id] = true
		if err := m.check(); err != nil {
			t.Errorf("%s: %v", m.id, err)
		}
	}
}

func TestParseMutants(t *testing.T) {
	ms, err := parseMutants("# yorum\n=== a\nbug: b\nfile: f.go\nrun: go test\nexpect: --- FAIL: T\nexpect: --- FAIL: U\n--- old\n\tx := 1\n\ty := 2\n--- new\n\tx := 2\n=== c\nbug: d\n--- old\nz\n--- new\n")
	if err != nil || len(ms) != 2 {
		t.Fatalf("%v %d", err, len(ms))
	}
	a := ms[0]
	if a.old != "\tx := 1\n\ty := 2" || a.new != "\tx := 2" || len(a.expect) != 2 || a.file != "f.go" || ms[1].new != "" {
		t.Fatalf("%+v", a)
	}
	if _, err := parseMutants("=== a\nbilinmeyen: x\n"); err == nil {
		t.Fatal("bilinmeyen anahtar kabul edildi")
	}
}

func TestRegressionMutants(t *testing.T) {
	if os.Getenv("EVIDENCE_MUTANTS") != "1" {
		t.Skip("EVIDENCE_MUTANTS=1 ile çalışır (scripts/check.sh)")
	}
	files := gitFiles(t)
	for _, m := range loadMutants(t) {
		t.Run(m.id, func(t *testing.T) { runMutant(t, m, files) })
	}
}

func runMutant(t *testing.T, m mutant, files []string) {
	if m.goos != "" && m.goos != runtime.GOOS {
		t.Skipf("yalnız %s", m.goos)
	}
	if err := m.check(); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	copyFiles(t, files, dir)
	p := filepath.Join(dir, m.file)
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, bytes.Replace(b, []byte(m.old), []byte(m.new), 1), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", "-c", m.run)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("mutant yaşadı: %s geri gelince testler geçti (test bu hatayı yakalamıyor)\n%s", m.bug, tail(out))
	}
	for _, e := range m.expect {
		if !bytes.Contains(out, []byte(e)) {
			if bytes.Contains(out, []byte("--- SKIP")) {
				t.Skipf("test atlandı (izin/araç yok): %s\n%s", m.id, tail(out))
			}
			t.Fatalf("beklenen düşüş yok: %q (derleme hatası ya da başka bir test düşmüş olabilir)\n%s", e, tail(out))
		}
	}
}

// gitFiles: git'in izlediği ve yoksaymadığı dosyalar (henüz commit edilmemiş yeniler dahil).
func gitFiles(t *testing.T) []string {
	t.Helper()
	out, err := exec.Command("git", "ls-files", "-z", "--cached", "--others", "--exclude-standard").Output()
	if err != nil {
		t.Skipf("git yok: %v", err)
	}
	var files []string
	for _, f := range strings.Split(string(out), "\x00") {
		if f != "" {
			files = append(files, f)
		}
	}
	return files
}

func copyFiles(t *testing.T, files []string, dir string) {
	t.Helper()
	for _, f := range files {
		info, err := os.Lstat(f)
		if err != nil || !info.Mode().IsRegular() {
			continue // silinmiş ya da bağlantı
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		dst := filepath.Join(dir, f)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, b, info.Mode().Perm()); err != nil {
			t.Fatal(err)
		}
	}
}

func tail(b []byte) string {
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(lines) > 25 {
		lines = lines[len(lines)-25:]
	}
	return strings.Join(lines, "\n")
}
