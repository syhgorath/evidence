// Package evidence: modül kökü. Sürüm tek kaynaktan, kökteki VERSION dosyasından gelir
// (ikiliye gömülür; ldflags gerekmez). Commit bilgisi Go'nun derlemeye gömdüğü VCS
// bilgisinden okunur. Sürüm artırma: VERSION + CHANGELOG.md, bkz. docs/architecture.md.
package evidence

import (
	_ "embed"
	"runtime/debug"
	"strings"
	"time"
)

//go:embed VERSION
var rawVersion string

// Version: anlamsal sürüm (X.Y.Z).
func Version() string { return strings.TrimSpace(rawVersion) }

// BuildInfo: sürüm ve derlendiği commit.
type BuildInfo struct {
	Version  string
	Revision string // kısa commit (7 karakter); git dışından derlenmişse boş
	Modified bool   // commit'lenmemiş değişikliklerle derlenmiş
	Time     time.Time
}

// Build: bu ikilinin sürümü ve commit bilgisi.
func Build() BuildInfo {
	var settings []debug.BuildSetting
	if bi, ok := debug.ReadBuildInfo(); ok {
		settings = bi.Settings
	}
	return buildFrom(Version(), settings)
}

func buildFrom(version string, settings []debug.BuildSetting) BuildInfo {
	b := BuildInfo{Version: version}
	for _, s := range settings {
		switch s.Key {
		case "vcs.revision":
			b.Revision = s.Value
			if len(b.Revision) > 7 {
				b.Revision = b.Revision[:7]
			}
		case "vcs.modified":
			b.Modified = s.Value == "true"
		case "vcs.time":
			b.Time, _ = time.Parse(time.RFC3339, s.Value)
		}
	}
	return b
}

// String: "0.2.0 (47ac120)", değişiklikliyse "0.2.0 (47ac120, commit'lenmemiş değişiklikli)",
// commit bilgisi yoksa "0.2.0".
func (b BuildInfo) String() string {
	if b.Revision == "" {
		return b.Version
	}
	if b.Modified {
		return b.Version + " (" + b.Revision + ", commit'lenmemiş değişiklikli)"
	}
	return b.Version + " (" + b.Revision + ")"
}
