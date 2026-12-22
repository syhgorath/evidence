// evidence: projelerdeki hataları ekran görüntüsüyle kaydeden ve MCP üzerinden AI'a açan araç.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"evidence"
	"evidence/internal/capture"
	"evidence/internal/mcp"
	"evidence/internal/store"
)

var version = evidence.Version()

const usage = `evidence: proje bulguları (hata kayıtları) ve AI için MCP sunucusu

Kullanım:
  evidence init    [-p proje] [-C klasör]         .evidence.json oluşturur
  evidence add     -t başlık [-d açıklama] [-e beklenen] [-s adımlar]
                   [-i görsel.png]... [-snap] [-clip] [-c anahtar=değer]...
  evidence list    [-s active|all|open|in_progress|fixed|verified|wontfix]
  evidence show    <no>
  evidence verify  <no> [-n not]                  düzeltmeyi onayla (kapat)
  evidence reopen  <no> -n not                    düzelmemiş: yeniden aç
  evidence wontfix <no> -n not                    düzeltilmeyecek
  evidence note    <no> -n not
  evidence projects
  evidence ui      [-browser [-noopen]]           masaüstü arayüzü (pencere ya da tarayıcı)
  evidence mcp     [-repo klasör]                 stdio MCP sunucusu
  evidence mcp-config [-repo klasör]              .mcp.json için örnek girdi
  evidence version

Ortak: -p proje (verilmezse .evidence.json ya da klasör adı), -C klasör.
Depo: $EVIDENCE_HOME, yoksa kullanıcı yapılandırma klasörü/evidence.
`

func main() {
	args := os.Args[1:]
	// .app içinden çift tıklamayla açılınca (argümansız ya da eski macOS'un -psn_ argümanıyla) arayüz başlar
	if len(args) == 0 || strings.HasPrefix(args[0], "-psn_") {
		if exe, err := os.Executable(); err == nil && strings.Contains(exe, ".app/Contents/MacOS/") {
			args = []string{"ui"}
		}
	}
	if err := run(args, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "hata:", err)
		os.Exit(1)
	}
}

type multi []string

func (m *multi) String() string     { return strings.Join(*m, ",") }
func (m *multi) Set(v string) error { *m = append(*m, v); return nil }

func openStore() (*store.Store, error) {
	root, err := store.DefaultRoot()
	if err != nil {
		return nil, err
	}
	return store.Open(root)
}

// projectFor: -p verilmişse o, yoksa klasörden çözülür.
func projectFor(p, dir string) (string, error) {
	if p != "" {
		if !store.ValidProject(p) {
			return "", store.ErrBadProject
		}
		return p, nil
	}
	name, _, err := store.ResolveProject(dir)
	return name, err
}

// splitArgs: "<no>" konumsal argümanını bayrakların önünde ya da arkasında kabul eder.
func splitArgs(args []string) (pos []string, flags []string) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") {
			flags = append(flags, a)
			if !strings.Contains(a, "=") && i+1 < len(args) && !isBoolFlag(a) {
				flags = append(flags, args[i+1])
				i++
			}
			continue
		}
		pos = append(pos, a)
	}
	return
}

func isBoolFlag(a string) bool {
	a = strings.TrimLeft(a, "-")
	return a == "snap" || a == "clip" || a == "browser" || a == "noopen" || a == "h" || a == "help"
}

