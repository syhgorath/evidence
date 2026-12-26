package watch

import "evidence/internal/store"

// SnapNode: pencere ağacının bir öğesi. Dizi ön sıralıdır (kapsayıcı önce, sonra içindekiler; sayfada sonra gelen
// üstte çizilir). Parent: kapsayıcının sırası, kökte -1.
type SnapNode struct {
	Rect   store.XRayRect
	Role   string
	Parent int
}

// areaRoles: noktadaki öğe bunlardan biriyse daha içte ya da üstte asıl öğe olabilir.
var areaRoles = map[string]bool{"AXImage": true, "AXGroup": true, "AXWebArea": true, "AXScrollArea": true,
	"AXWindow": true, "AXTabGroup": true, "AXToolbar": true}

// Deeper: "noktadaki öğe" cevabını ağaçla düzeltir. Tarayıcı, büyük bir çizimin üstüne yerleştirilmiş düğmede alttaki
// çizimi dönebiliyor. hit bir alan öğesiyse, ondan sonra gelen, noktayı içeren ve daha küçük olan en küçük öğe;
// yoksa hit. Kapsayıcısı noktayı içermeyen öğe sayılmaz (kaydırılıp görünmez olmuştur).
func Deeper(ns []SnapNode, hit, x, y int) int {
	if hit < 0 || hit >= len(ns) || !areaRoles[ns[hit].Role] {
		return hit
	}
	best, bestArea := hit, ns[hit].Rect.W*ns[hit].Rect.H
	for i := hit + 1; i < len(ns); i++ {
		r := ns[i].Rect
		if r.W < minPick || r.H < minPick || r.W*r.H >= bestArea || !within(r, x, y) || !shown(ns, i, hit, x, y) {
			continue
		}
		best, bestArea = i, r.W*r.H
	}
	return best
}

func within(r store.XRayRect, x, y int) bool {
	return x >= r.X && y >= r.Y && x < r.X+r.W && y < r.Y+r.H
}

// shown: i'nin kapsayıcıları (hit'ten önce gelenlere kadar) noktayı içeriyor.
func shown(ns []SnapNode, i, hit, x, y int) bool {
	for p := ns[i].Parent; p > hit; p = ns[p].Parent {
		if !within(ns[p].Rect, x, y) {
			return false
		}
	}
	return true
}
