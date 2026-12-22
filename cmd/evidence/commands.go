package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"evidence"
	"evidence/internal/capture"
	"evidence/internal/mcp"
	"evidence/internal/store"
)

func cmdHelp(c *cmdCtx) error {
	fmt.Fprint(c.out, usage)
	return nil
}

func cmdVersion(c *cmdCtx) error {
	fmt.Fprintln(c.out, "evidence", evidence.Build())
	return nil
}

func cmdInit(c *cmdCtx) error {
	if err := c.parse(); err != nil {
		return err
	}
	name := *c.project
	if name == "" {
		abs, _ := filepath.Abs(*c.dir)
		name = store.SlugFromName(filepath.Base(abs))
	}
	p, err := store.WriteProjectConfig(*c.dir, name)
	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf("%s zaten var", filepath.Join(*c.dir, store.ConfigFile))
	}
	if err != nil {
		return err
	}
	fmt.Fprintf(c.out, "%s yazıldı (proje: %s)\n", p, name)
	return nil
}

func cmdAdd(c *cmdCtx) error {
	title := c.fs.String("t", "", "başlık")
	desc := c.fs.String("d", "", "açıklama")
	expected := c.fs.String("e", "", "beklenen davranış")
	steps := c.fs.String("s", "", "tekrarlama adımları")
	snap := c.fs.Bool("snap", false, "ekrandan bölge seç (macOS screencapture)")
	clip := c.fs.Bool("clip", false, "panodaki görseli ekle (macOS)")
	var imgs, ctx multi
	c.fs.Var(&imgs, "i", "görsel dosyası (tekrarlanabilir)")
	c.fs.Var(&ctx, "c", "bağlam anahtar=değer (tekrarlanabilir)")
	if err := c.parse(); err != nil {
		return err
	}
	if *title == "" && len(c.pos) > 0 {
		*title = strings.Join(c.pos, " ")
	}
	proj, err := projectFor(*c.project, *c.dir)
	if err != nil {
		return err
	}
	in := store.New{Title: *title, Description: *desc, Expected: *expected, Steps: *steps}
	if in.Context, err = parseContextFlags(ctx); err != nil {
		return err
	}
	if in.Images, err = collectImages(imgs, *clip, *snap); err != nil {
		return err
	}
	st, err := openStore()
	if err != nil {
		return err
	}
	f, err := st.Create(proj, in)
	if err != nil {
		return err
	}
	fmt.Fprintf(c.out, "%s #%d kaydedildi (%d görsel)\n", proj, f.ID, len(f.Images))
	return nil
}

func parseContextFlags(kvs []string) (map[string]string, error) {
	out := map[string]string{}
	for _, kv := range kvs {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			return nil, fmt.Errorf("-c anahtar=değer biçiminde olmalı: %q", kv)
		}
		out[k] = v
	}
	return out, nil
}

// collectImages: dosyalar, sonra pano, sonra ekrandan seçim (verilen sırayla).
func collectImages(files []string, clip, snap bool) ([]store.Image, error) {
	var out []store.Image
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		out = append(out, store.Image{Data: b})
	}
	sources := []struct {
		on  bool
		get func() ([]byte, error)
	}{{clip, capture.Clipboard}, {snap, capture.Region}}
	for _, src := range sources {
		if !src.on {
			continue
		}
		b, err := src.get()
		if err != nil {
			return nil, err
		}
		out = append(out, store.Image{Data: b})
	}
	return out, nil
}

// statusFilter: CLI süzgeci → durumlar ("all": hepsi).
func statusFilter(s string) ([]string, error) {
	switch s {
	case "active":
		return []string{store.StatusOpen, store.StatusInProgress}, nil
	case "all":
		return nil, nil
	}
	if !store.ValidStatus(s) {
		return nil, fmt.Errorf("bilinmeyen durum: %s", s)
	}
	return []string{s}, nil
}

