package watch

import (
	"bytes"
	"errors"
	"image"
	"image/png"

	"evidence/internal/store"
)

type subImager interface {
	SubImage(r image.Rectangle) image.Image
}

// Decode: PNG'yi çözer ve imzasını çıkarır.
func Decode(pngData []byte) (image.Image, Sig, error) {
	img, err := png.Decode(bytes.NewReader(pngData))
	if err != nil {
		return nil, Sig{}, err
	}
	return img, Signature(img), nil
}

// Crop: pencere görüntüsünden (win: pencerenin ekran dikdörtgeni, nokta) hedef dikdörtgenin kesiti. Görüntü
// Retina'da noktanın katıdır; ölçek görüntü genişliğinden çıkarılır. Hedef pencerenin dışına taşıyorsa kırpılır.
func Crop(pngData []byte, win, target store.XRayRect) ([]byte, Sig, error) {
	img, err := png.Decode(bytes.NewReader(pngData))
	if err != nil {
		return nil, Sig{}, err
	}
	b := img.Bounds()
	if win.W <= 0 || win.H <= 0 {
		return nil, Sig{}, errors.New("pencere boyutu yok")
	}
	sx, sy := float64(b.Dx())/float64(win.W), float64(b.Dy())/float64(win.H)
	r := image.Rect(
		b.Min.X+int(float64(target.X-win.X)*sx), b.Min.Y+int(float64(target.Y-win.Y)*sy),
		b.Min.X+int(float64(target.X-win.X+target.W)*sx), b.Min.Y+int(float64(target.Y-win.Y+target.H)*sy),
	).Intersect(b)
	if r.Empty() {
		return nil, Sig{}, errors.New("hedef pencerenin dışında")
	}
	si, ok := img.(subImager)
	if !ok {
		return nil, Sig{}, errors.New("görüntü kesilemiyor")
	}
	sub := si.SubImage(r)
	var buf bytes.Buffer
	if err := png.Encode(&buf, sub); err != nil {
		return nil, Sig{}, err
	}
	return buf.Bytes(), Signature(sub), nil
}
