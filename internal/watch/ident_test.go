package watch

import (
	"sort"
	"testing"

	"evidence/internal/store"
)

// Kart ağacı: pencere > liste > kart(AXGroup) > üst(AXGroup) > başlık("PR #387 · Parsel"); sarma > Create PR; Merge.
// Başlığın hemen üstündeki grup (üst) düğmeleri içermez: kapsam kart olmalı. infoTree,
// pick_test.go'daki fakeTree'ye çocuk ve yazı ekler (sahiplik sayımı ortak).
type infoTree struct {
	*fakeTree
	info map[string]NodeInfo
}

func (f infoTree) Children(h string) []string {
	var out []string
	for id, p := range f.parent {
		if p == h {
			out = append(out, id)
			f.held[id]++
		}
	}
	sort.Strings(out)
	return out
}

func (f infoTree) Info(h string) NodeInfo { return f.info[h] }

func cardTree(prefix, key string, x int) infoTree {
	r := func(x, y, w, h int) store.XRayRect { return store.XRayRect{X: x, Y: y, W: w, H: h} }
	k, hd, b, s, c, m := prefix+"kart", prefix+"ust", prefix+"baslik", prefix+"sarma", prefix+"create", prefix+"merge"
	f := &fakeTree{
		parent: map[string]string{"liste": "pencere", k: "liste", hd: k, b: hd, s: k, c: s, m: k},
		rect: map[string]store.XRayRect{"pencere": r(0, 0, 800, 600), "liste": r(0, 0, 800, 600), k: r(x, 100, 300, 120),
			hd: r(x+5, 102, 290, 20), b: r(x+10, 105, 200, 15), s: r(x+10, 130, 100, 30), c: r(x+10, 130, 100, 30), m: r(x+150, 130, 100, 30)},
		held: map[string]int{},
	}
	return infoTree{f, map[string]NodeInfo{"pencere": {Role: "AXWindow", Text: "GitArc"}, "liste": {Role: "AXList"},
		k: {Role: "AXGroup"}, hd: {Role: "AXGroup"}, b: {Role: "AXStaticText", Text: key + " · Parsel"}, s: {Role: "AXGroup"},
		c: {Role: "AXButton", Text: "Create PR"}, m: {Role: "AXButton", Text: "Merge"}}}
}

func TestFindKey(t *testing.T) {
	for in, want := range map[string]string{
		"PR #387 · Parsel": "PR #387", "pr  #12 açık": "PR #12", "Issue #9": "ISSUE #9", "kuyruk #44 durdu": "#44",
		"✓ #216 feat/duvar-kura…": "#216", "#7 hazır": "#7", "(#8)": "#8",
		"dal feat/takip-modu hazır": "feat/takip-modu", "fix/ci. bitti": "fix/ci", "renk #fff": "", "sürüm 1.2": "",
	} {
		if got := FindKey(in); got != want {
			t.Errorf("FindKey(%q) = %q, beklenen %q", in, got, want)
		}
	}
	if !HasKey("PR #387 · Parsel", "#387") || HasKey("PR #3871", "PR #387") || !HasKey("dal feat/takip, açık", "feat/takip") ||
		HasKey("feat/takip-2", "feat/takip") {
		t.Error("HasKey sınırları yanlış")
	}
}

func TestAnchorFindsCardKey(t *testing.T) {
	f := cardTree("", "PR #387", 100)
	f.held["create"], f.held["merge"] = 1, 1 // seçimin tutamakları (çağıranın)
	id, ok := Anchor[string](f, []string{"create", "merge"})
	if !ok || id.Key != "PR #387" || id.Scope != "AXGroup" || id.KeyDepth != 2 || len(id.Up) != 2 || id.Up[0] != 2 || id.Up[1] != 1 ||
		id.Sigs[0] != (NodeInfo{Role: "AXButton", Text: "Create PR"}) {
		t.Fatalf("%+v %v", id, ok)
	}
	f.leaks(t, "create", "merge")
}

func TestAnchorWithoutKey(t *testing.T) {
	f := cardTree("", "Parsel kartı", 100)
	f.held["create"] = 1
	if id, ok := Anchor[string](f, []string{"create"}); ok {
		t.Fatalf("kimlik yokken: %+v", id)
	}
	f.leaks(t, "create")
}

