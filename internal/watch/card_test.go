package watch

import (
	"fmt"
	"strings"
	"testing"

	"evidence/internal/store"
)

// flatTree: GitArc'ın tuvali macOS'un gördüğü haliyle (gerçek ağaçtan, 2026-12-29): kartların kapsayıcısı yok,
// bütün kartların yazı ve düğmeleri "tuval" grubunun çocukları; yalnız kart başlığı (cap-head) ayrı bir grup.
// Haplar burada bitişik (20 pt): komşu karttan boşluk değil numara ayırmalı.
type flatTree struct {
	infoTree
	kids map[string][]string // belge sırası
}

func (f flatTree) Children(h string) []string {
	for _, k := range f.kids[h] {
		f.held[k]++
	}
	return append([]string(nil), f.kids[h]...)
}

func newFlatTree(ci string) flatTree {
	f := flatTree{infoTree{&fakeTree{parent: map[string]string{}, rect: map[string]store.XRayRect{}, held: map[string]int{}},
		map[string]NodeInfo{}}, map[string][]string{}}
	add := func(parent, id, role, text string, x, y, w, h int) {
		f.parent[id], f.kids[parent] = parent, append(f.kids[parent], id)
		f.rect[id], f.info[id] = store.XRayRect{X: x, Y: y, W: w, H: h}, NodeInfo{Role: role, Text: text}
	}
	const text, button = "AXStaticText", "AXButton"
	f.info["pencere"], f.rect["pencere"] = NodeInfo{Role: "AXWindow", Text: "GitArc"}, store.XRayRect{W: 1400, H: 900}
	add("pencere", "sayfa", "AXWebArea", "", 60, 679, 1320, 500)
	add("sayfa", "tuval", "AXGroup", "Parabolik Git Dallanma Grafiği", 60, 679, 1320, 404)
	add("tuval", "ad216", text, "✓ #216 feat/duvar-kura…", 88, 727, 73, 12)
	add("tuval", "yazar216", text, "@syhgora…", 174, 727, 51, 12)
	add("tuval", "diff216", button, "🔍", 234, 722, 22, 22)
	add("tuval", "ad207", text, "✓ #207 fix/knock-sizin…", 276, 727, 73, 12)
	add("tuval", "yazar207", text, "@syhgora…", 362, 727, 51, 12)
	add("tuval", "diff207", button, "🔍", 422, 722, 22, 22)
	for i, n := range []string{"301", "302"} {
		x, state := 89+270*i, "CI Failed"
		if i == 0 {
			state = ci
		}
		add("tuval", "bas"+n, "AXGroup", "", x, 806, 270, 21)
		add("bas"+n, "dal"+n, text, "feat/kapandı-"+n, x, 807, 47, 17)
		add("bas"+n, "rozet"+n, text, "PR #"+n+" · "+state, x+115, 811, 130, 12)
		add("tuval", "uzak"+n, text, "☁ PR #"+n, x+7, 833, 50, 12)
		add("tuval", "konu"+n, text, "fix(sekme): closed tab", x, 849, 270, 15)
		add("tuval", "merge"+n, button, "Merge", x, 891, 171, 21)
		add("tuval", "sil"+n, button, "🗑️", x+240, 890, 30, 23)
	}
	add("tuval", "uzakyazi", text, "main", 900, 1000, 30, 12)
	return f
}

func members(t *testing.T, f flatTree, el string, id Ident) string {
	t.Helper()
	got, ok := Members[string](f, el, id)
	if !ok {
		t.Fatalf("%s: kart yok (%+v)", el, id)
	}
	for _, h := range got {
		f.Release(h)
	}
	return strings.Join(got, " ")
}

// Kart ağaçta yoksa seçilen yazı ya da düğmeden kartın tamamı bulunur, komşu karta geçilmez (gerçek kullanım, GitArc:
// kapsam 68×6'lık yazıda kalıyordu; düğme seçilince tuvaldeki ilk PR izleniyordu).
func TestAnchorFlatCard(t *testing.T) {
	const card301 = "bas301 uzak301 konu301 merge301 sil301"
	for _, c := range []struct{ pick, key, want string }{
		{"ad216", "#216", "ad216 yazar216 diff216"},
		{"diff207", "#207", "ad207 yazar207 diff207"},
		{"merge301", "PR #301", card301},
		{"rozet301", "PR #301", card301},
		{"uzak301", "PR #301", card301},
		{"sil302", "PR #302", "bas302 uzak302 konu302 merge302 sil302"},
	} {
		f := newFlatTree("CI Çalışıyor")
		f.held[c.pick] = 1
		id, ok := Anchor[string](f, []string{c.pick})
		if !ok || id.Key != c.key || !id.Flat {
			t.Errorf("%s: kimlik %+v %v, beklenen %s", c.pick, id, ok, c.key)
			continue
		}
		if got := members(t, f, c.pick, id); got != c.want {
			t.Errorf("%s: kart %q, beklenen %q", c.pick, got, c.want)
		}
		f.leaks(t, c.pick)
	}
}

// Hiçbir karta ait olmayan öğe ve tuvalin kendisi bir işin kimliğini almaz; iki ayrı kartın öğeleri tek iş sayılmaz.
func TestAnchorFlatRefuses(t *testing.T) {
	for _, picked := range [][]string{{"uzakyazi"}, {"tuval"}, {"merge301", "merge302"}} {
		f := newFlatTree("CI Çalışıyor")
		for _, p := range picked {
			f.held[p] = 1
		}
		if id, ok := Anchor[string](f, picked); ok {
			t.Errorf("%v: %+v", picked, id)
		}
		f.leaks(t, picked...)
	}
}

// Kart ağaçta varsa seçilen başlık yazısından karta çıkılır (başlık grubunda kalınmaz).
func TestAnchorClimbsToCard(t *testing.T) {
	f := cardTree("", "PR #387", 100)
	f.held["baslik"] = 1
	id, ok := Anchor[string](f, []string{"baslik"})
	if !ok || id.Flat || id.Up[0] != 2 || id.KeyDepth != 2 {
		t.Fatalf("%+v %v", id, ok)
	}
	f.leaks(t, "baslik")
}

// Tuval yeniden çizildi, rozetin yazısı değişti: seçilen rozet ve düğme kendi kartında bulunur.
func TestRefindFlatCard(t *testing.T) {
	f := newFlatTree("CI Çalışıyor")
	f.held["rozet301"], f.held["merge301"] = 1, 1
	id, ok := Anchor[string](f, []string{"rozet301", "merge301"})
	if !ok {
		t.Fatal("kimlik yok")
	}
	g := newFlatTree("CI Failed")
	g.held["pencere"] = 1
	got, ok := Refind[string](g, "pencere", id)
	if !ok || fmt.Sprint(got) != "[rozet301 merge301]" {
		t.Fatalf("%v %v", got, ok)
	}
	g.leaks(t, "pencere", "rozet301", "merge301")
}

// Kartın durumu rozetten okunur; dal adı ("feat/kapandı-…") ve commit başlığı ("closed tab") durum sayılmaz.
func TestFlatCardState(t *testing.T) {
	f := newFlatTree("CI Çalışıyor")
	f.held["merge301"] = 1
	id, _ := Anchor[string](f, []string{"merge301"})
	got, _ := Members[string](f, "merge301", id)
	text := ""
	for _, h := range got {
		text += StateText[string](f, h)
	}
	if st, ok := ScreenState(text); !ok || st != StCIRunning {
		t.Fatalf("durum %q %v\n%s", st, ok, text)
	}
}
