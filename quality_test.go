package evidence

// Kalite kapısı: kodun büyüyüp refaktör gerektirecek hale gelmesini baştan engelleyen kurallar.
// `go test ./...` (dolayısıyla scripts/check.sh ve CI) bunları her değişiklikte denetler.
// Bir sınırı gevşetmek gerekiyorsa değeri burada, gerekçesiyle birlikte değiştirin: değişiklik
// diff'te görünür ve gözden geçirilir. Kurallar ve gerekçeleri: docs/standards.md.

import (
	"bufio"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const (
	maxGoFileLines     = 400 // üretim kodu
	maxGoTestFileLines = 500
	maxFuncLines       = 60 // üretim kodu; testler hariç
	maxFuncComplexity  = 15 // dallanma sayısı + 1 (if, for, case, &&, ||)
	maxJSFileLines     = 300
	maxCSSFileLines    = 320
	maxHTMLFileLines   = 200
	maxScriptLines     = 200 // scripts/*.sh, *.swift
)

// allowedImports: paketler arası bağımlılık kuralları (katmanlar). Listede olmayan iç paket içe aktarılamaz.
var allowedImports = map[string][]string{
	"evidence":                    {},
	"evidence/internal/store":     {},
	"evidence/internal/capture":   {},
	"evidence/internal/mcp":       {"evidence/internal/store"},
	"evidence/internal/export":    {"evidence/internal/store"},
	"evidence/internal/clientcfg": {},
	"evidence/internal/watch":     {"evidence/internal/store"},
	"evidence/internal/web":       {"evidence/internal/store", "evidence/internal/capture", "evidence/internal/export"},
	"evidence/cmd/evidence":       {"*"},
}

// allowedThirdParty: standart kütüphane dışı bağımlılıklar ve kullanılabilecekleri paket.
var allowedThirdParty = map[string]string{
	"github.com/webview/webview_go": "evidence/cmd/evidence",
}

// pureJS: DOM'a ve başka modüle bağlı olmayan saf modüller; Node testleriyle (internal/web/jstest) denetlenir.
var pureJS = []string{"internal/web/assets/js/ago.js", "internal/web/assets/js/search.js", "internal/web/assets/js/pixel.js", "internal/web/assets/js/keys.js", "internal/web/assets/js/xraydata.js", "internal/web/assets/js/i18ndata.js", "internal/web/assets/js/phrases-en.js", "internal/web/assets/js/slug.js"}

// forbiddenJS: arayüzde yasak API'ler (XSS ve CSP). Metin her zaman textContent/el() ile yazılır. localStorage da yasak:
// pencerenin portu her açılışta değişir, localStorage porta bağlıdır; kalıcı tercihler /api/prefs ile config.json'a.
var forbiddenJS = regexp.MustCompile(`\.innerHTML\b|\.outerHTML\b|insertAdjacentHTML|document\.write|\beval\(|new Function\(|setTimeout\(\s*['"]|\b(local|session)Storage\.`)

type goFile struct {
	path string
	pkg  string // içe aktarma yolu
	test bool
}

func repoFiles(t *testing.T, exts ...string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "dist", "node_modules", "testdata":
				return filepath.SkipDir
			}
			return nil
		}
		for _, e := range exts {
			if strings.HasSuffix(p, e) {
				out = append(out, filepath.ToSlash(p))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(out)
	return out
}

func goFiles(t *testing.T) []goFile {
	var out []goFile
	for _, p := range repoFiles(t, ".go") {
		dir := filepath.ToSlash(filepath.Dir(p))
		pkg := "evidence"
		if dir != "." {
			pkg += "/" + dir
		}
		out = append(out, goFile{path: p, pkg: pkg, test: strings.HasSuffix(p, "_test.go")})
	}
	return out
}

func lineCount(t *testing.T, p string) int {
	t.Helper()
	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	n := 0
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for sc.Scan() {
		n++
	}
	return n
}

func TestFileSizes(t *testing.T) {
	check := func(p string, max int) {
		if n := lineCount(t, p); n > max {
			t.Errorf("%s: %d satır (sınır %d) — dosyayı konuya göre bölün", p, n, max)
		}
	}
	for _, f := range goFiles(t) {
		if f.test {
			check(f.path, maxGoTestFileLines)
		} else {
			check(f.path, maxGoFileLines)
		}
	}
	for _, p := range repoFiles(t, ".js", ".mjs") {
		check(p, maxJSFileLines)
	}
	for _, p := range repoFiles(t, ".css") {
		check(p, maxCSSFileLines)
	}
	for _, p := range repoFiles(t, ".html") {
		check(p, maxHTMLFileLines)
	}
	for _, p := range repoFiles(t, ".sh", ".swift") {
		check(p, maxScriptLines)
	}
}

func complexity(body *ast.BlockStmt) int {
	c := 1
	ast.Inspect(body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt, *ast.CaseClause, *ast.CommClause:
			c++
		case *ast.BinaryExpr:
			if x.Op == token.LAND || x.Op == token.LOR {
				c++
			}
		case *ast.FuncLit:
			return false // iç fonksiyon ayrı sayılmaz; çok büyürse dışarı alınmalı
		}
		return true
	})
	return c
}

