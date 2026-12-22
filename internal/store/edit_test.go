package store

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func strp(s string) *string { return &s }

func TestEdit(t *testing.T) {
	s := newStore(t)
	s.Create("p", New{Title: "eski", Description: "a", Context: map[string]string{"ekran": "x"}})
	f, err := s.Edit("p", 1, ByUser, Patch{Title: strp("  yeni  başlık "), Description: strp("a"), SetContext: true, Context: map[string]string{"ekran": "y"}})
	if err != nil {
		t.Fatal(err)
	}
	last := f.History[len(f.History)-1]
	if f.Title != "yeni başlık" || f.Context["ekran"] != "y" || last.Note != "düzenlendi: başlık, bağlam" || last.By != ByUser {
		t.Fatalf("düzenleme: %+v / %+v", f, last)
	}
	// değişiklik yoksa geçmişe yazılmaz
	n := len(f.History)
	if f, _ = s.Edit("p", 1, ByUser, Patch{Title: strp("yeni başlık")}); len(f.History) != n {
		t.Fatal("değişmeyen düzenleme geçmişe yazılmamalı")
	}
	if _, err := s.Edit("p", 1, ByUser, Patch{Title: strp("   ")}); !errors.Is(err, ErrBadInput) {
		t.Fatalf("boş başlık: %v", err)
	}
	if _, err := s.Edit("p", 9, ByUser, Patch{Title: strp("x")}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("olmayan: %v", err)
	}
}

func TestImagesNeverReuseNames(t *testing.T) {
	s := newStore(t)
	img := Image{Data: tinyPNG(t)}
	f, _ := s.Create("p", New{Title: "x", Images: []Image{img, img}})
	if strings.Join(f.Images, ",") != "shot-1.png,shot-2.png" {
		t.Fatalf("ilk adlar: %v", f.Images)
	}
	f, err := s.RemoveImage("p", 1, ByUser, "shot-2.png")
	if err != nil || len(f.Images) != 1 {
		t.Fatalf("kaldır: %v %v", f.Images, err)
	}
	if _, err := os.Stat(filepath.Join(s.Root, "projects/p/1/shot-2.png")); !os.IsNotExist(err) {
		t.Fatal("dosya silinmeli")
	}
	f, _ = s.AddImages("p", 1, ByUser, []Image{img})
	if f.Images[1] != "shot-3.png" {
		t.Fatalf("kaldırılan ad yeniden kullanılmamalı: %v", f.Images)
	}
	f, err = s.ReplaceImage("p", 1, ByUser, "shot-1.png", img, "pikselleştirme")
	if err != nil || f.Images[0] != "shot-4.png" || len(f.Images) != 2 {
		t.Fatalf("değiştir: %v %v", f.Images, err)
	}
	if _, err := os.Stat(filepath.Join(s.Root, "projects/p/1/shot-1.png")); !os.IsNotExist(err) {
		t.Fatal("orijinal saklanmamalı")
	}
	if !strings.Contains(f.History[len(f.History)-1].Note, "pikselleştirme") {
		t.Fatalf("geçmiş: %+v", f.History)
	}
	if _, err := s.ReplaceImage("p", 1, ByUser, "../x.png", img, ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("listede olmayan ad: %v", err)
	}
	many := make([]Image, 9)
	for i := range many {
		many[i] = img
	}
	if _, err := s.AddImages("p", 1, ByUser, many); !errors.Is(err, ErrBadInput) {
		t.Fatalf("sınır: %v", err)
	}
}

func TestTrashRestorePurge(t *testing.T) {
	s := newStore(t)
	s.Create("p", New{Title: "bir"})
	s.Create("p", New{Title: "iki", Images: []Image{{Data: tinyPNG(t)}}})
	if err := s.Delete("p", 2); err != nil {
		t.Fatal(err)
	}
	if l, _ := s.List("p"); len(l) != 1 {
		t.Fatalf("silinen listede olmamalı: %d", len(l))
	}
	if _, err := s.Get("p", 2); !errors.Is(err, ErrNotFound) {
		t.Fatalf("silinen okunmamalı: %v", err)
	}
	// numara yeniden verilmez
	f, _ := s.Create("p", New{Title: "üç"})
	if f.ID != 3 {
		t.Fatalf("yeni numara 3 olmalı: %d", f.ID)
	}
	tr, _ := s.Trash()
	if len(tr) != 1 || tr[0].ID != 2 || tr[0].Title != "iki" || tr[0].Images != 1 || tr[0].DeletedAt.IsZero() {
		t.Fatalf("çöp: %+v", tr)
	}
	f, err := s.Restore("p", 2)
	if err != nil || f.History[len(f.History)-1].Note != "çöpten geri alındı" {
		t.Fatalf("geri al: %v %+v", err, f)
	}
	if _, err := os.Stat(filepath.Join(s.Root, "projects/p/2", deletedFile)); !os.IsNotExist(err) {
		t.Fatal(".deleted kalmamalı")
	}
	if tr, _ = s.Trash(); len(tr) != 0 {
		t.Fatalf("çöp boş olmalı: %+v", tr)
	}
	s.Delete("p", 1)
	s.Delete("p", 2)
	if err := s.Purge("p", 1); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Restore("p", 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("kalıcı silinen geri gelmemeli: %v", err)
	}
	if n, err := s.PurgeAll(); err != nil || n != 1 {
		t.Fatalf("boşalt: %d %v", n, err)
	}
	if err := s.Purge("p", 2); !errors.Is(err, ErrNotFound) {
		t.Fatalf("iki kez silme: %v", err)
	}
	if err := s.Delete("p", 99); !errors.Is(err, ErrNotFound) {
		t.Fatalf("olmayanı silme: %v", err)
	}
}

// Eski depo (.next yok): en büyük numara çöpe gidince bile yeniden verilmez.
func TestDeleteLegacyCounter(t *testing.T) {
	s := newStore(t)
	s.Create("p", New{Title: "bir"})
	s.Create("p", New{Title: "iki"})
	os.Remove(filepath.Join(s.Root, "projects/p/.next"))
	s.Delete("p", 2)
	if f, _ := s.Create("p", New{Title: "yeni"}); f.ID != 3 {
		t.Fatalf("2 yeniden verilmemeli: %d", f.ID)
	}
}

func TestMatch(t *testing.T) {
	f := &Finding{ID: 7, Title: "Sunucu KARTINDA ad taşıyor", Description: "İstanbul sunucusu",
		Context: map[string]string{"ekran": "Sunucular"}, History: []Event{{Note: "css düzeltildi"}}}
	cases := map[string]bool{
		"":                  true,
		"kartında":          true,
		"KARTINDA TAŞIYOR":  true,
		"istanbul":          true, // İ → i
		"tasiyor":           false,
		"ekran=sunucular":   true,
		"css":               true,
		"#7":                true,
		"#8":                false,
		"kart #7 sunucular": true,
		"yok":               false,
	}
	for q, want := range cases {
		if got := Match(f, q); got != want {
			t.Errorf("%q: %v, beklenen %v", q, got, want)
		}
	}
}
