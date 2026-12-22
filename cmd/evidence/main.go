// evidence: projelerdeki hataları ekran görüntüsüyle kaydeden ve MCP üzerinden AI'a açan araç.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"evidence"
	"evidence/internal/store"
)

var version = evidence.Version()

const usage = `evidence: proje bulguları (hata kayıtları) ve AI için MCP sunucusu

Kullanım:
  evidence init    [-p proje] [-C klasör]         .evidence.json oluşturur
  evidence add     -t başlık [-d açıklama] [-e beklenen] [-s adımlar] [-pri high|low]
                   [-tag etiket]... [-i görsel.png]... [-snap] [-clip] [-c anahtar=değer]...
  evidence list    [-s active|all|archived|open|in_progress|fixed|verified|wontfix]
  evidence export  [<no>] [-s süzgeç]                 Markdown (issue'ya yapıştırmak için)
  evidence archive <no> | -closed                  kapanmış bulguyu arşive al
  evidence unarchive <no>
  evidence show    <no>
  evidence verify  <no> [-n not]                  düzeltmeyi onayla (kapat)
  evidence reopen  <no> -n not                    düzelmemiş: yeniden aç
  evidence wontfix <no> -n not                    düzeltilmeyecek
  evidence note    <no> -n not
  evidence projects
  evidence ui      [-browser [-noopen]]           masaüstü arayüzü (pencere ya da tarayıcı)
  evidence mcp     [-repo klasör]                 stdio MCP sunucusu
  evidence mcp-config [-repo klasör]              .mcp.json için örnek girdi
  evidence link    [-repo klasör] [-cursor] [-hook] [-dry-run] [-yes]
                                                   projeyi AI'a bağla (.mcp.json; önce gösterir)
  evidence hook session-start [-repo klasör]       Claude Code oturum başı hatırlatması
  evidence ocr     <görsel.png>                     görüntüdeki yazılar (x-ray OCR'ını denemek için)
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

// cmdCtx: bir komutun girdisi. Ortak bayraklar (-p, -C) önceden tanımlıdır; komut kendi bayraklarını
// fs'ye ekleyip parse() çağırır.
type cmdCtx struct {
	name    string
	pos     []string // konumsal argümanlar (ör. bulgu numarası)
	flags   []string
	fs      *flag.FlagSet
	project *string
	dir     *string
	out     io.Writer
	errw    io.Writer
}

func (c *cmdCtx) parse() error { return c.fs.Parse(c.flags) }

type command func(c *cmdCtx) error

// commands: komut adı → işleyici. Yeni komut buraya ve usage'a eklenir.
var commands map[string]command

func init() {
	commands = map[string]command{
		"help": cmdHelp, "-h": cmdHelp, "--help": cmdHelp,
		"version": cmdVersion, "-v": cmdVersion, "--version": cmdVersion,
		"init": cmdInit, "add": cmdAdd, "list": cmdList, "show": cmdShow,
		"verify": cmdStatus, "reopen": cmdStatus, "wontfix": cmdStatus, "note": cmdStatus,
		"projects": cmdProjects, "ui": cmdUI, "export": cmdExport,
		"archive": cmdArchive, "unarchive": cmdArchive,
		"mcp": cmdMCP, "-mcp": cmdMCP, "mcp-config": cmdMCPConfig,
		"link": cmdLink, "hook": cmdHook, "ocr": cmdOCR,
	}
}

func run(args []string, out, errw io.Writer) error {
	if len(args) == 0 {
		fmt.Fprint(out, usage)
		return nil
	}
	name, rest := args[0], args[1:]
	cmd, ok := commands[name]
	if !ok {
		fmt.Fprint(errw, usage)
		return fmt.Errorf("bilinmeyen komut: %s", name)
	}
	pos, flagArgs := splitArgs(rest)
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(errw)
	c := &cmdCtx{name: name, pos: pos, flags: flagArgs, fs: fs, out: out, errw: errw,
		project: fs.String("p", "", "proje"), dir: fs.String("C", ".", "klasör")}
	return cmd(c)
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
	return a == "snap" || a == "clip" || a == "browser" || a == "noopen" || a == "closed" || a == "cursor" || a == "hook" || a == "yes" || a == "dry-run" || a == "h" || a == "help"
}
