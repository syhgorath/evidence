package watch

import (
	"reflect"
	"testing"

	"evidence/internal/store"
)

// Üzerine gelince (↑ basmadan) bütün katmanlar bilinir: düğme, kart, pencere; görünmeyen sarmalayıcı sayılmaz.
func TestPickerLayersOnHover(t *testing.T) {
	f := newFakeTree()
	p := NewPicker[string](f)
	if !p.Move(120, 115) {
		t.Fatal("yeni öğede katmanlar değişmedi")
	}
	if hs, lv := p.Layers(); !reflect.DeepEqual(hs, []string{"create", "kart", "pencere"}) || lv != 0 {
		t.Fatalf("katmanlar %v, seviye %d", hs, lv)
	}
	if p.Move(121, 116) {
		t.Fatal("aynı öğede katmanlar değişti sayıldı")
	}
	if !p.Move(900, 900) {
		t.Fatal("öğeden çıkınca katmanlar değişmeli")
	}
	if hs, _ := p.Layers(); len(hs) != 0 {
		t.Fatalf("boş yerde katman kaldı: %v", hs)
	}
	p.Close()
	f.leaks(t)
}

func TestTrail(t *testing.T) {
	n := []NodeInfo{{Role: "AXButton", Text: "Gönder…"}, {Role: "AXGroup"}, {Role: "AXWebArea", Text: "KeyLab"}, {Role: "AXWindow"}}
	if got := Trail(n, 0); got != `Pencere › Sayfa "KeyLab" › Grup › [Düğme "Gönder…"]` {
		t.Error(got)
	}
	if got := Trail(n, 1); got != `Pencere › Sayfa "KeyLab" › [Grup] › Düğme "Gönder…"` {
		t.Error(got)
	}
	g := NodeInfo{Role: "AXGroup"}
	deep := []NodeInfo{g, g, g, g, g, g, {Role: "AXWindow"}}
	if got := Trail(deep, 0); got != "… › Grup › Grup › Grup › Grup › [Grup]" {
		t.Error(got)
	}
	if got := Trail(deep, 6); got != "[Pencere] › Grup › Grup › Grup › Grup › …" {
		t.Error(got)
	}
	if got := Trail([]NodeInfo{{Role: "AXStaticText", Text: "Genel anahtarı  sunucudaki dosyaya ekler"}}, 0); got != `[Yazı "Genel anahtarı sunucudak…"]` {
		t.Error(got)
	}
	if Trail(nil, 0) != "" {
		t.Error("katman yokken yol yazıldı")
	}
}

func TestOpaque(t *testing.T) {
	big, small := store.XRayRect{W: 1800, H: 666}, store.XRayRect{W: 24, H: 24}
	if !Opaque("AXImage", big) || Opaque("AXImage", small) || Opaque("AXGroup", big) {
		t.Fatal("yalnız büyük çizim, içi okunamaz sayılmalı")
	}
}
