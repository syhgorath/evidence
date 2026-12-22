// Saf hesaplar (DOM yok): pikselleştirme ve dikdörtgen. Node testleriyle denetlenir (internal/web/jstest).

// blockSize: görselin uzun kenarına göre blok boyutu. Pikselleştirme görünümü korur ama gizli metin için
// güvenli DEĞİLDİR (bilinen yazı tipinde pikselleştirilmiş yazı bazen geri çözülebilir) — onun için "Gizle".
export function blockSize(W, H) {
  return Math.max(12, Math.min(48, Math.round(Math.max(W, H) / 50)));
}

// rectFrom: iki noktadan pozitif boyutlu dikdörtgen.
export function rectFrom(a, b) {
  return { x: Math.min(a.x, b.x), y: Math.min(a.y, b.y), w: Math.abs(a.x - b.x), h: Math.abs(a.y - b.y) };
}

// clampRect: dikdörtgeni tamsayı piksellere yuvarlayıp görsel sınırına kırpar; boşsa null.
export function clampRect(r, W, H) {
  const x0 = Math.max(0, Math.floor(r.x)), y0 = Math.max(0, Math.floor(r.y));
  const x1 = Math.min(W, Math.ceil(r.x + r.w)), y1 = Math.min(H, Math.ceil(r.y + r.h));
  if (x1 <= x0 || y1 <= y0) return null;
  return { x: x0, y: y0, w: x1 - x0, h: y1 - y0 };
}

// pixelateData: RGBA dizisini (w×h) block×block karelerin ortalamasıyla doldurur; saydamlık kaldırılır.
export function pixelateData(d, w, h, block) {
  for (let by = 0; by < h; by += block) {
    for (let bx = 0; bx < w; bx += block) {
      const ex = Math.min(bx + block, w), ey = Math.min(by + block, h);
      let r = 0, g = 0, b = 0, n = 0;
      for (let y = by; y < ey; y++) for (let x = bx; x < ex; x++) {
        const i = (y * w + x) * 4; r += d[i]; g += d[i + 1]; b += d[i + 2]; n++;
      }
      r = Math.round(r / n); g = Math.round(g / n); b = Math.round(b / n);
      for (let y = by; y < ey; y++) for (let x = bx; x < ex; x++) {
        const i = (y * w + x) * 4; d[i] = r; d[i + 1] = g; d[i + 2] = b; d[i + 3] = 255;
      }
    }
  }
}

// arrowHead: (x1,y1)→(x2,y2) okunun ucundaki üçgenin iki kanat noktası; size uç uzunluğu.
export function arrowHead(x1, y1, x2, y2, size) {
  const a = Math.atan2(y2 - y1, x2 - x1);
  const spread = Math.PI / 7;
  return [
    { x: x2 - size * Math.cos(a - spread), y: y2 - size * Math.sin(a - spread) },
    { x: x2 - size * Math.cos(a + spread), y: y2 - size * Math.sin(a + spread) },
  ];
}
