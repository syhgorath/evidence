package watch

import (
	"testing"

	"evidence/internal/store"
)

// fakeTree: uygulama (dikdörtgensiz) > pencere > kart > (sarmalayıcı > Create PR), Merge; ayrıca 2×2'lik bir ayraç. Sahiplik sayılır:
// testin sonunda bırakılmamış tutamak kalmamalı.
type fakeTree struct {
	parent map[string]string
	rect   map[string]store.XRayRect
	order  []string // At: en derinden en sığa
	held   map[string]int
}

func newFakeTree() *fakeTree {
	r := func(x, y, w, h int) store.XRayRect { return store.XRayRect{X: x, Y: y, W: w, H: h} }
	return &fakeTree{
		parent: map[string]string{"pencere": "uygulama", "kart": "pencere", "sarma": "kart", "create": "sarma", "merge": "kart", "ayrac": "kart"},
		rect: map[string]store.XRayRect{"pencere": r(0, 0, 800, 600), "kart": r(100, 100, 300, 120),
			"sarma": r(110, 110, 100, 30), "create": r(110, 110, 100, 30), "merge": r(250, 110, 100, 30), "ayrac": r(220, 110, 2, 2)},
		order: []string{"create", "sarma", "merge", "ayrac", "kart", "pencere"},
		held:  map[string]int{},
	}
}

func (f *fakeTree) At(x, y int) (string, bool) {
	for _, id := range f.order {
		r := f.rect[id]
		if x >= r.X && y >= r.Y && x < r.X+r.W && y < r.Y+r.H {
			f.held[id]++
			return id, true
		}
	}
	return "", false
}

func (f *fakeTree) Parent(h string) (string, bool) {
	p, ok := f.parent[h]
	if ok {
		f.held[p]++
	}
	return p, ok
}

func (f *fakeTree) Rect(h string) (store.XRayRect, bool) { r, ok := f.rect[h]; return r, ok }
func (f *fakeTree) Same(a, b string) bool                { return a == b }
func (f *fakeTree) Retain(h string) string               { f.held[h]++; return h }
func (f *fakeTree) Release(h string)                     { f.held[h]-- }

func (f *fakeTree) leaks(t *testing.T, kept ...string) {
	t.Helper()
	want := map[string]int{}
	for _, k := range kept {
		want[k]++
	}
	for id, n := range f.held {
		if n != want[id] {
			t.Errorf("%s: %d tutamak açık, beklenen %d", id, n, want[id])
		}
	}
}

func TestPickerClimbAndBack(t *testing.T) {
	f := newFakeTree()
	p := NewPicker[string](f)
	p.Move(120, 115) // Create PR'ın üstü
	if r, ok := p.Hover(); !ok || r != f.rect["create"] {
		t.Fatalf("vurgu: %v %v", r, ok)
	}
	if !p.Up() {
		t.Fatal("↑ kapsayıcıya çıkmadı")
	}
	if r, _ := p.Hover(); r != f.rect["kart"] { // aynı dikdörtgenli sarmalayıcı atlanır
		t.Fatalf("↑: %v, beklenen kart", r)
	}
	p.Move(121, 116) // fare titredi: aynı öğe, seviye korunur
	if r, _ := p.Hover(); r != f.rect["kart"] {
		t.Fatalf("aynı öğede seviye korunmadı: %v", r)
	}
	if !p.Up() {
		t.Fatal("↑ pencereye çıkmalı")
	}
	if r, _ := p.Hover(); r != f.rect["pencere"] {
		t.Fatalf("↑↑: %v", r)
	}
	if p.Up() || p.Up() { // üstünde dikdörtgensiz uygulama öğesi var: seçilemez, yol değişmez
		t.Fatal("pencerenin üstüne çıkıldı")
	}
	if r, _ := p.Hover(); r != f.rect["pencere"] {
		t.Fatalf("başarısız ↑ vurguyu değiştirdi: %v", r)
	}
	p.Down()
	if r, _ := p.Hover(); r != f.rect["kart"] {
		t.Fatalf("↓: %v", r)
	}
	p.Down() // sarmalayıcıda durmaz, Create PR'a iner
	if r, _ := p.Hover(); r != f.rect["create"] || p.level != 0 {
		t.Fatalf("↓↓: %v seviye %d", r, p.level)
	}
	if p.Down() {
		t.Fatal("en içteki öğeden aşağı inildi")
	}
	p.Close()
	f.leaks(t)
}

func TestPickerMultiSelect(t *testing.T) {
	f := newFakeTree()
	p := NewPicker[string](f)
	p.Move(120, 115)
	if !p.Toggle() {
		t.Fatal("⌥ tıklama Create PR'ı eklemedi")
	}
	p.Move(260, 115)
	p.Toggle()
	p.Move(221, 111) // ayraç: çok küçük, seçilmez
	if p.Toggle() {
		t.Fatal("2×2 ayraç seçildi")
	}
	if got := p.Picked(); len(got) != 2 {
		t.Fatalf("seçilen: %v", got)
	}
	p.Move(260, 115)
	if p.Toggle() { // ikinci ⌥ tıklama çıkarır
		t.Fatal("Merge çıkarılmadı")
	}
	p.Toggle()
	hs, union, ok := p.Finish()
	if !ok || len(hs) != 2 || union != (store.XRayRect{X: 110, Y: 110, W: 240, H: 30}) {
		t.Fatalf("bitir: %v %v %v", hs, union, ok)
	}
	f.leaks(t, "create", "merge") // dönen tutamaklar çağıranın
}

func TestPickerFinishWithoutPicks(t *testing.T) {
	f := newFakeTree()
	p := NewPicker[string](f)
	p.Move(120, 115)
	p.Up()
	hs, union, ok := p.Finish() // ⌥'siz tıklama: vurgulanan (kart)
	if !ok || len(hs) != 1 || hs[0] != "kart" || union != f.rect["kart"] {
		t.Fatalf("%v %v %v", hs, union, ok)
	}
	f.leaks(t, "kart")
	q := NewPicker[string](f)
	q.Move(900, 900) // pencere dışı
	if _, _, ok := q.Finish(); ok {
		t.Fatal("boş yerde seçim oldu")
	}
}

func TestUnion(t *testing.T) {
	a, b := store.XRayRect{X: 10, Y: 10, W: 10, H: 10}, store.XRayRect{X: 30, Y: 0, W: 5, H: 5}
	if u := Union(a, b); u != (store.XRayRect{X: 10, Y: 0, W: 25, H: 20}) {
		t.Fatal(u)
	}
	if Union(store.XRayRect{}, b) != b || Union(a, store.XRayRect{}) != a {
		t.Fatal("boş dikdörtgen yok sayılmadı")
	}
}
