package watch

// Takip kapsamı: kimliği taşıyan yazıdan kartın tamamına çıkmak. İki durum var: kart ağaçta bir kapsayıcıdır (ona
// çıkılır), ya da ağaçta kart yoktur: web arayüzü kartların yazı ve düğmelerini ortak bir kapsayıcıya yan yana
// dizer (GitArc'ın tuvali: bütün kartlar tek AXGroup'un çocukları). İkincide kart, kimliği taşıyan çocuktan
// başlayıp başka kimliğe ya da boşluğa kadar süren çocuk dizisidir (Ident.Flat).

import (
	"strings"

	"evidence/internal/store"
)

const (
	maxCardW = 520 // bundan büyük kapsayıcı kart sayılmaz (nokta; yakınlaştırılmış kart da sığar)
	maxCardH = 280
	cardGap  = 36 // dizide komşu öğeler arasındaki en büyük boşluk (nokta; satırı eksik GitArc kartında 27)
	maxRun   = 60 // dizide en çok bu kadar çocuğa bakılır
)

// pageRoles: kart olamayacak, içine de çıkılmayan kapsayıcılar.
var pageRoles = map[string]bool{"AXWindow": true, "AXWebArea": true, "AXScrollArea": true, "AXApplication": true}

// card: chain[level] kapsamdır; flat ise kart onun çocuklarının bir dizisidir.
type card struct {
	level int
	key   string
	flat  bool
}

// cardAt: chain[i] yazısında kimlik (key) geçen ilk kapsayıcı; ondan kartın tamamına çıkar. Kart düğmesi olan ilk
// kapsayıcıdır. Seçilen öğenin hangi karta ait olduğu bilinemiyorsa false (yanlış işi izlemektense hiç izleme).
func cardAt[H any](t TextTree[H], chain []H, i int, key string) (card, bool) {
	if !fitsCard(t, chain[i]) {
		if i > 0 {
			if _, k, ok := runKey(t, chain[i], chain[i-1]); ok {
				return card{i, k, true}, true
			}
		}
		return card{i, key, false}, !otherKey(subtreeText(t, chain[i], maxSubtree), key)
	}
	for ; i+1 < len(chain) && !hasControl(t, chain[i]); i++ {
		p := chain[i+1]
		if pageRoles[t.Info(p).Role] {
			break
		}
		if fitsCard(t, p) && !otherKey(subtreeText(t, p, maxSubtree), key) {
			continue
		}
		if n, k, ok := runKey(t, p, chain[i]); ok && n > 1 {
			return card{i + 1, k, true}, true
		}
		break
	}
	return card{i, key, false}, true
}

func fitsCard[H any](t TextTree[H], h H) bool {
	r, ok := t.Rect(h)
	return ok && r.W <= maxCardW && r.H <= maxCardH
}

func hasControl[H any](t TextTree[H], h H) bool {
	found := false
	walk(t, h, maxSubtree, func(x H) bool {
		found = controlRoles[t.Info(x).Role]
		return !found
	})
	return found
}

// sameKey: aynı iş mi ("PR #301" ile "#301" aynıdır).
func sameKey(a, b string) bool {
	return a[strings.LastIndex(a, " ")+1:] == b[strings.LastIndex(b, " ")+1:]
}

// rivalKey: k, key'den başka bir kartın kimliği mi (numaralı kartta dal adı ayrı kart sayılmaz).
func rivalKey(k, key string) bool {
	return k != "" && !sameKey(k, key) && strings.Contains(k, "#") == strings.Contains(key, "#")
}

func otherKey(text, key string) bool {
	for _, line := range strings.Split(text, "\n") {
		if rivalKey(FindKey(line), key) {
			return true
		}
	}
	return false
}

// runKey: child'ın parent içindeki kart dizisinin uzunluğu ve kimliği.
func runKey[H any](t TextTree[H], parent, child H) (int, string, bool) {
	run, key, ok := cardRun(t, parent, child)
	releaseFrom(t, run, 0)
	return len(run), key, ok
}

// cardRun: parent'ın çocuklarından child'ın kartını oluşturanlar (sahiplik çağıranın) ve kartın kimliği.
func cardRun[H any](t TextTree[H], parent, child H) ([]H, string, bool) {
	kids := t.Children(parent)
	at := -1
	for i, k := range kids {
		if t.Same(k, child) {
			at = i
			break
		}
	}
	from, key := runStart(t, kids, at)
	to := from
	if key != "" {
		to = runEnd(t, kids, from, key)
	}
	if key == "" || at >= to {
		releaseFrom(t, kids, 0)
		return nil, "", false
	}
	releaseFrom(t, kids[:from], 0)
	releaseFrom(t, kids, to)
	return kids[from:to:to], key, true
}

// runStart: at'ten geriye doğru kartın kimliğini taşıyan ilk çocuk; aynı kimlik kartta yinelenebilir ("☁ PR #301").
func runStart[H any](t TextTree[H], kids []H, at int) (int, string) {
	from, key := 0, ""
	for i := at; i >= 0 && i > at-maxRun; i-- {
		k := FindKey(subtreeText(t, kids[i], maxSubtree))
		switch {
		case k == "":
		case key == "" || sameKey(k, key):
			from, key = i, k
		case rivalKey(k, key):
			return from, key
		}
	}
	return from, key
}

// runEnd: from'dan başlayan kartın bittiği yer: başka kimlik, boşluk ya da karttan büyük alan.
func runEnd[H any](t TextTree[H], kids []H, from int, key string) int {
	u, _ := t.Rect(kids[from])
	for i := from + 1; i < len(kids); i++ {
		r, ok := t.Rect(kids[i])
		if !ok {
			return i
		}
		n := Union(u, r)
		if i-from >= maxRun || !closeTo(u, r) || n.W > maxCardW || n.H > maxCardH ||
			rivalKey(FindKey(subtreeText(t, kids[i], maxSubtree)), key) {
			return i
		}
		u = n
	}
	return len(kids)
}

func closeTo(a, b store.XRayRect) bool {
	return b.X-(a.X+a.W) <= cardGap && a.X-(b.X+b.W) <= cardGap && b.Y-(a.Y+a.H) <= cardGap && a.Y-(b.Y+b.H) <= cardGap
}

// Members: seçilen ilk öğeden (el) kartı oluşturan öğeler: kapsamın kendisi ya da çocuklarının dizisi; sahiplik çağıranın.
func Members[H any](t TextTree[H], el H, id Ident) ([]H, bool) {
	up := id.Up[0]
	if !id.Flat {
		scope, ok := ScopeOf(t, el, up)
		if !ok {
			return nil, false
		}
		return []H{scope}, true
	}
	chain := ancestors(t, el, up)
	defer releaseFrom(t, chain, 1)
	if len(chain) != up+1 {
		return nil, false
	}
	return flatCard(t, chain[up], chain[up-1], id.Key)
}

// flatCard: child'ın dizisi, kimliği key ise.
func flatCard[H any](t TextTree[H], parent, child H, key string) ([]H, bool) {
	run, k, ok := cardRun(t, parent, child)
	if ok && !sameKey(k, key) {
		releaseFrom(t, run, 0)
		return nil, false
	}
	return run, ok
}
