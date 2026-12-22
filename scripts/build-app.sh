#!/usr/bin/env bash
# Evidence.app üretir (gömülü pencereli derleme, ad-hoc imza).
# Kullanım: scripts/build-app.sh [--install]   (--install: ~/Applications'a kopyalar)
# Not: ekran kaydı izni uygulamanın imzasına bağlıdır; ad-hoc imzalı her yeni derlemeden sonra
# macOS izni yeniden isteyebilir (Sistem Ayarları › Gizlilik ve Güvenlik › Ekran ve Sistem Ses Kaydı).
set -euo pipefail

die() { echo "HATA: $*" >&2; exit 1; }
[ "$(uname -s)" = "Darwin" ] || die "yalnız macOS"
for c in go codesign plutil; do command -v "$c" >/dev/null || die "$c yok"; done

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
VER="$(sed -n 's/^var version = "\(.*\)"/\1/p' "$ROOT/cmd/evidence/main.go")"
[ -n "$VER" ] || die "sürüm okunamadı"
SHORT="${VER%%-*}"
OUT="$ROOT/dist"
APP="$OUT/Evidence.app"

rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
(cd "$ROOT" && CGO_ENABLED=1 go build -tags webview -trimpath -o "$APP/Contents/MacOS/Evidence" ./cmd/evidence)

cat > "$APP/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>CFBundleDevelopmentRegion</key><string>tr</string>
    <key>CFBundleExecutable</key><string>Evidence</string>
    <key>CFBundleIdentifier</key><string>io.github.syhgorath.evidence</string>
    <key>CFBundleInfoDictionaryVersion</key><string>6.0</string>
    <key>CFBundleName</key><string>Evidence</string>
    <key>CFBundleDisplayName</key><string>Evidence</string>
    <key>CFBundlePackageType</key><string>APPL</string>
    <key>CFBundleShortVersionString</key><string>$SHORT</string>
    <key>CFBundleVersion</key><string>$SHORT</string>
    <key>LSMinimumSystemVersion</key><string>27.0</string>
    <key>LSApplicationCategoryType</key><string>public.app-category.developer-tools</string>
    <key>NSHighResolutionCapable</key><true/>
</dict>
</plist>
PLIST
plutil -lint "$APP/Contents/Info.plist" >/dev/null || die "Info.plist geçersiz"
codesign --force --deep -s - "$APP" >/dev/null 2>&1 || die "ad-hoc imza atılamadı"
codesign --verify --deep --strict "$APP" || die "imza doğrulanamadı"
echo "✅ $APP ($VER)"

if [ "${1:-}" = "--install" ]; then
    mkdir -p "$HOME/Applications"
    rm -rf "$HOME/Applications/Evidence.app"
    cp -R "$APP" "$HOME/Applications/"
    echo "✅ $HOME/Applications/Evidence.app"
fi
