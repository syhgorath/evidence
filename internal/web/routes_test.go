package web

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestEveryAPIRouteRequiresSession: kaynak koddaki her "/api/" kaydı oturumsuz istekte 401 dönmeli.
// Yeni bir uç auth sarmalayıcısı olmadan eklenirse bu test düşer.
func TestEveryAPIRouteRequiresSession(t *testing.T) {
	e := setup(t)
	re := regexp.MustCompile(`mux\.Handle(?:Func)?\("(GET|POST) (/api/[^"]*)"`)
	files, _ := filepath.Glob("*.go")
	seen := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			seen++
			req, _ := http.NewRequest(m[1], e.base+m[2], strings.NewReader("{}"))
			r, err := http.DefaultClient.Do(req) // çerezsiz istemci
			if err != nil {
				t.Fatal(err)
			}
			r.Body.Close()
			if r.StatusCode != http.StatusUnauthorized {
				t.Errorf("%s %s oturumsuz %d döndü (401 olmalı) — auth sarmalayıcısını unutmayın", m[1], m[2], r.StatusCode)
			}
		}
	}
	if seen < 20 {
		t.Fatalf("yalnız %d uç bulundu; kayıt biçimi değiştiyse testi güncelleyin", seen)
	}
}
