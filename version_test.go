package evidence

import (
	"os"
	"regexp"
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
