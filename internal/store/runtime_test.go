package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMCPRegistry(t *testing.T) {
	s := newStore(t)
	done, err := s.RegisterMCP("keylab", "0.2.0 (abc1234)", "/app/Evidence")
	if err != nil {
		t.Fatal(err)
	}
	conns := s.MCPConnections()
	if len(conns) != 1 || conns[0].PID != os.Getpid() || conns[0].Project != "keylab" || conns[0].Build != "0.2.0 (abc1234)" {
		t.Fatalf("kayıt: %+v", conns)
	}
	// ölü süreç kaydı temizlenir (pid 1'den çok büyük, olmayan bir süreç)
	stale := filepath.Join(s.Root, "run", "mcp-999999.json")
	os.WriteFile(stale, []byte(`{"pid":999999,"project":"eski"}`), 0o600)
	os.WriteFile(filepath.Join(s.Root, "run", "mcp-bozuk.json"), []byte(`x`), 0o600)
	if conns = s.MCPConnections(); len(conns) != 1 {
		t.Fatalf("ölü kayıt listelenmemeli: %+v", conns)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatal("ölü kayıt silinmeli")
	}
	done()
	if conns = s.MCPConnections(); len(conns) != 0 {
		t.Fatalf("çıkışta kayıt silinmeli: %+v", conns)
	}
}