func cmdList(c *cmdCtx) error {
	status := c.fs.String("s", "active", "süzgeç")
	if err := c.parse(); err != nil {
		return err
	}
	proj, err := projectFor(*c.project, *c.dir)
	if err != nil {
		return err
	}
	sts, err := statusFilter(*status)
	if err != nil {
		return err
	}
	st, err := openStore()
	if err != nil {
		return err
	}
	list, err := st.List(proj, sts...)
	if err != nil {
		return err
	}
	if len(list) == 0 {
		fmt.Fprintf(c.out, "%s: bulgu yok (%s)\n", proj, *status)
		return nil
	}
	for _, f := range list {
		img := ""
		if len(f.Images) > 0 {
			img = fmt.Sprintf("  [%d görsel]", len(f.Images))
		}
		fmt.Fprintf(c.out, "#%-4d %-12s %s%s\n", f.ID, statusLabel(f.Status), f.Title, img)
	}
	return nil
}

func cmdShow(c *cmdCtx) error {
	if err := c.parse(); err != nil {
		return err
	}
	st, proj, id, err := target(c.pos, *c.project, *c.dir)
	if err != nil {
		return err
	}
	f, err := st.Get(proj, id)
	if err != nil {
		return err
	}
	printFinding(c.out, st, f)
	return nil
}

// statusOf: kullanıcının durum komutları; "note" yalnız not ekler.
var statusOf = map[string]string{"verify": store.StatusVerified, "reopen": store.StatusOpen, "wontfix": store.StatusWontFix, "note": ""}

func cmdStatus(c *cmdCtx) error {
	note := c.fs.String("n", "", "not")
	if err := c.parse(); err != nil {
		return err
	}
	if c.name != "verify" && strings.TrimSpace(*note) == "" {
		return fmt.Errorf("%s için -n not gerekli", c.name)
	}
	st, proj, id, err := target(c.pos, *c.project, *c.dir)
	if err != nil {
		return err
	}
	f, err := st.Update(proj, id, store.ByUser, statusOf[c.name], *note)
	if err != nil {
		return err
	}
	fmt.Fprintf(c.out, "%s #%d → %s\n", proj, f.ID, statusLabel(f.Status))
	return nil
}

func cmdProjects(c *cmdCtx) error {
	st, err := openStore()
	if err != nil {
		return err
	}
	ps, err := st.Projects()
	if err != nil {
		return err
	}
	for _, p := range ps {
		active, _ := st.List(p, store.StatusOpen, store.StatusInProgress)
		fixed, _ := st.List(p, store.StatusFixed)
		fmt.Fprintf(c.out, "%-24s aktif %d, onay bekleyen %d\n", p, len(active), len(fixed))
	}
	return nil
}

func cmdUI(c *cmdCtx) error {
	browser := c.fs.Bool("browser", false, "pencere yerine varsayılan tarayıcıda aç")
	noOpen := c.fs.Bool("noopen", false, "-browser ile: adresi açma, yalnız yazdır")
	if err := c.parse(); err != nil {
		return err
	}
	return runUI(*browser, *noOpen, c.out)
}

func cmdMCP(c *cmdCtx) error {
	repo := c.fs.String("repo", ".", "proje klasörü")
	if err := c.parse(); err != nil {
		return err
	}
	proj, err := projectFor(*c.project, *repo)
	if err != nil {
		return err
	}
	st, err := openStore()
	if err != nil {
		return err
	}
	mcp.Version = version
	return (&mcp.Server{Store: st, Project: proj}).ServeStdio(os.Stdin, c.out)
}

func cmdMCPConfig(c *cmdCtx) error {
	repo := c.fs.String("repo", ".", "proje klasörü")
	if err := c.parse(); err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	abs, _ := filepath.Abs(*repo)
	cfg := map[string]any{"mcpServers": map[string]any{"evidence": map[string]any{
		"command": exe, "args": []string{"mcp", "-repo", abs},
	}}}
	b, _ := json.MarshalIndent(cfg, "", "  ")
	fmt.Fprintln(c.out, string(b))
	return nil
}

func target(pos []string, project, dir string) (*store.Store, string, int, error) {
	if len(pos) != 1 {
		return nil, "", 0, errors.New("bulgu numarası gerekli")
	}
	id, err := strconv.Atoi(strings.TrimPrefix(pos[0], "#"))
	if err != nil || id <= 0 {
		return nil, "", 0, fmt.Errorf("geçersiz bulgu numarası: %s", pos[0])
	}
	proj, err := projectFor(project, dir)
	if err != nil {
		return nil, "", 0, err
	}
	st, err := openStore()
	return st, proj, id, err
}
