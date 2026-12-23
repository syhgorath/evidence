package main

// evidence link: projeyi AI istemcilerine bağlar. evidence hook session-start: oturum başı hatırlatması.

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"evidence/internal/clientcfg"
	"evidence/internal/store"
)

// preferredBinary: MCP ve hook'un çağıracağı ikili. Kurulu Evidence.app varsa onun içindeki (uygulama
// güncellenince MCP de güncellenir; tek ikili), yoksa şu an çalışan.
func preferredBinary() string {
	home, _ := os.UserHomeDir()
	for _, p := range []string{
		filepath.Join(home, "Applications", "Evidence.app", "Contents", "MacOS", "Evidence"),
		"/Applications/Evidence.app/Contents/MacOS/Evidence",
	} {
		if st, err := os.Stat(p); err == nil && st.Mode().IsRegular() {
			return p
		}
	}
	exe, _ := os.Executable()
	return exe
}

// linkChange: yazılacak bir dosya.
type linkChange struct {
	path, label string
	data        []byte
}

func cmdLink(c *cmdCtx) error {
	repo := c.fs.String("repo", ".", "proje klasörü")
	cursor := c.fs.Bool("cursor", false, "Cursor'a da bağla (.cursor/mcp.json)")
	hook := c.fs.Bool("hook", false, "Claude Code oturum başı hatırlatması (.claude/settings.local.json)")
	yes := c.fs.Bool("yes", false, "onay sormadan yaz")
	dry := c.fs.Bool("dry-run", false, "yalnız göster, yazma")
	if err := c.parse(); err != nil {
		return err
	}
	abs, err := filepath.Abs(*repo)
	if err != nil {
		return err
	}
	changes, project, err := planLink(abs, *c.project, *cursor || dirExists(filepath.Join(abs, ".cursor")), *hook)
	if err != nil {
		return err
	}
	if len(changes) == 0 {
		fmt.Fprintf(c.out, "%s zaten bağlı (proje: %s); değişiklik yok.\n", abs, project)
		if !*dry {
			_ = rememberRepo(project, abs) // önceki sürümle bağlanmış projelerin klasörü de kaydedilsin
		}
		return nil
	}
	fmt.Fprintf(c.out, "Proje: %s  ·  komut: %s\n", project, preferredBinary())
	for _, ch := range changes {
		fmt.Fprintf(c.out, "  • %s — %s%s\n", rel(abs, ch.path), ch.label, trackedWarning(abs, ch.path))
	}
	if *dry {
		fmt.Fprintln(c.out, "(kuru çalıştırma) hiçbir dosya yazılmadı.")
		return nil
	}
	if !*yes {
		if ok, err := confirm(c.out, "Yazılsın mı? (y/N) "); err != nil || !ok {
			return errors.Join(errors.New("vazgeçildi; hiçbir dosya yazılmadı"), err)
		}
	}
	for _, ch := range changes {
		if err := writeFileAtomic(ch.path, ch.data); err != nil {
			return err
		}
	}
	if err := rememberRepo(project, abs); err != nil {
		fmt.Fprintf(c.errw, "uyarı: proje klasörü Evidence'a kaydedilemedi (%v); yeniden adlandırmada .evidence.json elle güncellenmeli\n", err)
	}
	fmt.Fprintln(c.out, "Bağlandı. Yeni bir AI oturumu açın (Claude Code: açık oturumda /mcp ile yeniden bağlanın) ve \"bulgulara bak\" deyin.")
	fmt.Fprintf(c.out, "Codex için ~/.codex/config.toml:\n  [mcp_servers.evidence-%s]\n  command = %q\n  args = [\"mcp\", \"-repo\", %q]\n", project, preferredBinary(), abs)
	return nil
}

// planLink: yazılacak dosyaları hesaplar (değişmeyenler listeye girmez).
func planLink(abs, project string, cursor, hook bool) ([]linkChange, string, error) {
	var changes []linkChange
	cfgPath := filepath.Join(abs, store.ConfigFile)
	if project == "" {
		if p, src, err := store.ResolveProject(abs); err == nil && src != "klasör adı" {
			project = p
		} else {
			project = store.SlugFromName(filepath.Base(abs))
		}
	}
	if !store.ValidProject(project) {
		return nil, "", store.ErrBadProject
	}
	if _, err := os.Stat(cfgPath); errors.Is(err, os.ErrNotExist) {
		changes = append(changes, linkChange{cfgPath, "proje eşlemesi oluşturulacak", []byte(fmt.Sprintf("{\n  \"project\": %q\n}\n", project))})
	}
	srv := clientcfg.Server{Command: preferredBinary(), Args: []string{"mcp", "-repo", abs}}
	targets := []string{filepath.Join(abs, ".mcp.json")}
	if cursor {
		targets = append(targets, filepath.Join(abs, ".cursor", "mcp.json"))
	}
	for _, p := range targets {
		ch, err := mergeInto(p, "MCP sunucusu \"evidence\"", func(b []byte) ([]byte, bool, error) { return clientcfg.MergeServer(b, "evidence", srv) })
		if err != nil || ch == nil {
			if err != nil {
				return nil, "", err
			}
			continue
		}
		changes = append(changes, *ch)
	}
	if hook {
		cmd := fmt.Sprintf("%q%s -repo %q", preferredBinary(), clientcfg.HookMarker, abs)
		ch, err := mergeInto(filepath.Join(abs, ".claude", "settings.local.json"), "oturum başı hatırlatması (SessionStart hook)",
			func(b []byte) ([]byte, bool, error) { return clientcfg.MergeSessionHook(b, cmd) })
		if err != nil {
			return nil, "", err
		}
		if ch != nil {
			changes = append(changes, *ch)
		}
	}
	return changes, project, nil
}

