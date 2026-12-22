package clientcfg

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMergeServer(t *testing.T) {
	srv := Server{Command: "/app/Evidence", Args: []string{"mcp", "-repo", "/r"}}
	out, changed, err := MergeServer(nil, "evidence", srv)
	if err != nil || !changed || !strings.Contains(string(out), `"/app/Evidence"`) {
		t.Fatalf("boş dosya: %v %v %s", changed, err, out)
	}
	existing := []byte(`{"mcpServers":{"gitarc":{"command":"/g","args":["-mcp"]}},"baska":1}`)
	out, changed, err = MergeServer(existing, "evidence", srv)
	if err != nil || !changed {
		t.Fatal(err)
	}
	var got struct {
		MCPServers map[string]Server `json:"mcpServers"`
		Baska      int               `json:"baska"`
	}
	json.Unmarshal(out, &got)
	if got.MCPServers["gitarc"].Command != "/g" || got.MCPServers["evidence"].Args[2] != "/r" || got.Baska != 1 {
		t.Fatalf("diğerleri korunmalı: %s", out)
	}
	if _, changed, _ = MergeServer(out, "evidence", srv); changed {
		t.Fatal("aynı girdi değişiklik saymamalı")
	}
	if _, _, err = MergeServer([]byte(`[1]`), "evidence", srv); err == nil {
		t.Fatal("nesne olmayan JSON reddedilmeli")
	}
}

func TestMergeSessionHook(t *testing.T) {
	cmd := "/app/Evidence hook session-start -repo /r"
	existing := []byte(`{"permissions":{"allow":["Bash(ls)"]},"hooks":{"SessionStart":[{"hooks":[{"type":"command","command":"echo merhaba"}]}],"Stop":[]}}`)
	out, changed, err := MergeSessionHook(existing, cmd)
	if err != nil || !changed {
		t.Fatal(err)
	}
	s := string(out)
	for _, want := range []string{"echo merhaba", cmd, `"Bash(ls)"`, `"Stop"`} {
		if !strings.Contains(s, want) {
			t.Errorf("eksik %q:\n%s", want, s)
		}
	}
	if _, changed, _ = MergeSessionHook(out, cmd); changed {
		t.Fatal("aynı komut yinelenmemeli")
	}
	// binary yolu değişince eski evidence komutu güncellenir, eklenmez
	out2, changed, _ := MergeSessionHook(out, "/yeni/Evidence hook session-start -repo /r")
	if !changed || strings.Count(string(out2), "hook session-start") != 1 || !strings.Contains(string(out2), "/yeni/Evidence") {
		t.Fatalf("güncelleme: %s", out2)
	}
	if _, _, err = MergeSessionHook([]byte(`{"hooks":{"SessionStart":{}}}`), cmd); err == nil {
		t.Fatal("bozuk SessionStart reddedilmeli")
	}
}
