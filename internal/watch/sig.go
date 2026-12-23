// Package watch: izleme modunun ("MR") saf kayıt mantığı. Ekrandan alınan örnekleri (görüntü, erişilebilirlik
// öğeleri, OCR satırları) karşılaştırır; değişiklikleri zaman çizgisi olaylarına, görünür değişiklikleri karelere
// çevirir ve kaydın sonunda bulguya girecek kareleri seçer. Ekran, pencere ve izinler cmd/evidence'tadır.
package watch

import "image"

// Görüntü imzası: görüntü sigW×sigH hücreye bölünür, her hücrenin ortalama parlaklığı tutulur. Küçük yerel
// titreşimler (imleç yanıp sönmesi, tek pikselli kenar yumuşatması) eşiğin altında kalır.
const (
	sigW = 32
	sigH = 24
	// cellDelta: bir hücrenin "değişti" sayılması için parlaklık farkı (0-255).
	cellDelta = 12
	// minCells: görünür değişiklik için en az bu kadar hücre değişmeli. Yanıp sönen imleç iki hücreye denk
	// gelebilir; düğme yazısı ya da bildirim kartı çok daha fazla hücre kaplar (düğme durumu ayrıca erişilebilirlikten).
	minCells = 3
)

// Sig: görüntü imzası.
type Sig [sigW * sigH]uint8

// Signature: görüntünün imzası.
func Signature(img image.Image) Sig {
	var s Sig
	b := img.Bounds()
	if b.Dx() == 0 || b.Dy() == 0 {
		return s
	}
	var sum [sigW * sigH]uint64
	var cnt [sigW * sigH]uint64
	// her 2 pikselden birine bakmak yeterli (Retina görüntüleri büyük)
	for y := b.Min.Y; y < b.Max.Y; y += 2 {
		cy := (y - b.Min.Y) * sigH / b.Dy()
		for x := b.Min.X; x < b.Max.X; x += 2 {
			cx := (x - b.Min.X) * sigW / b.Dx()
			r, g, bl, _ := img.At(x, y).RGBA()
			lum := (299*uint64(r) + 587*uint64(g) + 114*uint64(bl)) / 1000 >> 8
			sum[cy*sigW+cx] += lum
			cnt[cy*sigW+cx]++
		}
	}
	for i := range s {
		if cnt[i] > 0 {
			s[i] = uint8(sum[i] / cnt[i])
		}
	}
	return s
}

// ChangedCells: iki imza arasında eşiği aşan hücre sayısı.
func ChangedCells(a, b Sig) int {
	n := 0
	for i := range a {
		d := int(a[i]) - int(b[i])
		if d < 0 {
			d = -d
		}
		if d > cellDelta {
			n++
		}
	}
	return n
}

// Changed: görünür bir değişiklik var mı.
func Changed(a, b Sig) bool { return ChangedCells(a, b) >= minCells }
