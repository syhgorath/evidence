package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"evidence/internal/store"
)

func TestLink(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // kurulu Evidence.app bulunmasın: komut test ikilisi olur
	t.Setenv("EVIDENCE_HOME", t.TempDir())
	repo := filepath.Join(t.TempDir(), "KeyLab")
	os.MkdirAll(repo, 0o755)
	os.WriteFile(filepath.Join(repo, ".mcp.json"), []byte(`{"mcpServers":{"gitarc":{"command":"/g","args":[]}}}`), 0o644)

	out, err := cli(t, "link", "-repo", repo, "-hook", "-dry-run")
	if err != nil || !strings.Contains(out, "kuru çalıştırma") || !strings.Contains(out, ".evidence.json — proje eşlemesi") ||
		!strings.Contains(out, ".mcp.json — MCP sunucusu \"evidence\" güncellenecek") || !strings.Contains(out, "settings.local.json") {
		t.Fatalf("dry-run: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(repo, ".evidence.json")); !os.IsNotExist(err) {
		t.Fatal("kuru çalıştırma dosya yazmamalı")
	}
	if out, err = cli(t, "link", "-repo", repo, "-hook", "-yes"); err != nil || !strings.Contains(out, "Bağlandı") {
		t.Fatalf("link: %v\n%s", err, out)
	}
	mcp, _ := os.ReadFile(filepath.Join(repo, ".mcp.json"))
	if !strings.Contains(string(mcp), `"gitarc"`) || !strings.Contains(string(mcp), `"evidence"`) || !strings.Contains(string(mcp), repo) {
		t.Fatalf(".mcp.json: %s", mcp)
	}
	cfg, _ := os.ReadFile(filepath.Join(repo, ".evidence.json"))
	if !strings.Contains(string(cfg), `"keylab"`) {
		t.Fatalf(".evidence.json: %s", cfg)
	}
	st, _ := store.Open(os.Getenv("EVIDENCE_HOME"))
	if m, err := st.ProjectMeta("keylab"); err != nil || m.Repo != repo {
		t.Fatalf("link proje klasörünü kaydetmedi: %+v %v", m, err)
	}
	hook, _ := os.ReadFile(filepath.Join(repo, ".claude", "settings.local.json"))
	if !strings.Contains(string(hook), "hook session-start") {
		t.Fatalf("hook: %s", hook)
	}
	if out, err = cli(t, "link", "-repo", repo, "-hook", "-yes"); err != nil || !strings.Contains(out, "zaten bağlı") {
		t.Fatalf("ikinci link değişiklik yapmamalı: %v\n%s", err, out)
	}
	if _, err := cli(t, "link", "-repo", repo, "-cursor"); err == nil || !strings.Contains(err.Error(), "-yes") {
		t.Fatalf("etkileşimsiz ortamda -yes istenmeli: %v", err)
	}
	if _, err := os.Stat(filepath.Join(repo, ".cursor", "mcp.json")); !os.IsNotExist(err) {
		t.Fatal("onaysız yazılmamalı")
	}
}

func TestSessionHook(t *testing.T) {
	t.Setenv("EVIDENCE_HOME", t.TempDir())
	if out, err := cli(t, "hook", "session-start", "-p", "k"); err != nil || out != "" {
		t.Fatalf("bulgu yoksa sessiz olmalı: %v %q", err, out)
	}
	st, _ := openStore()
	st.Create("k", store.New{Title: "a", Priority: "high"})
	st.Create("k", store.New{Title: "b"})
	st.Create("k", store.New{Title: "c"})
	st.Update("k", 3, store.ByAI, store.StatusFixed, "düzeldi")
	out, err := cli(t, "hook", "session-start", "-p", "k")
	if err != nil || !strings.Contains(out, "k projesinde 2 açık bulgu (1 yüksek öncelikli), 1 düzeltme kullanıcı onayı bekliyor") {
		t.Fatalf("özet: %v %q", err, out)
	}
	// yanlış kullanım hata kodu döndürmez (oturumu bozmaz)
	if out, err = cli(t, "hook", "bilinmeyen"); err != nil || !strings.Contains(out, "kullanım") {
		t.Fatalf("yanlış kullanım: %v %q", err, out)
	}
}

func TestLinkGitWarnings(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git yok")
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("EVIDENCE_HOME", t.TempDir())
	repo := t.TempDir()
	run := func(args ...string) {
		if out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	run("init", "-q")
	os.WriteFile(filepath.Join(repo, ".gitignore"), []byte(".mcp.json\n"), 0o644)
	out, err := cli(t, "link", "-repo", repo, "-hook", "-dry-run")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(out, "\n")
	var mcpLine, hookLine string
	for _, l := range lines {
		if strings.Contains(l, ".mcp.json") {
			mcpLine = l
		}
		if strings.Contains(l, "settings.local.json") {
			hookLine = l
		}
	}
	if strings.Contains(mcpLine, "⚠") {
		t.Fatalf("yok sayılan dosya için uyarı olmamalı: %q", mcpLine)
	}
	if !strings.Contains(hookLine, "git bu dosyayı yok saymıyor") {
		t.Fatalf("yok sayılmayan dosya uyarılmalı: %q", hookLine)
	}
}
