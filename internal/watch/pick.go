package watch

// Seçim ekranında öğe seçimi (izleme modu): fare altındaki en derin öğe vurgulanır, onu saran bütün katmanlar da
// bilinir (Layers); ↑ bir dış katmana çıkar, ↓ geri iner; ⌥ tıklama vurgulanan öğeyi seçime ekler ya da çıkarır; tıklama (ya da Enter) seçimi bitirir. Ağaç dışarıdan
// verilir (macOS'ta erişilebilirlik; testte sahte ağaç); H öğe tutamağıdır. Tek iş parçacığından kullanılır.

import "evidence/internal/store"

// Tree: öğe ağacı. At ve Parent'ın döndürdüğü tutamak çağıranındır (Release); Retain aynı öğe için yeni sahiplik.
type Tree[H any] interface {
	At(x, y int) (H, bool)
	Parent(h H) (H, bool)
	Rect(h H) (store.XRayRect, bool)
	Same(a, b H) bool
	Retain(h H) H
	Release(h H)
}

// minPick: bundan küçük öğe seçilmez (görünmez ayraçlar, 1 piksellik çizgiler).
const minPick = 4

// maxClimb: kapsayıcılar en çok bu kadar yukarı aranır (web sayfalarında iç içe grup çok olur).
const maxClimb = 40

type Picker[H any] struct {
	tree   Tree[H]
	path   []H // katmanlar; path[0]: fare altındaki en derin öğe, path[i+1]: onu saran, dikdörtgeni farklı kapsayıcı
	level  int // vurgulanan: path[level]
	picked []H
}

func NewPicker[H any](t Tree[H]) *Picker[H] { return &Picker[H]{tree: t} }

// Move: fare (x, y)'de; katmanlar değiştiyse true. Aynı en derin öğenin üstündeyse seviye korunur (↑ ile çıkılmış
// kapsayıcı kaybolmasın).
func (p *Picker[H]) Move(x, y int) bool {
	h, ok := p.tree.At(x, y)
	if ok && len(p.path) > 0 && p.tree.Same(h, p.path[0]) {
		p.tree.Release(h)
		return false
	}
	changed := ok || len(p.path) > 0
	p.dropPath()
	if ok {
		p.path = []H{h}
		p.climb()
	}
	return changed
}

// climb: en derin öğenin kapsayıcılarını yola ekler. Ekranda ayırt edilemeyenler (aynı dikdörtgenli sarmalayıcı, çok
// küçük öğe) atlanır; dikdörtgeni olmayan öğede (uygulama) durur.
func (p *Picker[H]) climb() {
	last, kept := p.path[0], true
	cur, _ := p.tree.Rect(last)
	for i := 0; i < maxClimb; i++ {
		parent, ok := p.tree.Parent(last)
		if !kept {
			p.tree.Release(last)
		}
		if !ok {
			return
		}
		r, ok := p.tree.Rect(parent)
		if !ok {
			p.tree.Release(parent)
			return
		}
		last, kept = parent, r != cur && r.W >= minPick && r.H >= minPick
		if kept {
			p.path, cur = append(p.path, parent), r
		}
	}
	if !kept {
		p.tree.Release(last)
	}
}

// Up: vurguyu bir dıştaki katmana taşır; yoksa false.
func (p *Picker[H]) Up() bool {
	if p.level+1 >= len(p.path) {
		return false
	}
	p.level++
	return true
}

// Down: vurguyu bir içteki katmana taşır.
func (p *Picker[H]) Down() bool {
	if p.level == 0 {
		return false
	}
	p.level--
	return true
}

// Layers: fare altındaki katmanlar (içten dışa) ve vurgulananın sırası. Tutamaklar Picker'ındır (Release edilmez).
func (p *Picker[H]) Layers() ([]H, int) { return p.path, p.level }

// Hover: vurgulanan öğenin dikdörtgeni.
func (p *Picker[H]) Hover() (store.XRayRect, bool) {
	h, ok := p.hover()
	if !ok {
		return store.XRayRect{}, false
	}
	return p.pickable(h)
}

func (p *Picker[H]) hover() (H, bool) {
	var zero H
	if p.level >= len(p.path) {
		return zero, false
	}
	return p.path[p.level], true
}

func (p *Picker[H]) pickable(h H) (store.XRayRect, bool) {
	r, ok := p.tree.Rect(h)
	return r, ok && r.W >= minPick && r.H >= minPick
}

// Toggle: vurgulanan öğe seçimde değilse ekler, varsa çıkarır; seçimde kaldıysa true.
func (p *Picker[H]) Toggle() bool {
	h, ok := p.hover()
	if !ok {
		return false
	}
	if _, ok := p.pickable(h); !ok {
		return false
	}
	for i, q := range p.picked {
		if p.tree.Same(q, h) {
			p.tree.Release(q)
			p.picked = append(p.picked[:i], p.picked[i+1:]...)
			return false
		}
	}
	p.picked = append(p.picked, p.tree.Retain(h))
	return true
}

// Picked: seçilen öğelerin dikdörtgenleri (çizim için).
func (p *Picker[H]) Picked() []store.XRayRect {
	var out []store.XRayRect
	for _, h := range p.picked {
		if r, ok := p.tree.Rect(h); ok {
			out = append(out, r)
		}
	}
	return out
}

// Finish: seçimi bitirir: seçilen öğeler (hiç yoksa vurgulanan) ve hepsini kapsayan dikdörtgen. Tutamaklar
// çağıranındır; seçilecek öğe yoksa false. Picker sonra kullanılmaz.
func (p *Picker[H]) Finish() ([]H, store.XRayRect, bool) {
	if len(p.picked) == 0 {
		p.Toggle()
	}
	out := p.picked
	p.picked = nil
	p.dropPath()
	var union store.XRayRect
	for _, h := range out {
		if r, ok := p.tree.Rect(h); ok {
			union = Union(union, r)
		}
	}
	return out, union, len(out) > 0 && union.W > 0
}

// Close: vazgeçildi; bütün tutamaklar bırakılır.
func (p *Picker[H]) Close() {
	for _, h := range p.picked {
		p.tree.Release(h)
	}
	p.picked = nil
	p.dropPath()
}

func (p *Picker[H]) dropPath() {
	for _, h := range p.path {
		p.tree.Release(h)
	}
	p.path, p.level = nil, 0
}

// Union: iki dikdörtgeni kapsayan en küçük dikdörtgen (boş olan yok sayılır).
func Union(a, b store.XRayRect) store.XRayRect {
	if a.W <= 0 || a.H <= 0 {
		return b
	}
	if b.W <= 0 || b.H <= 0 {
		return a
	}
	x0, y0 := min(a.X, b.X), min(a.Y, b.Y)
	x1, y1 := max(a.X+a.W, b.X+b.W), max(a.Y+a.H, b.Y+b.H)
	return store.XRayRect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}