func mergeInto(path, label string, merge func([]byte) ([]byte, bool, error)) (*linkChange, error) {
	old, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	out, changed, err := merge(old)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if !changed {
		return nil, nil
	}
	verb := "eklenecek"
	if len(old) > 0 {
		verb = "güncellenecek"
	}
	return &linkChange{path, label + " " + verb, out}, nil
}

// trackedWarning: dosya git'te takip ediliyorsa ya da yok sayılmıyorsa (commit'e girebilir) uyarı; içinde bu
// Mac'e özgü mutlak yollar olacak. Git deposu değilse ya da git yoksa sessiz.
func trackedWarning(repo, path string) string {
	if exec.Command("git", "-C", repo, "rev-parse", "--is-inside-work-tree").Run() != nil {
		return ""
	}
	if exec.Command("git", "-C", repo, "ls-files", "--error-unmatch", path).Run() == nil {
		return "  ⚠ dosya git'te takip ediliyor; içinde bu Mac'e özgü yollar olacak"
	}
	if exec.Command("git", "-C", repo, "check-ignore", "-q", path).Run() != nil {
		return "  ⚠ git bu dosyayı yok saymıyor; commit'e girmemesi için .gitignore'a ekleyin: " + rel(repo, path)
	}
	return ""
}

func confirm(out io.Writer, question string) (bool, error) {
	st, err := os.Stdin.Stat()
	if err != nil || st.Mode()&os.ModeCharDevice == 0 {
		return false, errors.New("etkileşimsiz ortam: onay için -yes verin")
	}
	fmt.Fprint(out, question)
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && strings.TrimSpace(line) == "" {
		return false, errors.New("onay okunamadı (stdin kapalı): -yes verin") // ör. /dev/null da karakter aygıtıdır
	}
	return strings.EqualFold(strings.TrimSpace(line), "y"), nil
}

func writeFileAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".evidence-tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func dirExists(p string) bool { st, err := os.Stat(p); return err == nil && st.IsDir() }

func rel(base, p string) string {
	if r, err := filepath.Rel(base, p); err == nil {
		return r
	}
	return p
}

// cmdHook: Claude Code SessionStart hook'u. Çıktısı oturumun bağlamına eklenir. Hiçbir durumda hata kodu
// döndürmez (oturumu bozmasın); açık ya da onay bekleyen bulgu yoksa hiçbir şey yazmaz.
func cmdHook(c *cmdCtx) error {
	repo := c.fs.String("repo", ".", "proje klasörü")
	if err := c.parse(); err != nil || len(c.pos) != 1 || c.pos[0] != "session-start" {
		fmt.Fprintln(c.errw, "kullanım: evidence hook session-start [-repo klasör]")
		return nil
	}
	if line := sessionSummary(*c.project, *repo); line != "" {
		fmt.Fprintln(c.out, line)
	}
	return nil
}

func sessionSummary(project, repo string) string {
	proj, err := projectFor(project, repo)
	if err != nil {
		return ""
	}
	st, err := openStore()
	if err != nil {
		return ""
	}
	active, _ := st.Query(proj, store.FilterActive)
	fixed, _ := st.Query(proj, store.StatusFixed)
	if len(active) == 0 && len(fixed) == 0 {
		return ""
	}
	high := 0
	for _, f := range active {
		if f.Priority == store.PriorityHigh {
			high++
		}
	}
	parts := []string{fmt.Sprintf("%d açık bulgu", len(active))}
	if high > 0 {
		parts[0] += fmt.Sprintf(" (%d yüksek öncelikli)", high)
	}
	if len(fixed) > 0 {
		parts = append(parts, fmt.Sprintf("%d düzeltme kullanıcı onayı bekliyor", len(fixed)))
	}
	return fmt.Sprintf("evidence: %s projesinde %s. Kullanıcı \"bulgulara bak\" derse evidence_list ile başla.", proj, strings.Join(parts, ", "))
}

// rememberRepo: projenin klasörünü depoya yazar (proje ayarlarında görünür; yeniden adlandırma .evidence.json'ı günceller).
func rememberRepo(project, abs string) error {
	st, err := openStore()
	if err != nil {
		return err
	}
	if err := st.EnsureProject(project); err != nil {
		return err
	}
	return st.SetProjectRepo(project, abs)
}
