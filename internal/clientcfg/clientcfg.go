// Package clientcfg: AI istemcilerinin yapılandırma dosyalarına evidence girdisini ekler ya da günceller.
// Dosyadaki diğer sunucular, ayarlar ve hook'lar korunur; yalnız evidence'ın kendi girdisi değişir.
//   - Claude Code: <repo>/.mcp.json ve <repo>/.cursor/mcp.json → {"mcpServers": {"evidence": {...}}}
//   - Claude Code hook: <repo>/.claude/settings.local.json → hooks.SessionStart[].hooks[] (type=command)
package clientcfg

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// Server: MCP sunucu girdisi.
type Server struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

// HookMarker: evidence'ın oturum başı hook komutunu tanımak için (yeniden link'te yinelenmesin).
const HookMarker = " hook session-start"

func parseObject(existing []byte) (map[string]json.RawMessage, error) {
	obj := map[string]json.RawMessage{}
	if len(bytes.TrimSpace(existing)) == 0 {
		return obj, nil
	}
	if err := json.Unmarshal(existing, &obj); err != nil {
		return nil, fmt.Errorf("JSON okunamadı (dosya bozuk ya da nesne değil): %w", err)
	}
	return obj, nil
}

func encode(obj any) []byte {
	b, _ := json.MarshalIndent(obj, "", "  ")
	return append(b, '\n')
}

// MergeServer: mcpServers.<name> girdisini yazar. changed: içerik değiştiyse true.
func MergeServer(existing []byte, name string, srv Server) ([]byte, bool, error) {
	obj, err := parseObject(existing)
	if err != nil {
		return nil, false, err
	}
	servers := map[string]json.RawMessage{}
	if raw, ok := obj["mcpServers"]; ok {
		if err := json.Unmarshal(raw, &servers); err != nil {
			return nil, false, fmt.Errorf("mcpServers nesne değil: %w", err)
		}
	}
	want, _ := json.Marshal(srv)
	if old, ok := servers[name]; ok && sameJSON(old, want) {
		return existing, false, nil
	}
	servers[name] = want
	obj["mcpServers"], _ = json.Marshal(servers)
	return encode(obj), true, nil
}

func sameJSON(a, b []byte) bool {
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return false
	}
	ja, _ := json.Marshal(x)
	jb, _ := json.Marshal(y)
	return bytes.Equal(ja, jb)
}

type hookCmd struct {
	Type    string `json:"type"`
	Command string `json:"command"`
	Timeout int    `json:"timeout,omitempty"`
}

type hookGroup struct {
	Matcher string            `json:"matcher,omitempty"`
	Hooks   []json.RawMessage `json:"hooks"`
}

// MergeSessionHook: hooks.SessionStart'a evidence komutunu ekler; evidence'ın eski komutu varsa yenisiyle
// değiştirir, aynıysa dokunmaz. Diğer hook'lar ve ayarlar korunur.
func MergeSessionHook(existing []byte, command string) ([]byte, bool, error) {
	obj, err := parseObject(existing)
	if err != nil {
		return nil, false, err
	}
	hooks := map[string]json.RawMessage{}
	if raw, ok := obj["hooks"]; ok {
		if err := json.Unmarshal(raw, &hooks); err != nil {
			return nil, false, fmt.Errorf("hooks nesne değil: %w", err)
		}
	}
	var groups []hookGroup
	if raw, ok := hooks["SessionStart"]; ok {
		if err := json.Unmarshal(raw, &groups); err != nil {
			return nil, false, fmt.Errorf("hooks.SessionStart dizi değil: %w", err)
		}
	}
	groups, changed := upsertHook(groups, command)
	if !changed {
		return existing, false, nil
	}
	hooks["SessionStart"], _ = json.Marshal(groups)
	obj["hooks"], _ = json.Marshal(hooks)
	return encode(obj), true, nil
}

// upsertHook: evidence komutunu (HookMarker içeren) bulup günceller, yoksa yeni grup olarak ekler.
func upsertHook(groups []hookGroup, command string) ([]hookGroup, bool) {
	want, _ := json.Marshal(hookCmd{Type: "command", Command: command, Timeout: 10})
	for gi := range groups {
		for hi, raw := range groups[gi].Hooks {
			var h hookCmd
			if json.Unmarshal(raw, &h) != nil || !strings.Contains(h.Command, HookMarker) {
				continue
			}
			if sameJSON(raw, want) {
				return groups, false
			}
			groups[gi].Hooks[hi] = want
			return groups, true
		}
	}
	return append(groups, hookGroup{Hooks: []json.RawMessage{want}}), true
}
