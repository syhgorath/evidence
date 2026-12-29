package watch

// Takip kimliği (docs/izleme.md "Takip", adım 2): seçilen öğelerden işin kimliği ("PR #387", dal adı) çıkarılır;
// öğeler kaybolunca (kart başka sütuna/görünüme geçti, arayüz yeniden çizildi) pencerede o kimliği taşıyan aynı
// türden kapsayıcı aranır ve seçilen öğeler onun içinde rolleri ve yazılarıyla yeniden bulunur. Ağaç dışarıdan
// verilir (macOS'ta erişilebilirlik).

import (
	"regexp"
	"strings"
)

// NodeInfo: öğenin rolü, yazısı (başlık, etiket, değer) ve bağlantıysa adresi.
type NodeInfo struct{ Role, Text, URL string }

// TextTree: yazıları okunabilen ağaç. Children'ın döndürdükleri çağıranındır (Release).
type TextTree[H any] interface {
	Tree[H]
	Children(h H) []H
	Info(h H) NodeInfo
}

// Ident: takip edilen işin kimliği ve seçilen öğelerin kimliği taşıyan kapsayıcıya (kapsam) göre yeri.
type Ident struct {
	Key      string     // "PR #387", "#387", "feat/takip"
	Scope    string     // kapsamın rolü (kart)
	KeyDepth int        // kimliği taşıyan yazı kapsamın kaç seviye altında (yeniden bulmada önce o seviyeye çıkılır)
	Up       []int      // her seçilen öğeden kapsama kaç seviye (0: öğenin kendisi)
	Sigs     []NodeInfo // her seçilen öğenin rolü ve yazısı
	Flat     bool       // kart ağaçta yok: kapsamın çocuklarının bir dizisi (card.go)
}

const (
	maxScopeUp  = 4    // kimlik en çok bu kadar üst kapsayıcıda aranır
	maxSubtree  = 300  // kapsamın yazısı için en çok bu kadar öğe okunur
	maxRefind   = 5000 // yeniden bulmada pencerede en çok bu kadar öğe gezilir
	maxRefindUp = 8    // kimliği taşıyan yazıdan kapsama en çok bu kadar çıkılır
)

var (
	numKey    = regexp.MustCompile(`(?i)(?:\b(PR|MR|issue)\s*)?#(\d{1,7})\b`) // "✓ #216 feat/x": numaranın önü işaret olabilir
	branchKey = regexp.MustCompile(`\b(?:feat|fix|chore|docs|refactor|test|perf|ci|build|release|hotfix)/[\w.\-/]*\w`)
)

// FindKey: yazıdaki iş kimliği: önce "PR #387" / "#387", yoksa dal adı ("feat/takip"); yoksa "".
func FindKey(text string) string {
	if m := numKey.FindStringSubmatch(text); m != nil {
		if m[1] != "" {
			return strings.ToUpper(m[1]) + " #" + m[2]
		}
		return "#" + m[2]
	}
	return branchKey.FindString(text)
}

// HasKey: yazı kimliği içeriyor mu ("PR #387" "#3871"de geçmez; "#387" "PR #387"de geçer).
func HasKey(text, key string) bool { return keyMatcher(key)(text) }

// keyMatcher: kimliği arayan eşleştirici (gezinti boyunca bir kez kurulur).
func keyMatcher(key string) func(string) bool {
	if key == "" {
		return func(string) bool { return false }
	}
	num := key[strings.LastIndex(key, " ")+1:]
	var re *regexp.Regexp
	if strings.HasPrefix(num, "#") {
		re = regexp.MustCompile(regexp.QuoteMeta(num) + `(?:\D|$)`)
	} else {
		re = regexp.MustCompile(regexp.QuoteMeta(key) + `(?:[^\w.\-/]|$)`)
	}
	return re.MatchString
}

// Anchor: seçilen öğelerin kimliği: ilk öğeden yukarı doğru, yazısında (kendisi ve içindekiler) kimlik geçen en küçük
// kapsayıcıdan karta çıkılır (cardAt); bütün seçilen öğeler onun içinde olmalı. Bulunamazsa false.
func Anchor[H any](t TextTree[H], picked []H) (Ident, bool) {
	if len(picked) == 0 {
		return Ident{}, false
	}
	chain := ancestors(t, picked[0], maxScopeUp) // chain[0] öğenin kendisi
	defer releaseFrom(t, chain, 1)
	for i, a := range chain {
		key := FindKey(subtreeText(t, a, maxSubtree))
		if key == "" {
			continue
		}
		c, ok := cardAt(t, chain, i, key)
		if !ok {
			return Ident{}, false
		}
		return identIn(t, picked, chain[c.level], c)
	}
	return Ident{}, false
}

