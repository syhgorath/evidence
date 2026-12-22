package evidence

import (
	"os"
	"regexp"
	"runtime/debug"
	"strings"
	"testing"
)

// TestVersionConsistency: VERSION geçerli semver olmalı ve CHANGELOG'da başlığı bulunmalı;
// böylece sürüm artırılıp değişiklik notu unutulamaz.
func TestVersionConsistency(t *testing.T) {
	v := Version()
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(v) {
		t.Fatalf("VERSION geçersiz: %q", v)
	}
	cl, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	s := string(cl)
	if !strings.Contains(s, "## [Unreleased]") {
		t.Error("CHANGELOG.md'de ## [Unreleased] bölümü olmalı")
	}
	if !regexp.MustCompile(`(?m)^## \[` + regexp.QuoteMeta(v) + `\] - \d{2}-\d{2}-\d{4}$`).MatchString(s) {
		t.Errorf("CHANGELOG.md'de '## [%s] - GG-AA-YYYY' başlığı yok", v)
	}
}

func TestBuildString(t *testing.T) {
	set := func(kv ...string) []debug.BuildSetting {
		var out []debug.BuildSetting
		for i := 0; i < len(kv); i += 2 {
			out = append(out, debug.BuildSetting{Key: kv[i], Value: kv[i+1]})
		}
		return out
	}
	cases := []struct {
		settings []debug.BuildSetting
		want     string
	}{
		{nil, "1.2.3"},
		{set("vcs.revision", "47ac120d4e5f", "vcs.modified", "false"), "1.2.3 (47ac120)"},
		{set("vcs.revision", "47ac120d4e5f", "vcs.modified", "true"), "1.2.3 (47ac120, commit'lenmemiş değişiklikli)"},
		{set("vcs.revision", "abc"), "1.2.3 (abc)"},
	}
	for _, c := range cases {
		if got := buildFrom("1.2.3", c.settings).String(); got != c.want {
			t.Errorf("%v: %q, beklenen %q", c.settings, got, c.want)
		}
	}
	b := buildFrom("1.2.3", set("vcs.time", "2026-12-22T18:06:47Z"))
	if b.Time.IsZero() {
		t.Error("vcs.time okunmalı")
	}
}
