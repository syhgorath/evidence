package store

import (
	"os"
	"regexp"
	"testing"
)

// Arayüzün olay türü adları (xraydata.js TL_KINDS) Go'dakilerle aynı: yeni tür bir yerde unutulmasın.
func TestTimelineKindsMatchJS(t *testing.T) {
	b, err := os.ReadFile("../web/assets/js/xraydata.js")
	if err != nil {
		t.Fatal(err)
	}
	obj := regexp.MustCompile(`export const TL_KINDS = \{([^}]*)\}`).FindSubmatch(b)
	if obj == nil {
		t.Fatal("TL_KINDS bulunamadı")
	}
	js := map[string]string{}
	for _, m := range regexp.MustCompile(`(\w+): '([^']*)'`).FindAllSubmatch(obj[1], -1) {
		js[string(m[1])] = string(m[2])
	}
	if len(js) != len(timelineKinds) {
		t.Errorf("JS %d tür, Go %d tür: %v", len(js), len(timelineKinds), js)
	}
	for k, v := range timelineKinds {
		if js[k] != v {
			t.Errorf("%s: JS %q, Go %q", k, js[k], v)
		}
	}
}
