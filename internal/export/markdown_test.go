package export

import (
	"strings"
	"testing"
	"time"

	"evidence/internal/store"
)

func sample() *store.Finding {
	at := time.Date(2026, 12, 22, 20, 47, 0, 0, time.UTC)
	return &store.Finding{
		ID: 12, Project: "keylab", Title: "Kart\ntaşıyor", Status: store.StatusFixed, Source: store.ByUser,
		Priority: store.PriorityHigh, Tags: []string{"ui", "css"},
		Description: "Uzun ad taşıyor.", Steps: "1. Aç\n2. Bak",
		Context: map[string]string{"url": "a|b", "ekran": "sunucular"},
		Images:  []string{"shot-1.png"}, CreatedAt: at,
		History: []store.Event{{At: at, By: store.ByUser, Status: store.StatusOpen, Note: "oluşturuldu"},
			{At: at, By: store.ByAI, Status: store.StatusFixed, Note: "card.css\ndüzeltildi"}},
	}
}

func TestFinding(t *testing.T) {
	md := Finding(sample(), func(_ *store.Finding, n string) string { return "/depo/" + n })
	for _, want := range []string{
		"## #12 Kart taşıyor\n",
		"**Durum:** düzeltildi · **Öncelik:** yüksek · **Etiketler:** `ui`, `css` · **Proje:** keylab · **Kaydeden:** sen",
		"### Açıklama\n\nUzun ad taşıyor.\n",
		"### Tekrarlama adımları\n\n1. Aç\n2. Bak\n",
		"| ekran | sunucular |\n| url | a\\|b |\n",
		"- `shot-1.png` — `/depo/shot-1.png`\n",
		"· AI · düzeltildi — card.css düzeltildi\n",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("eksik: %q\n---\n%s", want, md)
		}
	}
	if strings.Contains(md, "### Beklenen") {
		t.Error("boş bölüm yazılmamalı")
	}
}

func TestListAndHistoryLimit(t *testing.T) {
	f := sample()
	for i := 0; i < 20; i++ {
		f.History = append(f.History, store.Event{At: f.CreatedAt, By: store.ByUser, Note: "not"})
	}
	md := List("keylab", "aktif", []*store.Finding{f, f}, func(*store.Finding, string) string { return "" })
	if !strings.HasPrefix(md, "# keylab: aktif (2)\n") || strings.Count(md, "## #12") != 2 {
		t.Fatalf("liste: %s", md[:80])
	}
	if !strings.Contains(md, "- … (14 eski satır)") || !strings.Contains(md, "- `shot-1.png`\n") {
		t.Fatal("geçmiş sınırı ya da yolsuz görsel")
	}
	if StatusLabel("x") != "x" || PriorityLabel("") != "normal" || PriorityLabel(store.PriorityLow) != "düşük" {
		t.Fatal("etiketler")
	}
}

func TestFindingXRay(t *testing.T) {
	f := sample()
	f.XRay = &store.XRay{Window: "Ayarlar", Elements: []store.XRayElem{{Role: "AXButton", Title: "Kaydet"}}}
	md := Finding(f, func(*store.Finding, string) string { return "" })
	if !strings.Contains(md, "### X-ray\n\n```text\nPencere: Ayarlar\nBölgedeki öğeler:\n- AXButton \"Kaydet\"\n```") {
		t.Fatalf("x-ray bölümü:\n%s", md)
	}
}
