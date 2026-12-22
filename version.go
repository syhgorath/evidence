// Package evidence: modül kökü. Sürüm tek kaynaktan, kökteki VERSION dosyasından gelir
// (ikiliye gömülür; ldflags gerekmez). Sürüm artırma: VERSION + CHANGELOG.md, bkz. docs/architecture.md.
package evidence

import (
	_ "embed"
	"strings"
)

//go:embed VERSION
var rawVersion string

// Version: anlamsal sürüm (X.Y.Z).
func Version() string { return strings.TrimSpace(rawVersion) }
