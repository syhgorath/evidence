package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// cli: EVIDENCE_HOME geçici klasörde, komutu çalıştırır.
func cli(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out, errw bytes.Buffer
	err := run(args, &out, &errw)
	return out.String() + errw.String(), err
}

func TestCLIFlow(t *testing.T) {
	t.Setenv("EVIDENCE_HOME", t.TempDir())
	repo := filepath.Join(t.TempDir(), "My Repo")
	os.MkdirAll(repo, 0o755)

	if out, err := cli(t, "init", "-C", repo); err != nil || !strings.Contains(out, "proje: my-repo") {
		t.Fatalf("init: %v %s", err, out)
	}
	if _, err := cli(t, "init", "-C", repo); err == nil || !strings.Contains(err.Error(), "zaten var") {
		t.Fatalf("ikinci init: %v", err)
	}
	if out, err := cli(t, "add", "-C", repo, "-t", "Kart taşıyor", "-c", "ekran=sunucular"); err != nil || !strings.Contains(out, "my-repo #1 kaydedildi") {
		t.Fatalf("add: %v %s", err, out)
	}
	// başlık konumsal argümanla da verilebilir
	if out, err := cli(t, "add", "-p", "my-repo", "Esc", "çalışmıyor"); err != nil || !strings.Contains(out, "#2") {
		t.Fatalf("add konumsal: %v %s", err, out)
	}
	if _, err := cli(t, "add", "-p", "my-repo", "-t", "x", "-c", "anahtarsız"); err == nil {
		t.Fatal("-c anahtar=değer olmalı")
	}
	out, err := cli(t, "list", "-C", repo)
	if err != nil || !strings.Contains(out, "#1    açık") || !strings.Contains(out, "Esc çalışmıyor") {
		t.Fatalf("list: %v %s", err, out)
	}
	if out, err = cli(t, "show", "1", "-p", "my-repo"); err != nil || !strings.Contains(out, "ekran = sunucular") {
		t.Fatalf("show: %v %s", err, out)
	}
	if _, err := cli(t, "reopen", "1", "-p", "my-repo"); err == nil {
		t.Fatal("reopen not ister")
	}
	if out, err = cli(t, "verify", "#1", "-p", "my-repo"); err != nil || !strings.Contains(out, "doğrulandı") {
		t.Fatalf("verify: %v %s", err, out)
	}
	if out, err = cli(t, "list", "-p", "my-repo", "-s", "verified"); err != nil || !strings.Contains(out, "Kart taşıyor") {
		t.Fatalf("list verified: %v %s", err, out)
	}
	if _, err = cli(t, "list", "-p", "my-repo", "-s", "bitti"); err == nil {
		t.Fatal("bilinmeyen süzgeç")
	}
	if out, err = cli(t, "projects"); err != nil || !strings.Contains(out, "my-repo") {
		t.Fatalf("projects: %v %s", err, out)
	}
	if _, err = cli(t, "show", "x", "-p", "my-repo"); err == nil {
		t.Fatal("geçersiz numara")
	}
}

func TestCLIMisc(t *testing.T) {
	t.Setenv("EVIDENCE_HOME", t.TempDir())
	for _, a := range [][]string{{}, {"help"}, {"-h"}} {
		if out, err := cli(t, a...); err != nil || !strings.Contains(out, "Kullanım:") {
			t.Fatalf("%v: %v %s", a, err, out)
		}
	}
	if out, err := cli(t, "version"); err != nil || !strings.HasPrefix(out, "evidence ") {
		t.Fatalf("version: %v %s", err, out)
	}
	if _, err := cli(t, "yok"); err == nil || !strings.Contains(err.Error(), "bilinmeyen komut") {
		t.Fatalf("bilinmeyen: %v", err)
	}
	out, err := cli(t, "mcp-config", "-repo", t.TempDir())
	var cfg struct {
		MCPServers map[string]struct {
			Command string   `json:"command"`
			Args    []string `json:"args"`
		} `json:"mcpServers"`
	}
	if err != nil || json.Unmarshal([]byte(out), &cfg) != nil || cfg.MCPServers["evidence"].Args[0] != "mcp" {
		t.Fatalf("mcp-config: %v %s", err, out)
	}
}

func TestSplitArgs(t *testing.T) {
	pos, flags := splitArgs([]string{"3", "-n", "not", "-snap", "-p=x", "son"})
	if strings.Join(pos, ",") != "3,son" || strings.Join(flags, ",") != "-n,not,-snap,-p=x" {
		t.Fatalf("%v %v", pos, flags)
	}
}

func TestCLIExportArchivePriority(t *testing.T) {
	t.Setenv("EVIDENCE_HOME", t.TempDir())
	if _, err := cli(t, "add", "-p", "k", "-t", "Önemli", "-pri", "high", "-tag", "ui,css", "-tag", "api"); err != nil {
		t.Fatal(err)
	}
	if _, err := cli(t, "add", "-p", "k", "-t", "Sonra", "-pri", "low"); err != nil {
		t.Fatal(err)
	}
	if _, err := cli(t, "add", "-p", "k", "-t", "x", "-pri", "acil"); err == nil {
		t.Fatal("geçersiz öncelik reddedilmeli")
	}
	out, _ := cli(t, "list", "-p", "k")
	if !strings.Contains(out, "! Önemli") || !strings.Contains(out, "#ui #css #api") || !strings.Contains(out, "↓ Sonra") {
		t.Fatalf("list: %s", out)
	}
	if out, _ = cli(t, "export", "1", "-p", "k"); !strings.Contains(out, "## #1 Önemli") || !strings.Contains(out, "**Öncelik:** yüksek") {
		t.Fatalf("export tek: %s", out)
	}
	if out, _ = cli(t, "export", "-p", "k"); !strings.HasPrefix(out, "# k: active (2)") {
		t.Fatalf("export liste: %s", out)
	}
	if _, err := cli(t, "archive", "1", "-p", "k"); err == nil {
		t.Fatal("açık bulgu arşivlenmemeli")
	}
	cli(t, "verify", "1", "-p", "k")
	cli(t, "wontfix", "2", "-p", "k", "-n", "gerek yok")
	if out, err := cli(t, "archive", "-closed", "-p", "k"); err != nil || !strings.Contains(out, "2 bulgu arşivlendi") {
		t.Fatalf("archive -closed: %v %s", err, out)
	}
	if out, _ = cli(t, "list", "-p", "k", "-s", "all"); !strings.Contains(out, "bulgu yok") {
		t.Fatalf("all arşivi göstermemeli: %s", out)
	}
	if out, _ = cli(t, "list", "-p", "k", "-s", "archived"); !strings.Contains(out, "Önemli") || !strings.Contains(out, "Sonra") {
		t.Fatalf("archived: %s", out)
	}
	if out, err := cli(t, "unarchive", "2", "-p", "k"); err != nil || !strings.Contains(out, "arşivde değil") {
		t.Fatalf("unarchive: %v %s", err, out)
	}
	if out, _ = cli(t, "show", "1", "-p", "k"); !strings.Contains(out, "Etiketler: ui, css, api") || !strings.Contains(out, "Arşivde") {
		t.Fatalf("show: %s", out)
	}
}
