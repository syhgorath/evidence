package main

// Pencereli uygulamada yakalama: bölge seçimi (yerel katman) → koordinatla görüntü → x-ray (erişilebilirlik +
// OCR). Hem kısayol / menü "Bulgu yakala" hem uygulama içindeki "Ekrandan seç" bunu kullanır.

import (
	"errors"
	"time"

	"evidence/internal/capture"
	"evidence/internal/store"
)

// captureWithXRay: kullanıcı vazgeçerse capture.ErrCancelled. Pencereleri geri getirmek ya da uygulamayı
// gizlemek çağıranın işi (seçim sırasında Evidence pencereleri ekrandan kaldırılır).
func captureWithXRay(dispatch func(func())) ([]byte, *store.XRay, error) {
	r, err := selectRegion(dispatch)
	if errors.Is(err, errSelectionCancelled) {
		return nil, nil, capture.ErrCancelled
	}
	if err != nil {
		return nil, nil, err
	}
	time.Sleep(120 * time.Millisecond) // seçim katmanı ekrandan kalksın
	img, err := capture.Rect(r.X, r.Y, r.W, r.H)
	if err != nil {
		return nil, nil, err
	}
	x := xrayRegion(r)
	if lines := ocrLines(img); len(lines) > 0 {
		if x == nil {
			x = &store.XRay{Source: "macos", Region: &r}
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
