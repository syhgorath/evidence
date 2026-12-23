package evidence

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// CI (Linux runner'ın Node'u) ile yerel Node aynı sürüm değil. `node --test <klasör>` Node 26'da klasördeki testleri
// koşar, Node 24'te ise klasörü tek modül sanıp "Cannot find module" ile düşer: yerel CI yeşilken GitHub CI kırmızı
// kalır. Bu yüzden node testleri dosya adlarıyla (kabuk joker karakteriyle) verilir; her sürümde aynı çalışır.
func TestNodeTestArgsAreFiles(t *testing.T) {
	call := regexp.MustCompile(`node --test((?:[ \t]+[^\s;&|)>]+)+)`)
	for _, p := range []string{".github/workflows/ci.yml", "scripts/check.sh"} {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		found := call.FindAllStringSubmatch(string(b), -1)
		if len(found) == 0 {
			t.Errorf("%s: node --test çağrısı bulunamadı (kural güncellenmeli mi?)", p)
		}
		for _, m := range found {
			for _, arg := range strings.Fields(m[1]) {
				if !strings.HasPrefix(arg, "-") && !strings.HasSuffix(arg, ".test.mjs") {
					t.Errorf("%s: `node --test %s`: test dosyalarını adla verin (ör. jstest/*.test.mjs); klasör Node 24'te modül sanılır", p, arg)
				}
			}
		}
	}
}
