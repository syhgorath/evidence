package main

import (
	"testing"

	"evidence/internal/store"
)

func TestMergeXRay(t *testing.T) {
	if mergeXRay(nil, nil, "keylab") != nil {
		t.Fatal("ikisi de boşsa nil")
	}
	outside := &store.XRay{Source: "macos", App: &store.XRayApp{Name: "KeyLab"}, Window: "KeyLab",
		URL: "http://127.0.0.1:1/", Elements: []store.XRayElem{{Role: "AXButton"}}, Text: []string{"Sunucular"}}
	inside := &store.XRay{App: &store.XRayApp{Name: "yok sayılır"}, URL: "http://127.0.0.1:1/#/server/web1",
		Elements: []store.XRayElem{{Role: "button", DOMID: "connect"}},
		Extra:    []store.XRayExtra{{Title: "Konsol hataları", Lines: []string{"TypeError"}}}}
	got := mergeXRay(outside, inside, "keylab")
	if got.Source != "macos+keylab" || got.App.Name != "KeyLab" || got.URL != "http://127.0.0.1:1/#/server/web1" {
		t.Fatalf("öncelikler: %+v", got)
	}
	if len(got.Elements) != 2 || len(got.Extra) != 1 || got.Text[0] != "Sunucular" {
		t.Fatalf("birleşim: %+v", got)
	}
	if outside.URL != "http://127.0.0.1:1/" || len(outside.Elements) != 1 {
		t.Fatal("girdi değişmemeli")
	}
	only := mergeXRay(nil, inside, "keylab")
	if only.Source != "keylab" || only.App.Name != "yok sayılır" {
		t.Fatalf("yalnız içeriden: %+v", only)
	}
}