func run(args []string, out, errw io.Writer) error {
	if len(args) == 0 {
		fmt.Fprint(out, usage)
		return nil
	}
	cmd, rest := args[0], args[1:]
	pos, flagArgs := splitArgs(rest)
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(errw)
	project := fs.String("p", "", "proje")
	dir := fs.String("C", ".", "klasör")

	switch cmd {
	case "help", "-h", "--help":
		fmt.Fprint(out, usage)
		return nil
	case "version", "-v", "--version":
		fmt.Fprintln(out, "evidence", evidence.Build())
		return nil

	case "init":
		if err := fs.Parse(flagArgs); err != nil {
			return err
		}
		name := *project
		if name == "" {
			abs, _ := filepath.Abs(*dir)
			name = store.SlugFromName(filepath.Base(abs))
		}
		p, err := store.WriteProjectConfig(*dir, name)
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%s zaten var", filepath.Join(*dir, store.ConfigFile))
		}
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "%s yazıldı (proje: %s)\n", p, name)
		return nil

	case "add":
		title := fs.String("t", "", "başlık")
		desc := fs.String("d", "", "açıklama")
		expected := fs.String("e", "", "beklenen davranış")
		steps := fs.String("s", "", "tekrarlama adımları")
		snap := fs.Bool("snap", false, "ekrandan bölge seç (macOS screencapture)")
		clip := fs.Bool("clip", false, "panodaki görseli ekle (macOS)")
		var imgs, ctx multi
		fs.Var(&imgs, "i", "görsel dosyası (tekrarlanabilir)")
		fs.Var(&ctx, "c", "bağlam anahtar=değer (tekrarlanabilir)")
		if err := fs.Parse(flagArgs); err != nil {
			return err
		}
		if *title == "" && len(pos) > 0 {
			*title = strings.Join(pos, " ")
		}
		proj, err := projectFor(*project, *dir)
		if err != nil {
			return err
		}
		in := store.New{Title: *title, Description: *desc, Expected: *expected, Steps: *steps, Context: map[string]string{}}
		for _, kv := range ctx {
			k, v, ok := strings.Cut(kv, "=")
			if !ok {
				return fmt.Errorf("-c anahtar=değer biçiminde olmalı: %q", kv)
			}
			in.Context[k] = v
		}
		for _, p := range imgs {
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			in.Images = append(in.Images, store.Image{Data: b})
		}
		if *clip {
			b, err := capture.Clipboard()
			if err != nil {
				return err
			}
			in.Images = append(in.Images, store.Image{Data: b})
		}
		if *snap {
			b, err := capture.Region()
			if err != nil {
				return err
			}
			in.Images = append(in.Images, store.Image{Data: b})
		}
		st, err := openStore()
		if err != nil {
			return err
		}
		f, err := st.Create(proj, in)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "%s #%d kaydedildi (%d görsel)\n", proj, f.ID, len(f.Images))
		return nil

	case "list":
		status := fs.String("s", "active", "süzgeç")
		if err := fs.Parse(flagArgs); err != nil {
			return err
		}
		proj, err := projectFor(*project, *dir)
		if err != nil {
			return err
		}
		var sts []string
		switch *status {
		case "active":
			sts = []string{store.StatusOpen, store.StatusInProgress}
		case "all":
		default:
			if !store.ValidStatus(*status) {
				return fmt.Errorf("bilinmeyen durum: %s", *status)
			}
			sts = []string{*status}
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
			fmt.Fprintf(out, "%s: bulgu yok (%s)\n", proj, *status)
			return nil
		}
		for _, f := range list {
			img := ""
			if len(f.Images) > 0 {
				img = fmt.Sprintf("  [%d görsel]", len(f.Images))
			}
			fmt.Fprintf(out, "#%-4d %-12s %s%s\n", f.ID, statusLabel(f.Status), f.Title, img)
		}
		return nil

	case "show":
		if err := fs.Parse(flagArgs); err != nil {
			return err
		}
		st, proj, id, err := target(pos, *project, *dir)
		if err != nil {
			return err
		}
		f, err := st.Get(proj, id)
		if err != nil {
			return err
		}
		printFinding(out, st, f)
		return nil

	case "verify", "reopen", "wontfix", "note":
		note := fs.String("n", "", "not")
		if err := fs.Parse(flagArgs); err != nil {
			return err
		}
		status := map[string]string{"verify": store.StatusVerified, "reopen": store.StatusOpen, "wontfix": store.StatusWontFix, "note": ""}[cmd]
		if cmd != "verify" && strings.TrimSpace(*note) == "" {
			return fmt.Errorf("%s için -n not gerekli", cmd)
		}
		st, proj, id, err := target(pos, *project, *dir)
		if err != nil {
			return err
		}
		f, err := st.Update(proj, id, store.ByUser, status, *note)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "%s #%d → %s\n", proj, f.ID, statusLabel(f.Status))
		return nil

	case "projects":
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
			fmt.Fprintf(out, "%-24s aktif %d, onay bekleyen %d\n", p, len(active), len(fixed))
		}
		return nil

	case "ui":
		browser := fs.Bool("browser", false, "pencere yerine varsayılan tarayıcıda aç")
		noOpen := fs.Bool("noopen", false, "-browser ile: adresi açma, yalnız yazdır")
		if err := fs.Parse(flagArgs); err != nil {
			return err
		}
		return runUI(*browser, *noOpen, out)

	case "mcp", "-mcp":
		repo := fs.String("repo", ".", "proje klasörü")
		if err := fs.Parse(flagArgs); err != nil {
			return err
		}
		proj, err := projectFor(*project, *repo)
		if err != nil {
			return err
		}
		st, err := openStore()
		if err != nil {
			return err
		}
		mcp.Version = version
		return (&mcp.Server{Store: st, Project: proj}).ServeStdio(os.Stdin, out)

	case "mcp-config":
		repo := fs.String("repo", ".", "proje klasörü")
		if err := fs.Parse(flagArgs); err != nil {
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
		fmt.Fprintln(out, string(b))
		return nil
	}
	fmt.Fprint(errw, usage)
	return fmt.Errorf("bilinmeyen komut: %s", cmd)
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

func statusLabel(s string) string {
	switch s {
	case store.StatusOpen:
		return "açık"
	case store.StatusInProgress:
		return "çalışılıyor"
	case store.StatusFixed:
		return "düzeltildi"
	case store.StatusVerified:
		return "doğrulandı"
	case store.StatusWontFix:
		return "yapılmayacak"
	}
	return s
}

func printFinding(w io.Writer, st *store.Store, f *store.Finding) {
	fmt.Fprintf(w, "#%d  %s  [%s, kaynak: %s]\n", f.ID, f.Title, statusLabel(f.Status), f.Source)
	sec := func(name, v string) {
		if v != "" {
			fmt.Fprintf(w, "\n%s:\n%s\n", name, v)
		}
	}
	sec("Açıklama", f.Description)
	sec("Beklenen", f.Expected)
	sec("Adımlar", f.Steps)
	if len(f.Context) > 0 {
		fmt.Fprintln(w, "\nBağlam:")
		for k, v := range f.Context {
			fmt.Fprintf(w, "  %s = %s\n", k, v)
		}
	}
	if len(f.Images) > 0 {
		fmt.Fprintln(w, "\nGörseller:")
		for _, n := range f.Images {
			p, _ := st.ImagePath(f, n)
			fmt.Fprintf(w, "  %s\n", p)
		}
	}
	fmt.Fprintln(w, "\nGeçmiş:")
	for _, e := range f.History {
		line := e.At.Local().Format("2006-01-02 15:04") + "  " + e.By
		if e.Status != "" {
			line += "  → " + statusLabel(e.Status)
		}
		if e.Note != "" {
			line += "  " + e.Note
		}
		fmt.Fprintln(w, "  "+line)
	}
}
