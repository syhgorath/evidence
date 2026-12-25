package watch

// Seçim ekranında öğe seçimi (izleme modu): fare altındaki en derin öğe vurgulanır; ↑ kapsayıcısına çıkar, ↓ geri
// iner; ⌥ tıklama vurgulanan öğeyi seçime ekler ya da çıkarır; tıklama (ya da Enter) seçimi bitirir. Ağaç dışarıdan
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

// maxClimb: ↑ aynı dikdörtgenli sarmalayıcıları atlarken en çok bu kadar çıkar.
const maxClimb = 20

type Picker[H any] struct {
	tree   Tree[H]
	path   []H // path[0]: fare altındaki en derin öğe; path[i+1]: path[i]'nin kapsayıcısı
	level  int // vurgulanan: path[level]
	picked []H
}

func NewPicker[H any](t Tree[H]) *Picker[H] { return &Picker[H]{tree: t} }

// Move: fare (x, y)'de. Aynı en derin öğenin üstündeyse seviye korunur (↑ ile çıkılmış kapsayıcı kaybolmasın).
func (p *Picker[H]) Move(x, y int) {
	h, ok := p.tree.At(x, y)
	if ok && len(p.path) > 0 && p.tree.Same(h, p.path[0]) {
		p.tree.Release(h)
		return
	}
	p.dropPath()
	if ok {
		p.path = []H{h}
	}
}

// Up: vurguyu kapsayıcıya taşır (aynı dikdörtgenli sarmalayıcılar atlanır); kapsayıcı yoksa false.
func (p *Picker[H]) Up() bool {
	if p.level+1 < len(p.path) {
		p.level++
		return true
	}
	if len(p.path) == 0 {
		return false
	}
	cur, _ := p.tree.Rect(p.path[len(p.path)-1])
	last, climbed := p.path[len(p.path)-1], []H(nil)
	for i := 0; i < maxClimb; i++ {
		parent, ok := p.tree.Parent(last)
		if !ok {
			break
		}
		climbed = append(climbed, parent)
		last = parent
		if r, ok := p.tree.Rect(parent); !ok {
			break
		} else if r.W >= minPick && r.H >= minPick && r != cur {
			p.path = append(p.path, climbed...)
			p.level = len(p.path) - 1
			return true
		}
	}
	for _, h := range climbed { // seçilebilir kapsayıcı yok: tırmanılanlar bırakılır, yol değişmez
		p.tree.Release(h)
	}
	return false
}

// Down: vurguyu bir önceki (daha içteki) öğeye taşır.
func (p *Picker[H]) Down() bool {
	if p.level == 0 {
		return false
	}
	p.level--
	for p.level > 0 && p.sameRectAsBelow(p.level) {
		p.level-- // Up'ın atladığı sarmalayıcılarda durmaz
	}
	return true
}

func (p *Picker[H]) sameRectAsBelow(i int) bool {
	a, _ := p.tree.Rect(p.path[i])
	b, _ := p.tree.Rect(p.path[i-1])
	return a == b
}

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
