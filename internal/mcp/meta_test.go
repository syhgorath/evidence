package mcp

import (
	"encoding/json"
	"strings"
	"testing"

	"evidence/internal/store"
)

func TestListPriorityOrderAndArchive(t *testing.T) {
	s := newServer(t)
	s.Store.Create("keylab", store.New{Title: "normal-1"})
	s.Store.Create("keylab", store.New{Title: "düşük", Priority: "low"})
	s.Store.Create("keylab", store.New{Title: "yüksek", Priority: "high", Tags: []string{"ui"}})
	s.Store.Create("keylab", store.New{Title: "normal-2"})

	var out struct {
		Findings []listItem `json:"findings"`
	}
	json.Unmarshal([]byte(textOf(callTool(t, s, "evidence_list", nil))), &out)
	var order []string
	for _, f := range out.Findings {
		order = append(order, f.Title+":"+f.Priority)
	}
	if strings.Join(order, ",") != "yüksek:high,normal-1:normal,normal-2:normal,düşük:low" {
		t.Fatalf("sıra: %v", order)
	}
	if len(out.Findings[0].Tags) != 1 || out.Findings[0].Tags[0] != "ui" {
		t.Fatalf("etiket listede olmalı: %+v", out.Findings[0])
	}
	if r := callTool(t, s, "evidence_list", map[string]any{"query": "ui"}); !strings.Contains(textOf(r), `"count": 1`) {
		t.Fatalf("etiketle arama: %s", textOf(r))
	}

	r := callTool(t, s, "evidence_add", map[string]any{"title": "AI buldu", "priority": "high", "tags": []any{"api", "Güvenlik"}})
	if r.IsError {
		t.Fatal(textOf(r))
	}
	f, _ := s.Store.Get("keylab", 5)
	if f.Priority != "high" || strings.Join(f.Tags, ",") != "api,güvenlik" {
		t.Fatalf("add öncelik/etiket: %+v", f)
	}
	if r = callTool(t, s, "evidence_add", map[string]any{"title": "x", "priority": "acil"}); !r.IsError {
		t.Fatal("geçersiz öncelik reddedilmeli")
	}

	s.Store.Update("keylab", 1, store.ByUser, store.StatusVerified, "")
	s.Store.SetArchived("keylab", 1, store.ByUser, true)
	if r = callTool(t, s, "evidence_list", map[string]any{"status": "all"}); strings.Contains(textOf(r), "normal-1") {
		t.Fatal("all arşivi içermemeli")
	}
	if r = callTool(t, s, "evidence_list", map[string]any{"status": "archived"}); !strings.Contains(textOf(r), "normal-1") {
		t.Fatalf("archived: %s", textOf(r))
	}
}
