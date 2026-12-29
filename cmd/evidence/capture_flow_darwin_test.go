//go:build webview && darwin

package main

import (
	"bytes"
	"image/png"
	"strings"
	"testing"

	"evidence/internal/store"
)

// Seçim başka uygulamadan başlayınca (adaptör) macOS Evidence'ı öne almayabilir; klavye yine katmanda olmalı ki Esc
// vazgeçirsin (gerçek kullanım, KeyLab, 2026-12-29: Esc KeyLab'a gidiyordu).
func TestSelectionTakesKeyboardInBackground(t *testing.T) {
	var active, key bool
	done := make(chan error, 1)
	go func() { _, err := selectRegion(mainDispatch); done <- err }()
	waitFor(t, "bölge seçimi açıldı", selLayerOpen)
	onMainThread(func() { active, key = windowVisible(), selKey(); cancelSelection() })
	<-done
	if !key {
		t.Fatalf("seçim katmanı klavyeyi almadı (Evidence etkin=%v): Esc vazgeçirmez", active)
	}
}

// Tıklanan pencerenin önünde başka uygulama varsa ne görüntüsü ne öğeleri bulguya girer (gerçek kullanım, KeyLab,
// 2026-12-29: öndeki sohbet penceresi KeyLab bulgusuna girdi).
func TestWindowCaptureExcludesCoveringApp(t *testing.T) {
	tg, other := startE2ETarget(t), startE2ETarget(t)
	tg.say(t, "still")
	other.say(t, "half")
	waitFor(t, "pencerenin önü örtüldü", func() bool { return windowCovered(tg.wid) })
	var img []byte
	var x *store.XRay
	done := make(chan error, 1)
	go func() { var err error; img, x, err = captureWithXRay(mainDispatch); done <- err }()
	waitFor(t, "bölge seçimi açıldı", selLayerOpen)
	onMainThread(func() { selClickAt(tg.rect.X+20, tg.rect.Y+tg.rect.H/2) })
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if n := greenPixels(t, img); n > 0 {
		t.Errorf("öndeki uygulama görüntüye girdi: %d yeşil piksel", n)
	}
	if x == nil || x.Window != "evidence-e2e" {
		t.Fatalf("pencere başlığı seçilen pencerenin değil: %+v", x)
	}
	if accessibilityPermission(false) != "granted" {
		return
	}
	for _, e := range x.Elements {
		if strings.Contains(e.Title, "Create PR") {
			return
		}
	}
	t.Errorf("örtülen düğme öğelerde yok: %+v", x.Elements)
}

// selLayerOpen: seçim katmanı ekranda mı.
func selLayerOpen() (open bool) {
	onMainThread(func() { open, _ = selTracksMouse() })
	return open
}

func greenPixels(t *testing.T, b []byte) (n int) {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y += 4 {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x += 4 {
			if r, g, b, _ := img.At(x, y).RGBA(); g > 0xe000 && r < 0x9000 && b < 0x9000 {
				n++
			}
		}
	}
	return n
}
