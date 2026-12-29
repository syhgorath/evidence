package main

// Pencereli uygulamada yakalama: bölge seçimi (yerel katman) → koordinatla görüntü → x-ray (erişilebilirlik +
// OCR). Hem kısayol / menü "Bulgu yakala" hem uygulama içindeki "Ekrandan seç" bunu kullanır.

import (
	"errors"
	"time"

	"evidence/internal/capture"
	"evidence/internal/store"
)

// regionPick: seçim sonucu. Tek tıklamayla pencere seçildiyse pid ve wid dolu; sürüklenen bölgede 0.
type regionPick struct {
	rect store.XRayRect
	pid  int
	wid  uint32
}

// shoot: seçimin görüntüsü. Seçilen pencerenin önünde başka uygulama varsa pencerenin kendisi alınır: öndekinin
// içeriği bulguya girmesin. Önü açıksa ekrandaki hali alınır (açık menüsü de görünsün).
func (p regionPick) shoot() ([]byte, error) {
	if p.wid != 0 && windowCovered(p.wid) {
		return capture.Window(p.wid)
	}
	return capture.Rect(p.rect.X, p.rect.Y, p.rect.W, p.rect.H)
}

// captureWithXRay: kullanıcı vazgeçerse capture.ErrCancelled. Pencereleri geri getirmek ya da uygulamayı
// gizlemek çağıranın işi (seçim sırasında Evidence pencereleri ekrandan kaldırılır).
func captureWithXRay(dispatch func(func())) ([]byte, *store.XRay, error) {
	p, err := selectRegion(dispatch)
	if errors.Is(err, errSelectionCancelled) {
		return nil, nil, capture.ErrCancelled
	}
	if err != nil {
		return nil, nil, err
	}
	time.Sleep(120 * time.Millisecond) // seçim katmanı ekrandan kalksın
	img, err := p.shoot()
	if err != nil {
		return nil, nil, err
	}
	x := xrayRegionOf(p.rect, p.pid)
	if lines := ocrLines(img); len(lines) > 0 {
		if x == nil {
			x = &store.XRay{Source: "macos", Region: &p.rect}
		}
		x.Text = lines
	}
	// önizlemede maskelenmiş hali görünsün (kayıtta store yeniden temizler); bozuksa x-ray'siz devam
	clean, err := store.SanitizeXRay(x)
	if err != nil {
		clean = nil
	}
	return img, clean, nil
}
