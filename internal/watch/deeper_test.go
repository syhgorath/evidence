package watch

import (
	"testing"

	"evidence/internal/store"
)

// GitArc'ın yapısı: sayfa > çizim (bütün tuval), sonra tuvalin üstüne yerleştirilmiş araç çubuğu ve düğme.
func TestDeeper(t *testing.T) {
	r := func(x, y, w, h int) store.XRayRect { return store.XRayRect{X: x, Y: y, W: w, H: h} }
	ns := []SnapNode{
		{r(0, 0, 1800, 900), "AXWebArea", -1},
		{r(300, 300, 50, 20), "AXButton", 0},     // 1: tuvalden önce gelir: tuvalin altında
		{r(0, 0, 1800, 660), "AXImage", 0},       // 2: tuval
		{r(200, 10, 120, 30), "AXGroup", 0},      // 3: araç çubuğu
		{r(210, 14, 90, 20), "AXButton", 3},      // 4: Geçmiş
		{r(0, 600, 300, 60), "AXScrollArea", 0},  // 5: liste
		{r(10, 200, 100, 20), "AXStaticText", 5}, // 6: listede kaydırılıp görünmez olmuş satır
	}
	for _, c := range []struct {
		name            string
		hit, x, y, want int
	}{
		{"tuvalin üstündeki düğme", 2, 250, 20, 4},
		{"çubuğun boş yeri", 2, 205, 12, 3},
		{"boş tuval", 2, 900, 300, 2},
		{"tuvalin altında kalan düğme seçilmez", 2, 310, 305, 2},
		{"kaydırılıp görünmeyen satır seçilmez", 2, 20, 205, 2},
		{"cevap zaten düğme", 4, 250, 20, 4},
		{"ağaçta bulunamadı", -1, 250, 20, -1},
	} {
		if got := Deeper(ns, c.hit, c.x, c.y); got != c.want {
			t.Errorf("%s: %d, beklenen %d", c.name, got, c.want)
		}
	}
}