// Arayüz yeniden çizildi: aynı kart yeni öğelerle başka yerde; önünde benzer numaralı (#3871) başka kart var.
func TestRefindAfterRebuild(t *testing.T) {
	id := Ident{Key: "PR #387", Scope: "AXGroup", KeyDepth: 2, Up: []int{2, 1},
		Sigs: []NodeInfo{{Role: "AXButton", Text: "Create PR"}, {Role: "AXButton", Text: "Merge"}}}
	f := cardTree("b", "PR #387", 500)
	decoy := cardTree("a", "PR #3871", 100) // BFS'de önce gelir
	for k, v := range decoy.parent {
		f.parent[k], f.rect[k], f.info[k] = v, decoy.rect[k], decoy.info[k]
	}
	f.held["pencere"] = 1
	got, ok := Refind[string](f, "pencere", id)
	if !ok || len(got) != 2 || got[0] != "bcreate" || got[1] != "bmerge" {
		t.Fatalf("yeniden bulma: %v %v", got, ok)
	}
	f.leaks(t, "pencere", "bcreate", "bmerge")
	if _, ok := Refind[string](f, "pencere", Ident{Key: "PR #999", Scope: "AXGroup", Up: []int{0}, Sigs: []NodeInfo{{}}}); ok {
		t.Fatal("olmayan kimlik bulundu")
	}
	f.leaks(t, "pencere", "bcreate", "bmerge")
}

// Kapsamın kendisi seçildiyse (Up 0) kapsam döner.
func TestRefindScopeItself(t *testing.T) {
	f := cardTree("", "PR #387", 300)
	f.held["pencere"] = 1
	got, ok := Refind[string](f, "pencere", Ident{Key: "PR #387", Scope: "AXGroup", KeyDepth: 2, Up: []int{0}, Sigs: []NodeInfo{{Role: "AXGroup"}}})
	if !ok || len(got) != 1 || got[0] != "kart" {
		t.Fatalf("%v %v", got, ok)
	}
	f.leaks(t, "pencere", "kart")
}

// Yapı değişti (kimliğin derinliği tutmuyor): başlığın üstündeki grup düğmeleri içermediği için atlanır, kart bulunur.
func TestRefindStructureChanged(t *testing.T) {
	f := cardTree("", "PR #387", 300)
	f.held["pencere"] = 1
	id := Ident{Key: "PR #387", Scope: "AXGroup", KeyDepth: 1, Up: []int{2}, Sigs: []NodeInfo{{Role: "AXButton", Text: "Create PR"}}}
	got, ok := Refind[string](f, "pencere", id)
	if !ok || len(got) != 1 || got[0] != "create" {
		t.Fatalf("%v %v", got, ok)
	}
	f.leaks(t, "pencere", "create")
}

// Kartın durumu düğme dışı yazılardan: "Kuyruktan çıkar" düğmesi açık PR'ı kuyrukta göstermemeli; bağlantının
// adresi PR adresi için okunur.
func TestStateTextSkipsControls(t *testing.T) {
	f := cardTree("", "PR #387", 100)
	f.parent["cikar"], f.info["cikar"] = "kart", NodeInfo{Role: "AXButton", Text: "Kuyruktan çıkar"}
	f.parent["durum"], f.info["durum"] = "kart", NodeInfo{Role: "AXStaticText", Text: "açık"}
	f.parent["link"], f.info["link"] = "kart", NodeInfo{Role: "AXLink", Text: "#387", URL: "https://github.com/acme/app/pull/387"}
	f.held["merge"] = 1
	scope, ok := ScopeOf[string](f, "merge", 1)
	if !ok || scope != "kart" {
		t.Fatalf("kapsam: %v %v", scope, ok)
	}
	text := StateText[string](f, scope)
	if st, _ := ScreenState(text); st != StOpen {
		t.Fatalf("durum %q; düğme yazısı sayıldı mı?\n%s", st, text)
	}
	if PRURL(text, "PR #387") != "https://github.com/acme/app/pull/387" {
		t.Fatalf("PR adresi okunmadı:\n%s", text)
	}
	f.Release(scope)
	f.leaks(t, "merge")
}
