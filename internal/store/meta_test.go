package store

import (
	"errors"
	"strings"
	"testing"
)

func TestPriorityAndTagsOnCreate(t *testing.T) {
	s := newStore(t)
	f, err := s.Create("p", New{Title: "x", Priority: "Yüksek", Tags: []string{" UI ", "#css", "ui", "Iğdır"}})
	if err != nil {
		t.Fatal(err)
	}
	if f.Priority != PriorityHigh || strings.Join(f.Tags, ",") != "ui,css,iğdir" {
		t.Fatalf("öncelik/etiket: %q %v", f.Priority, f.Tags)
	}
	if f, _ = s.Create("p", New{Title: "y", Priority: "normal"}); f.Priority != "" || f.Tags != nil {
		t.Fatalf("normal boş saklanmalı: %+v", f)
	}
	bad := []New{
		{Title: "x", Priority: "acil"},
		{Title: "x", Tags: []string{"boşluklu etiket"}},
		{Title: "x", Tags: []string{strings.Repeat("a", 25)}},
		{Title: "x", Tags: strings.Split("a,b,c,d,e,f,g,h,i,j,k", ",")},
	}
	for i, in := range bad {
		if _, err := s.Create("p", in); !errors.Is(err, ErrBadInput) {
			t.Errorf("%d: ErrBadInput bekleniyordu: %v", i, err)
		}
	}
}

func TestEditPriorityTags(t *testing.T) {
	s := newStore(t)
	s.Create("p", New{Title: "x", Tags: []string{"a"}})
	low, tags := "low", []string{"a", "b"}
	f, err := s.Edit("p", 1, ByUser, Patch{Priority: &low, Tags: &tags})
	if err != nil || f.Priority != PriorityLow || len(f.Tags) != 2 || f.History[len(f.History)-1].Note != "düzenlendi: öncelik, etiketler" {
		t.Fatalf("düzenleme: %v %+v", err, f)
	}
	empty := []string{}
	if f, _ = s.Edit("p", 1, ByUser, Patch{Tags: &empty}); f.Tags != nil {
		t.Fatalf("etiketler temizlenmeli: %v", f.Tags)
	}
	bad := "acil"
	if _, err := s.Edit("p", 1, ByUser, Patch{Priority: &bad}); !errors.Is(err, ErrBadInput) {
		t.Fatalf("geçersiz öncelik: %v", err)
	}
}

func TestArchive(t *testing.T) {
	s := newStore(t)
	s.Create("p", New{Title: "açık"})
	s.Create("p", New{Title: "kapalı"})
	s.Create("p", New{Title: "yapılmayacak"})
	s.Update("p", 2, ByUser, StatusVerified, "")
	s.Update("p", 3, ByUser, StatusWontFix, "gerek yok")
	if _, err := s.SetArchived("p", 1, ByUser, true); !errors.Is(err, ErrBadInput) {
		t.Fatalf("açık bulgu arşivlenmemeli: %v", err)
	}
	n, err := s.ArchiveClosed("p")
	if err != nil || n != 2 {
		t.Fatalf("kapananları arşivle: %d %v", n, err)
	}
	if n, _ = s.ArchiveClosed("p"); n != 0 {
		t.Fatalf("ikinci kez 0 olmalı: %d", n)
	}
	f, _ := s.Get("p", 2)
	if !f.Archived || f.History[len(f.History)-1].Note != "arşivlendi" {
		t.Fatalf("arşiv: %+v", f)
	}
	// yeniden açılan bulgu arşivden çıkar
	f, _ = s.Update("p", 2, ByUser, StatusOpen, "hâlâ var")
	if f.Archived {
		t.Fatal("yeniden açılan arşivde kalmamalı")
	}
	f, _ = s.SetArchived("p", 3, ByUser, false)
	if f.Archived || f.History[len(f.History)-1].Note != "arşivden çıkarıldı" {
		t.Fatalf("arşivden çıkar: %+v", f)
	}
	if PriorityRank(PriorityHigh) >= PriorityRank("") || PriorityRank("") >= PriorityRank(PriorityLow) {
		t.Fatal("sıralama yüksek < normal < düşük olmalı")
	}
}

func TestMatchTags(t *testing.T) {
	f := &Finding{ID: 1, Title: "x", Tags: []string{"arayüz", "css"}}
	if !Match(f, "ARAYÜZ") || !Match(f, "css x") || Match(f, "js") {
		t.Fatal("etiketle arama")
	}
}

func TestQuery(t *testing.T) {
	s := newStore(t)
	s.Create("p", New{Title: "açık"})
	s.Create("p", New{Title: "çalışılıyor"})
	s.Create("p", New{Title: "kapalı"})
	s.Create("p", New{Title: "arşivde"})
	s.Update("p", 2, ByAI, StatusInProgress, "")
	s.Update("p", 3, ByUser, StatusVerified, "")
	s.Update("p", 4, ByUser, StatusVerified, "")
	s.SetArchived("p", 4, ByUser, true)
	ids := func(filter string) string {
		l, err := s.Query("p", filter)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, f := range l {
			out = append(out, f.Title)
		}
		return strings.Join(out, ",")
	}
	cases := map[string]string{
		"": "açık,çalışılıyor", "active": "açık,çalışılıyor", "all": "açık,çalışılıyor,kapalı",
		"archived": "arşivde", "verified": "kapalı", "in_progress": "çalışılıyor",
	}
	for f, want := range cases {
		if got := ids(f); got != want {
			t.Errorf("%q: %q, beklenen %q", f, got, want)
		}
	}
	if _, err := s.Query("p", "bitti"); !errors.Is(err, ErrBadInput) {
		t.Fatalf("bilinmeyen süzgeç: %v", err)
	}
}
