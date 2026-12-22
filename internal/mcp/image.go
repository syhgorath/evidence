package mcp

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"
	"net/http"
)

// maxEdge: modele gönderilen görselin en uzun kenarı. Daha büyüğü token yer, okunurluğa katkısı azdır.
const maxEdge = 1568

// prepareImage: büyük görseli küçültüp JPEG'e çevirir; küçükse olduğu gibi döner.
// Çözülemeyen görsel olduğu gibi gönderilir (mime tipi içerikten anlaşılır).
func prepareImage(data []byte) ([]byte, string) {
	mime := http.DetectContentType(data)
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return data, mime
	}
	if cfg.Width <= maxEdge && cfg.Height <= maxEdge && len(data) <= 3<<20 {
		return data, mime
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return data, mime
	}
	dst := downscale(src, maxEdge)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 85}); err != nil {
		return data, mime
	}
	return buf.Bytes(), "image/jpeg"
}

// downscale: kutu filtresiyle en uzun kenarı edge olacak şekilde küçültür.
func downscale(src image.Image, edge int) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	nw, nh := w, h
	if w >= h && w > edge {
		nw, nh = edge, max(1, h*edge/w)
	} else if h > edge {
		nw, nh = max(1, w*edge/h), edge
	}
	if nw == w && nh == h {
		return src
	}
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	for y := 0; y < nh; y++ {
		y0, y1 := b.Min.Y+y*h/nh, b.Min.Y+(y+1)*h/nh
		if y1 <= y0 {
			y1 = y0 + 1
		}
		for x := 0; x < nw; x++ {
			x0, x1 := b.Min.X+x*w/nw, b.Min.X+(x+1)*w/nw
			if x1 <= x0 {
				x1 = x0 + 1
			}
			var r, g, bl, n uint64
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					cr, cg, cb, _ := src.At(sx, sy).RGBA()
					r, g, bl, n = r+uint64(cr), g+uint64(cg), bl+uint64(cb), n+1
				}
			}
			dst.Set(x, y, color.RGBA64{uint16(r / n), uint16(g / n), uint16(bl / n), 0xffff})
		}
	}
	return dst
}
