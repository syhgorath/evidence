package mcp

import (
	"strings"
	"testing"

	"evidence/internal/store"
)

func TestReopenedFindingWarning(t *testing.T) {
	s := newServer(t)
	s.Store.Create("keylab", store.New{Title: "Kart taşıyor"})
	callTool(t, s, "evidence_fixed", map[string]any{"id": 1, "note": "css ellipsis", "files": []any{"web/a.css"}, "commit": "abc1234"})
	f, _ := s.Store.Get("keylab", 1)
	if last := f.History[len(f.History)-1]; last.Commit != "abc1234" || len(last.Files) != 1 {
		t.Fatalf("dosya/commit saklanmalı: %+v", last)
	}
	// yeniden açılmadan uyarı yok
	r := callTool(t, s, "evidence_get", map[string]any{"id": 1, "images": false})
	if strings.Contains(textOf(r), "DİKKAT") {
		t.Fatal("yeniden açılmamış bulguda uyarı olmamalı")
	}
	s.Store.Update("keylab", 1, store.ByUser, store.StatusOpen, "hâlâ taşıyor, uzun Türkçe adlarda")
	callTool(t, s, "evidence_fixed", map[string]any{"id": 1, "note": "max-width eklendi"})
	s.Store.Update("keylab", 1, store.ByUser, store.StatusOpen, "")
	r = callTool(t, s, "evidence_get", map[string]any{"id": 1, "images": false})
	first := textOf(r)
	for _, want := range []string{"2 kez düzeltildi sanılıp yeniden açıldı", "css ellipsis [dosyalar: web/a.css]",
		"Kullanıcı yeniden açtı: hâlâ taşıyor, uzun Türkçe adlarda", "max-width eklendi", "not yazmadan yeniden açtı"} {
		if !strings.Contains(first, want) {
			t.Errorf("uyarıda yok: %q\n%s", want, first)
		}
	}
	if len(r.Content) < 2 || !strings.Contains(r.Content[1]["text"].(string), `"previous_attempts"`) {
		t.Fatal("JSON previous_attempts içermeli")
	}
	if r = callTool(t, s, "evidence_fixed", map[string]any{"id": 1, "note": "x", "commit": "zzz"}); !r.IsError {
		t.Fatal("geçersiz commit reddedilmeli")
	}
}

func TestGetIncludesXRaySummary(t *testing.T) {
	s := newServer(t)
	s.Store.Create("keylab", store.New{Title: "x", XRay: &store.XRay{
		App:      &store.XRayApp{Name: "KeyLab"},
		Elements: []store.XRayElem{{Role: "AXButton", Title: "Kaydet", DOMID: "save"}},
		Text:     []string{"Sunucular"},
	}})
	r := callTool(t, s, "evidence_get", map[string]any{"id": 1, "images": false})
	last := r.Content[len(r.Content)-1]["text"].(string)
	for _, want := range []string{"X-ray", "Uygulama: KeyLab", `AXButton "Kaydet" #save`, "Sunucular"} {
		if !strings.Contains(last, want) {
			t.Errorf("özette yok %q:\n%s", want, last)
		}
	}
}
