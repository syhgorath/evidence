package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"evidence"
	"evidence/internal/capture"
	"evidence/internal/export"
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
	priority := c.fs.String("pri", "", "öncelik: high | normal | low")
	var imgs, ctx, tags multi
	c.fs.Var(&imgs, "i", "görsel dosyası (tekrarlanabilir)")
	c.fs.Var(&ctx, "c", "bağlam anahtar=değer (tekrarlanabilir)")
	c.fs.Var(&tags, "tag", "etiket (tekrarlanabilir ya da virgülle)")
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
	in := store.New{Title: *title, Description: *desc, Expected: *expected, Steps: *steps,
		Priority: *priority, Tags: splitTags(tags)}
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

// splitTags: "-tag a,b -tag c" → [a b c].
func splitTags(in []string) []string {
	var out []string
	for _, t := range in {
		out = append(out, strings.Split(t, ",")...)
	}
	return out
}

func cmdList(c *cmdCtx) error {
	status := c.fs.String("s", "active", "süzgeç: active | all | archived | durum")
	if err := c.parse(); err != nil {
		return err
	}
	proj, err := projectFor(*c.project, *c.dir)
	if err != nil {
		return err
	}
	st, err := openStore()
	if err != nil {
		return err
	}
	list, err := st.Query(proj, *status)
	if err != nil {
		return err
	}
	if len(list) == 0 {
		fmt.Fprintf(c.out, "%s: bulgu yok (%s)\n", proj, *status)
		return nil
	}
	for _, f := range list {
		fmt.Fprintln(c.out, listLine(f))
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
	exe, _ := os.Executable()
	if done, err := st.RegisterMCP(proj, evidence.Build().String(), exe); err == nil {
		defer done() // uygulamanın "AI bağlantıları" listesi için
		// İstemci süreci sinyalle kapatırsa da kayıt silinsin (stdin kapanınca defer zaten çalışır).
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP)
		go func() { <-sig; done(); os.Exit(0) }()
	}
	return (&mcp.Server{Store: st, Project: proj}).ServeStdio(os.Stdin, c.out)
}

func cmdMCPConfig(c *cmdCtx) error {
	repo := c.fs.String("repo", ".", "proje klasörü")
	if err := c.parse(); err != nil {
		return err
	}
	abs, _ := filepath.Abs(*repo)
	cfg := map[string]any{"mcpServers": map[string]any{"evidence": map[string]any{
		"command": preferredBinary(), "args": []string{"mcp", "-repo", abs},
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

func cmdExport(c *cmdCtx) error {
	status := c.fs.String("s", "active", "numara verilmezse süzgeç: active | all | archived | durum")
	if err := c.parse(); err != nil {
		return err
	}
	if len(c.pos) > 0 {
		st, proj, id, err := target(c.pos, *c.project, *c.dir)
		if err != nil {
			return err
		}
		f, err := st.Get(proj, id)
		if err != nil {
			return err
		}
		fmt.Fprint(c.out, export.Finding(f, imagePath(st)))
		return nil
	}
	proj, err := projectFor(*c.project, *c.dir)
	if err != nil {
		return err
	}
	st, err := openStore()
	if err != nil {
		return err
	}
	list, err := st.Query(proj, *status)
	if err != nil {
		return err
	}
	fmt.Fprint(c.out, export.List(proj, *status, list, imagePath(st)))
	return nil
}

func imagePath(st *store.Store) export.ImagePath {
	return func(f *store.Finding, name string) string {
		p, _ := st.ImagePath(f, name)
		return p
	}
}

func cmdArchive(c *cmdCtx) error {
	closed := c.fs.Bool("closed", false, "projedeki tüm kapanmış bulguları arşivle")
	if err := c.parse(); err != nil {
		return err
	}
	if *closed && c.name == "archive" {
		proj, err := projectFor(*c.project, *c.dir)
		if err != nil {
			return err
		}
		st, err := openStore()
		if err != nil {
			return err
		}
		n, err := st.ArchiveClosed(proj)
		if err == nil {
			fmt.Fprintf(c.out, "%s: %d bulgu arşivlendi\n", proj, n)
		}
		return err
	}
	st, proj, id, err := target(c.pos, *c.project, *c.dir)
	if err != nil {
		return err
	}
	f, err := st.SetArchived(proj, id, store.ByUser, c.name == "archive")
	if err != nil {
		return err
	}
	state := "arşivde değil"
	if f.Archived {
		state = "arşivde"
	}
	fmt.Fprintf(c.out, "%s #%d %s\n", proj, f.ID, state)
	return nil
}

// cmdOCR: görüntüdeki yazılar (macOS Vision); x-ray'in OCR kısmını denemek için.
func cmdOCR(c *cmdCtx) error {
	if err := c.parse(); err != nil {
		return err
	}
	if len(c.pos) != 1 {
		return errors.New("kullanım: evidence ocr <görsel.png>")
	}
	if !ocrSupported {
		return errors.New("OCR yalnız macOS'ta (cgo ile derlenmiş ikili)")
	}
	b, err := os.ReadFile(c.pos[0])
	if err != nil {
		return err
	}
	lines := ocrLines(b)
	if len(lines) == 0 {
		fmt.Fprintln(c.out, "(yazı bulunamadı)")
		return nil
	}
	for _, l := range lines {
		fmt.Fprintln(c.out, store.MaskSecrets(l))
	}
	return nil
}
