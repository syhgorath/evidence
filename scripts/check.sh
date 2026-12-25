#!/usr/bin/env bash
# Yerel CI: .github/workflows/ci.yml'deki denetimlerin aynısını bu makinede çalıştırır.
# macOS'ta ayrıca pencereli derlemeyi (CGO + -tags webview: WKWebView, Carbon, Cocoa) denetler —
# GitHub'daki macOS işinin asıl kontrol ettiği şey budur.
#
# Kullanım: scripts/check.sh            (hepsi; ilk hatada durur)
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

step() { printf '▸ %s\n' "$*"; }
die() { echo "HATA: $*" >&2; exit 1; }

step "gofmt"
out="$(gofmt -l .)"
[ -z "$out" ] || die "biçimlenmemiş dosyalar:
$out"

step "go vet"
go vet ./...

step "testler (-race)"
go test -race -count=1 ./... >"$TMP/test.log" 2>&1 || { cat "$TMP/test.log"; die "testler başarısız"; }
grep -E '^(ok|FAIL|---)' "$TMP/test.log" | sed 's/^/  /'

step "derleme (tek ikili, CGO'suz)"
CGO_ENABLED=0 go build -trimpath -o "$TMP/evidence" ./cmd/evidence
"$TMP/evidence" version | sed 's/^/  /'
for target in linux/amd64 linux/arm64; do
    CGO_ENABLED=0 GOOS="${target%/*}" GOARCH="${target#*/}" go build -trimpath -o /dev/null ./cmd/evidence
done
echo "  linux/amd64, linux/arm64 derlendi"

if [ "$(uname -s)" = "Darwin" ]; then
    step "pencere derlemesi (macOS, -tags webview)"
    go mod verify >/dev/null
    # webview_go'nun kendi başlığındaki derleyici uyarıları gürültüdür; yalnız hata durumunda gösterilir
    CGO_ENABLED=1 go vet -tags webview ./cmd/evidence 2>"$TMP/wv.log" || { cat "$TMP/wv.log"; die "webview vet"; }
    CGO_ENABLED=1 go build -trimpath -tags webview -o "$TMP/evidence-window" ./cmd/evidence 2>"$TMP/wv.log" \
        || { cat "$TMP/wv.log"; die "webview derlemesi"; }
    "$TMP/evidence-window" version | sed 's/^/  /'
    # yerel parçaların testleri (gerçek süreçlerle: izleme modunun süreç gözlemcisi)
    CGO_ENABLED=1 go test -count=1 -tags webview ./cmd/evidence >"$TMP/wvt.log" 2>&1 \
        || { cat "$TMP/wvt.log"; die "webview testleri"; }
    echo "  yerel testler geçti"
else
    echo "▸ pencere derlemesi atlandı (macOS değil)"
fi

step "gerileme mutantları (testdata/mutants.txt: her düzeltilmiş hata geri gelince testi düşmeli)"
EVIDENCE_MUTANTS=1 go test -count=1 -v -run '^TestRegressionMutants$' . >"$TMP/mut.log" 2>&1 || { cat "$TMP/mut.log"; die "mutant yaşadı ya da çalışmadı"; }
echo "  $(grep -c -- '--- PASS: TestRegressionMutants/' "$TMP/mut.log") yakalandı, $(grep -c -- '--- SKIP: TestRegressionMutants/' "$TMP/mut.log") atlandı"

step "arayüz: JS sözdizimi ve saf modül testleri (node --test)"
if command -v node >/dev/null; then
    for f in internal/web/assets/js/*.js; do node --check "$f"; done
    (cd internal/web && node --test jstest/*.test.mjs >"$TMP/node.log" 2>&1) || { cat "$TMP/node.log"; die "node testleri başarısız"; }
    grep -E '^ℹ (tests|pass|fail) ' "$TMP/node.log" | sed 's/^/  /'
else
    echo "  node yok; atlandı"
fi

step "betik sözdizimi"
for f in scripts/*.sh; do bash -n "$f"; done

echo "✅ yerel CI geçti"