// identIn: seçilen öğelerin scope'a göre kimliği; aynı kartta değillerse false.
func identIn[H any](t TextTree[H], picked []H, scope H, c card) (Ident, bool) {
	id := Ident{Key: c.key, Scope: t.Info(scope).Role, KeyDepth: keyDepth(t, scope, c.key), Flat: c.flat}
	for _, p := range picked {
		up, ok := levelsTo(t, p, scope, maxScopeUp)
		if !ok || (c.flat && !inFlat(t, p, up, c.key)) {
			return Ident{}, false
		}
		id.Up = append(id.Up, up)
		id.Sigs = append(id.Sigs, t.Info(p))
	}
	return id, true
}

// inFlat: p, up seviye üstündeki kapsamda key'in dizisinde mi.
func inFlat[H any](t TextTree[H], p H, up int, key string) bool {
	if up == 0 {
		return false
	}
	run, ok := Members(t, p, Ident{Key: key, Up: []int{up}, Flat: true})
	releaseFrom(t, run, 0)
	return ok
}

// Refind: root'un (pencere) içinde kimliği taşıyan kapsamı ve onun içinde seçilen öğeleri bulur: kimliği taşıyan
// yazıdan yukarı, kapsamın rolündeki ve seçilen öğelerin hepsini içeren ilk kapsayıcı (başlık grubu değil kart).
// Dönen tutamaklar çağıranındır; bulunamazsa false.
func Refind[H any](t TextTree[H], root H, id Ident) ([]H, bool) {
	var found []H
	has := keyMatcher(id.Key)
	walk(t, root, maxRefind, func(n H) bool {
		if !has(t.Info(n).Text) {
			return true
		}
		chain := ancestors(t, n, maxRefindUp)
		defer releaseFrom(t, chain, 1)
		if id.Flat {
			found = refindFlat(t, chain, id)
			return found == nil
		}
		if d := id.KeyDepth; d < len(chain) && t.Info(chain[d]).Role == id.Scope { // yapı aynıysa tam yeri
			if els, ok := pickIn(t, chain[d:d+1], id); ok {
				found = els
				return false
			}
		}
		for i, a := range chain {
			if t.Info(a).Role != id.Scope {
				continue
			}
			if els, ok := pickIn(t, chain[i:i+1], id); ok {
				found = els
				return false
			}
		}
		return true
	})
	return found, found != nil
}

// refindFlat: kimliği taşıyan yazının (chain[0]) kart dizisinde seçilen öğeler; yoksa nil.
func refindFlat[H any](t TextTree[H], chain []H, id Ident) []H {
	for i := 1; i < len(chain); i++ {
		if t.Info(chain[i]).Role != id.Scope {
			continue
		}
		run, ok := flatCard(t, chain[i], chain[i-1], id.Key)
		if !ok {
			continue
		}
		els, ok := pickIn(t, run, id)
		releaseFrom(t, run, 0)
		if ok {
			return els
		}
	}
	return nil
}

// pickIn: kartın (scope: kapsam ya da dizi) içinde seçilen öğeler (Up 0: kapsamın kendisi); biri eksikse hiçbiri (false).
func pickIn[H any](t TextTree[H], scope []H, id Ident) ([]H, bool) {
	var out []H
	for i, sig := range id.Sigs {
		if id.Up[i] == 0 {
			out = append(out, t.Retain(scope[0]))
			continue
		}
		el, ok := findSig(t, scope, sig, id.Key)
		if !ok {
			for _, h := range out {
				t.Release(h)
			}
			return nil, false
		}
		out = append(out, el)
	}
	return out, true
}

// ScopeOf: seçilen öğeden kapsama (up seviye yukarı) çıkar; sahiplik çağıranın.
func ScopeOf[H any](t TextTree[H], el H, up int) (H, bool) {
	chain := ancestors(t, el, up)
	if len(chain) != up+1 {
		releaseFrom(t, chain, 1)
		var zero H
		return zero, false
	}
	scope := t.Retain(chain[up])
	releaseFrom(t, chain, 1)
	return scope, true
}

// controlRoles: yazısı durum sayılmayan öğeler ("Kuyruktan çıkar" düğmesi PR'ı kuyrukta göstermesin).
var controlRoles = map[string]bool{"AXButton": true, "AXMenuButton": true, "AXPopUpButton": true, "AXCheckBox": true,
	"AXRadioButton": true, "AXMenuItem": true}