func TestFunctionSize(t *testing.T) {
	fset := token.NewFileSet()
	for _, f := range goFiles(t) {
		if f.test {
			continue
		}
		af, err := parser.ParseFile(fset, f.path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range af.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			name := fd.Name.Name
			if fd.Recv != nil && len(fd.Recv.List) > 0 {
				name = "(…)." + name
			}
			lines := fset.Position(fd.End()).Line - fset.Position(fd.Pos()).Line + 1
			if lines > maxFuncLines {
				t.Errorf("%s: %s %d satır (sınır %d) — yardımcı fonksiyonlara bölün", f.path, name, lines, maxFuncLines)
			}
			if c := complexity(fd.Body); c > maxFuncComplexity {
				t.Errorf("%s: %s karmaşıklık %d (sınır %d) — dalları ayrı fonksiyonlara alın", f.path, name, c, maxFuncComplexity)
			}
		}
	}
}

func TestPackageDependencies(t *testing.T) {
	fset := token.NewFileSet()
	for _, f := range goFiles(t) {
		allowed, known := allowedImports[f.pkg]
		if !known {
			t.Errorf("%s: %s paketi quality_test.go allowedImports'ta yok — katmanını tanımlayın", f.path, f.pkg)
			continue
		}
		af, err := parser.ParseFile(fset, f.path, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, im := range af.Imports {
			path, _ := strconv.Unquote(im.Path.Value)
			switch {
			case path == "C" || !strings.Contains(strings.SplitN(path, "/", 2)[0], "."):
				if !strings.HasPrefix(path, "evidence") {
					continue // standart kütüphane / cgo
				}
				if f.test && path == f.pkg {
					continue
				}
				if !importAllowed(allowed, path) {
					t.Errorf("%s: %s, %s paketini içe aktaramaz (izinli: %v)", f.path, f.pkg, path, allowed)
				}
			default:
				if owner, ok := allowedThirdParty[path]; !ok || owner != f.pkg {
					t.Errorf("%s: dış bağımlılık %s izinli değil — gerekçesiyle allowedThirdParty'ye ekleyin", f.path, path)
				}
			}
		}
	}
}

func importAllowed(allowed []string, path string) bool {
	for _, a := range allowed {
		if a == "*" || a == path {
			return true
		}
	}
	return false
}

func TestFrontendRules(t *testing.T) {
	for _, p := range repoFiles(t, ".js", ".mjs", ".html") {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(b), "\n") {
			if m := forbiddenJS.FindString(line); m != "" {
				hint := "metni textContent/el() ile yazın"
				if strings.Contains(m, "Storage") {
					hint = "kalıcı tercih için savePref (/api/prefs, config.json) kullanın"
				}
				t.Errorf("%s:%d: yasak API %q — %s", p, i+1, m, hint)
			}
			if strings.HasSuffix(p, ".html") && (strings.Contains(line, "style=") || strings.Contains(line, "onclick=")) {
				t.Errorf("%s:%d: satır içi stil/olay işleyici yasak (CSP)", p, i+1)
			}
		}
	}
	impure := regexp.MustCompile(`(?m)^import |\bdocument\.|\bwindow\.|\blocalStorage\b|\bfetch\(`)
	for _, p := range pureJS {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if m := impure.FindString(string(b)); m != "" {
			t.Errorf("%s saf kalmalı (içe aktarma ve DOM yok), bulunan: %q", p, m)
		}
	}
	// Ham renk yalnız :root jeton bloklarında; bileşenler var(--…) kullanır.
	hex := regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b|rgba?\(`)
	for _, p := range repoFiles(t, ".css") {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		inRoot := 0
		for i, line := range strings.Split(string(b), "\n") {
			if strings.Contains(line, ":root") {
				inRoot = 1
			}
			if inRoot == 0 && hex.MatchString(line) {
				t.Errorf("%s:%d: ham renk — :root'ta jeton tanımlayıp var(--…) kullanın", p, i+1)
			}
			if inRoot > 0 && strings.Contains(line, "}") && !strings.Contains(line, "{") {
				inRoot = 0
			}
		}
	}
}

// providerSecret: gerçek sağlayıcı biçiminde anahtarlar (Stripe, GitHub, AWS, Slack). Testlerde bile kullanılmaz:
// GitHub'ın gizli bilgi taraması push'u reddeder. Sahte değerler "demo_…" gibi biçimsiz öneklerle yazılır.
var providerSecret = regexp.MustCompile(`\b(sk|rk|pk)_(live|test)_[A-Za-z0-9]{16,}|\bgh[pousr]_[A-Za-z0-9]{30,}|\bAKIA[0-9A-Z]{16}\b|\bxox[abposr]-[A-Za-z0-9-]{10,}`)

func TestNoProviderShapedSecrets(t *testing.T) {
	for _, p := range repoFiles(t, ".go", ".js", ".mjs", ".md", ".sh", ".swift", ".json", ".yml", ".html", ".css") {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(b), "\n") {
			if m := providerSecret.FindString(line); m != "" {
				t.Errorf("%s:%d: sağlayıcı biçiminde anahtar %q — sahte değerler için biçimsiz önek kullanın (ör. demo_)", p, i+1, m)
			}
		}
	}
}
