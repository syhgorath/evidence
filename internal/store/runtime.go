package store

// Çalışan MCP süreçlerinin kaydı: her "evidence mcp" süreci <kök>/run/mcp-<pid>.json yazar, çıkarken siler.
// Uygulama bu listeyle hangi projelerin bağlı olduğunu ve eski sürümde kalan bağlantıları gösterir.
// Süreç sert biçimde öldürülürse dosya kalır; okurken süreç yaşamıyorsa kayıt silinir.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// MCPConn: çalışan bir MCP sunucusu.
type MCPConn struct {
	PID     int       `json:"pid"`
	Project string    `json:"project"`
	Build   string    `json:"build"` // "0.2.0 (8390eda)"
	Binary  string    `json:"binary"`
	Started time.Time `json:"started"`
}

func (s *Store) runDir() string { return filepath.Join(s.Root, "run") }

// RegisterMCP: bu sürecin kaydını yazar; dönen işlev kaydı siler (defer ile).
func (s *Store) RegisterMCP(project, build, binary string) (func(), error) {
	if err := os.MkdirAll(s.runDir(), 0o700); err != nil {
		return func() {}, err
	}
	c := MCPConn{PID: os.Getpid(), Project: project, Build: build, Binary: binary, Started: s.now()}
	b, _ := json.Marshal(c)
	p := filepath.Join(s.runDir(), fmt.Sprintf("mcp-%d.json", c.PID))
	if err := writeAtomic(p, b); err != nil {
		return func() {}, err
	}
	return func() { os.Remove(p) }, nil
}

// MCPConnections: yaşayan MCP süreçleri (başlama zamanına göre); ölü süreçlerin kaydı silinir.
func (s *Store) MCPConnections() []MCPConn {
	ents, err := os.ReadDir(s.runDir())
	if err != nil {
		return []MCPConn{}
	}
	out := []MCPConn{}
	for _, e := range ents {
		name := e.Name()
		if !strings.HasPrefix(name, "mcp-") || !strings.HasSuffix(name, ".json") {
			continue
		}
		p := filepath.Join(s.runDir(), name)
		pid, _ := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(name, "mcp-"), ".json"))
		b, err := os.ReadFile(p)
		var c MCPConn
		if err != nil || json.Unmarshal(b, &c) != nil || c.PID != pid || !alive(pid) {
			os.Remove(p)
			continue
		}
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Started.Before(out[j].Started) })
	return out
}

// alive: süreç var mı (sinyal 0: gönderilmez, yalnız denetlenir; EPERM = var ama başkasının).
func alive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}
