#!/usr/bin/env bash
# Sürüm yayını: denetimler → derleme → (onay) → etiket → GitHub Release.
#
# Kullanım:
#   scripts/release.sh --dry-run          denetler ve dist/release/<sürüm>/ altına derler; hiçbir şey yayınlamaz
#   scripts/release.sh                    aynısı, sonra onay sorar (y/N), etiketi iter ve Release'i açar
#   --yes          onayı atlar
#   --no-ci-check  CI denetimini atlar (ör. GitHub'da macOS runner kapasitesi yüzünden iş iptal edildiyse)
#
# Önce: VERSION'ı artırın, CHANGELOG.md'de [Unreleased] içeriğini "## [X.Y.Z] - GG-AA-YYYY" başlığına taşıyın,
# commit'leyip main'e itin ve CI'ın yeşil olmasını bekleyin.
set -euo pipefail

die() { echo "HATA: $*" >&2; exit 1; }
step() { echo "▸ $*"; }

DRY=0; YES=0; CI_CHECK=1
for a in "$@"; do
    case "$a" in
        --dry-run) DRY=1 ;;
        --yes) YES=1 ;;
        --no-ci-check) CI_CHECK=0 ;;
        *) die "bilinmeyen seçenek: $a" ;;
    esac
done

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
for c in git gh go ditto shasum; do command -v "$c" >/dev/null || die "$c yok"; done

VER="$(tr -d '[:space:]' < VERSION)"
[[ "$VER" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "VERSION geçersiz: '$VER'"
TAG="v$VER"
REPO="$(gh repo view --json nameWithOwner -q .nameWithOwner)" || die "gh: depo okunamadı (oturum açık mı?)"

# --- denetimler ---
step "denetimler ($REPO $TAG)"
[ "$(git branch --show-current)" = "main" ] || die "main dalında değilsiniz"
[ -z "$(git status --porcelain)" ] || die "çalışma ağacı temiz değil (commit'lenmemiş değişiklik var)"
git fetch -q origin main --tags
HEAD="$(git rev-parse HEAD)"
[ "$HEAD" = "$(git rev-parse origin/main)" ] || die "HEAD origin/main ile aynı değil (önce push/pull)"
grep -qE "^## \[$VER\] - [0-9]{2}-[0-9]{2}-[0-9]{4}$" CHANGELOG.md || die "CHANGELOG.md'de '## [$VER] - GG-AA-YYYY' başlığı yok"
if git rev-parse -q --verify "refs/tags/$TAG" >/dev/null; then
    [ "$(git rev-list -n1 "$TAG")" = "$HEAD" ] || die "$TAG etiketi başka bir commit'i gösteriyor"
    TAG_EXISTS=1
else
    TAG_EXISTS=0
fi
if gh release view "$TAG" -R "$REPO" >/dev/null 2>&1; then die "$TAG Release'i zaten var"; fi
if [ "$CI_CHECK" = 1 ]; then
    CI="$(gh run list -R "$REPO" --workflow ci.yml --commit "$HEAD" --json conclusion,status -q '.[0] | "\(.status) \(.conclusion)"' 2>/dev/null || true)"
    [ "$CI" = "completed success" ] || die "bu commit için CI yeşil değil ('${CI:-koşu yok}'); bekleyin ya da --no-ci-check"
fi
SHORT="${HEAD:0:7}"
if [ "$CI_CHECK" = 1 ]; then CI_NOTE="CI yeşil"; else CI_NOTE="CI denetlenmedi (--no-ci-check)"; fi
echo "  sürüm $VER, commit $SHORT, $CI_NOTE"

# --- derleme ---
OUT="$ROOT/dist/release/$VER"
rm -rf "$OUT"
mkdir -p "$OUT"
step "Evidence.app"
"$ROOT/scripts/build-app.sh" >/dev/null 2>&1 || die "build-app.sh başarısız"
ditto -c -k --keepParent "$ROOT/dist/build.noindex/Evidence.app" "$OUT/Evidence-$VER-macos.zip"

step "CLI ikilileri (CGO'suz)"
for target in darwin/arm64 linux/amd64 linux/arm64; do
    os="${target%/*}"; arch="${target#*/}"
    CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -o "$OUT/evidence-$VER-$os-$arch" ./cmd/evidence
done
WANT="evidence $VER ($SHORT)"
if [ "$(uname -s)/$(uname -m)" = "Darwin/arm64" ]; then
    GOT="$("$OUT/evidence-$VER-darwin-arm64" version)"
    [ "$GOT" = "$WANT" ] || die "sürüm çıktısı '$GOT', beklenen '$WANT'"
    GOT="$("$ROOT/dist/build.noindex/Evidence.app/Contents/MacOS/Evidence" version)"
    [ "$GOT" = "$WANT" ] || die "uygulama sürüm çıktısı '$GOT', beklenen '$WANT'"
fi
(cd "$OUT" && shasum -a 256 Evidence-* evidence-* > SHA256SUMS)

# Release notu: CHANGELOG'daki sürüm bölümü + kurulum notu
NOTES="$OUT/NOTES.md"
awk -v v="$VER" '
    $0 ~ "^## \\[" v "\\]" { on = 1; next }
    on && /^## \[/ { exit }
    on { print }
' CHANGELOG.md > "$NOTES"
cat >> "$NOTES" <<'EOF'

---
**Kurulum (macOS, Apple Silicon):** `Evidence-*-macos.zip`'i açıp `Evidence.app`'i Uygulamalar'a taşıyın. Uygulama Apple
Developer ID ile değil, kendinden imzalı sertifikayla imzalıdır: ilk açılışta Finder'da sağ tık › **Aç** deyin.
**CLI:** `evidence-*-<os>-<mimari>` tek dosyadır; `SHA256SUMS` ile doğrulayın.
EOF
[ -s "$NOTES" ] || die "Release notu boş"

echo
echo "Yayınlanacaklar ($OUT):"
(cd "$OUT" && ls -1 Evidence-* evidence-* SHA256SUMS | sed 's/^/  /')
echo
echo "Release notu:"
sed 's/^/  │ /' "$NOTES"
echo

if [ "$DRY" = 1 ]; then
    echo "(kuru çalıştırma) hiçbir şey yayınlanmadı: etiket atılmadı, Release açılmadı."
    exit 0
fi
if [ "$YES" != 1 ]; then
    read -r -p "$TAG etiketlensin, itilsin ve Release açılsın mı? (y/N) " ans
    [ "$ans" = "y" ] || [ "$ans" = "Y" ] || die "vazgeçildi; hiçbir şey yayınlanmadı"
fi

# --- yayın ---
if [ "$TAG_EXISTS" = 0 ]; then
    step "etiket $TAG"
    git tag -a "$TAG" -m "evidence $VER"
fi
git push -q origin "$TAG"
step "GitHub Release"
(cd "$OUT" && gh release create "$TAG" -R "$REPO" --title "evidence $VER" --notes-file NOTES.md \
    Evidence-*-macos.zip evidence-* SHA256SUMS)

step "yüklenen dosyaları doğrula"
CHECK="$(mktemp -d)"
trap 'rm -rf "$CHECK"' EXIT
gh release download "$TAG" -R "$REPO" -D "$CHECK" -p 'SHA256SUMS' -p 'Evidence-*' -p 'evidence-*'
(cd "$CHECK" && shasum -a 256 -c SHA256SUMS >/dev/null) || die "indirilen dosyaların özeti tutmuyor"
echo "✅ $TAG yayınlandı: https://github.com/$REPO/releases/tag/$TAG"