// StateText: kapsamın düğme dışı yazıları ve bağlantı adresleri (durum ve PR adresi bunlardan okunur).
func StateText[H any](t TextTree[H], scope H) string {
	var b strings.Builder
	walk(t, scope, maxSubtree, func(x H) bool {
		info := t.Info(x)
		if !controlRoles[info.Role] && info.Text != "" {
			b.WriteString(info.Text)
			b.WriteByte('\n')
		}
		if info.URL != "" {
			b.WriteString(info.URL)
			b.WriteByte('\n')
		}
		return true
	})
	return b.String()
}

// findSig: kartın içinde rolü ve yazısı aynı öğe; sahiplik çağıranın. Kimliği taşıyan yazı durumla değişir
// ("PR #301 · CI Çalışıyor" → "… CI Failed"): aynısı yoksa kimliği taşıyan aynı roldeki öğe.
func findSig[H any](t TextTree[H], scope []H, sig NodeInfo, key string) (H, bool) {
	out, ok := findIn(t, scope, func(n NodeInfo) bool { return n == sig })
	if has := keyMatcher(key); !ok && has(sig.Text) {
		return findIn(t, scope, func(n NodeInfo) bool { return n.Role == sig.Role && has(n.Text) })
	}
	return out, ok
}

func findIn[H any](t TextTree[H], scope []H, match func(NodeInfo) bool) (out H, ok bool) {
	for _, s := range scope {
		walk(t, s, maxSubtree, func(n H) bool {
			if match(t.Info(n)) {
				out, ok = t.Retain(n), true
			}
			return !ok
		})
		if ok {
			break
		}
	}
	return out, ok
}

// ancestors: h ve en çok n üst öğesi; chain[0] h'nin kendisidir (sahipliği çağıranda kalır), diğerleri yenidir.
func ancestors[H any](t TextTree[H], h H, n int) []H {
	chain := []H{h}
	for i := 0; i < n; i++ {
		p, ok := t.Parent(chain[len(chain)-1])
		if !ok {
			break
		}
		chain = append(chain, p)
	}
	return chain
}

func releaseFrom[H any](t TextTree[H], hs []H, from int) {
	for _, h := range hs[from:] {
		t.Release(h)
	}
}

// levelsTo: h'den yukarı a'ya kaç seviye (en çok n).
func levelsTo[H any](t TextTree[H], h, a H, n int) (int, bool) {
	chain := ancestors(t, h, n)
	defer releaseFrom(t, chain, 1)
	for i, x := range chain {
		if t.Same(x, a) {
			return i, true
		}
	}
	return 0, false
}

// keyDepth: kapsamın içinde kimliği kendi yazısında taşıyan ilk öğenin derinliği (kapsamın kendisi 0).
func keyDepth[H any](t TextTree[H], scope H, key string) int {
	has := keyMatcher(key)
	type item struct {
		h     H
		depth int
	}
	if has(t.Info(scope).Text) {
		return 0
	}
	var queue []item
	for _, c := range t.Children(scope) {
		queue = append(queue, item{c, 1})
	}
	depth, seen := 0, 0
	for len(queue) > 0 {
		x := queue[0]
		queue = queue[1:]
		seen++
		if depth == 0 && seen <= maxSubtree {
			if has(t.Info(x.h).Text) {
				depth = x.depth
			} else {
				for _, c := range t.Children(x.h) {
					queue = append(queue, item{c, x.depth + 1})
				}
			}
		}
		t.Release(x.h)
	}
	return depth
}

// subtreeText: h'nin ve içindekilerin yazıları (en çok n öğe).
func subtreeText[H any](t TextTree[H], h H, n int) string {
	var b strings.Builder
	walk(t, h, n, func(x H) bool {
		if s := t.Info(x).Text; s != "" {
			b.WriteString(s)
			b.WriteByte('\n')
		}
		return true
	})
	return b.String()
}

// walk: h'den başlayarak genişlik öncelikli en çok n öğe gezer; visit false dönerse durur. h'nin sahipliği
// çağıranda kalır; gezilen diğer öğeler bırakılır (visit'te tutulacaksa Retain).
func walk[H any](t TextTree[H], h H, n int, visit func(H) bool) {
	if !visit(h) {
		return
	}
	queue := t.Children(h)
	seen := 1
	for len(queue) > 0 {
		x := queue[0]
		queue = queue[1:]
		seen++
		cont := seen <= n && visit(x)
		if cont {
			queue = append(queue, t.Children(x)...)
		}
		t.Release(x)
		if !cont {
			for _, q := range queue {
				t.Release(q)
			}
			return
		}
	}
}
