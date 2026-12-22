// Package capture: macOS ekran görüntüsü yakalama (screencapture) ve panodan görsel okuma (osascript).
package capture

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// ErrCancelled: kullanıcı seçimi iptal etti (ya da izin yok ve screencapture sessizce döndü).
var ErrCancelled = errors.New("ekran görüntüsü alınmadı: seçim iptal edildi ya da bu uygulamanın ekran kaydı izni yok " +
	"(Sistem Ayarları › Gizlilik ve Güvenlik › Ekran ve Sistem Ses Kaydı)")

// ErrNoPermission: screencapture ekranı okuyamadı.
var ErrNoPermission = errors.New("komutu çalıştıran uygulamanın ekran kaydı izni yok " +
	"(Sistem Ayarları › Gizlilik ve Güvenlik › Ekran ve Sistem Ses Kaydı); izni verdikten sonra uygulamayı yeniden başlatın")

func tempPNG() (string, func(), error) {
	d, err := os.MkdirTemp("", "evidence-*")
	if err != nil {
		return "", nil, err
	}
	return filepath.Join(d, "shot.png"), func() { os.RemoveAll(d) }, nil
}

// Region: etkileşimli bölge seçimi (Esc iptal eder; Boşluk pencere seçimine geçer). PNG döner.
func Region() ([]byte, error) {
	if runtime.GOOS != "darwin" {
		return nil, errors.New("ekrandan seçim yalnız macOS'ta")
	}
	p, done, err := tempPNG()
	if err != nil {
		return nil, err
	}
	defer done()
	if outb, err := exec.Command("screencapture", "-i", "-x", "-t", "png", p).CombinedOutput(); err != nil {
		msg := strings.TrimSpace(string(outb))
		if strings.Contains(msg, "could not create image") {
			return nil, ErrNoPermission
		}
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("screencapture: %s", msg)
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrCancelled
	}
	return b, err
}

// Clipboard: panodaki görseli PNG olarak okur.
func Clipboard() ([]byte, error) {
	if runtime.GOOS != "darwin" {
		return nil, errors.New("panodan okuma yalnız macOS'ta")
	}
	p, done, err := tempPNG()
	if err != nil {
		return nil, err
	}
	defer done()
	script := []string{
		"-e", fmt.Sprintf("set f to open for access POSIX file %q with write permission", p),
		"-e", "try",
		"-e", "write (the clipboard as «class PNGf») to f",
		"-e", "on error m",
		"-e", "close access f",
		"-e", "error m",
		"-e", "end try",
		"-e", "close access f",
	}
	if outb, err := exec.Command("osascript", script...).CombinedOutput(); err != nil {
		return nil, fmt.Errorf("panoda görsel yok ya da okunamadı: %s", strings.TrimSpace(string(outb)))
	}
	b, err := os.ReadFile(p)
	if err == nil && len(b) == 0 {
		return nil, errors.New("panoda görsel yok")
	}
	return b, err
}
