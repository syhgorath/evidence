#!/usr/bin/env bash
# Evidence.app üretir (gömülü pencereli derleme, ad-hoc imza).
# Kullanım: scripts/build-app.sh [--install [--no-restart]]
#   --install: ~/Applications'a kopyalar; Evidence açıksa önce düzgünce kapatır, sonra yeni sürümü açar
#   (--no-restart ile kapatıp açmaz; o zaman yeni sürüm bir sonraki açılışta devreye girer).
#   Not: AI istemcilerinin başlattığı "evidence mcp" süreçleri eski sürümle sürer; Ayarlar › AI bağlantıları
#   bunları gösterir (Claude Code'da /mcp ile yeniden bağlanın).
# İmza: "Evidence Local Signing" sertifikası varsa onunla (bkz. scripts/setup-signing.sh) imzalanır; ekran kaydı
# izni derlemeler arasında kalır. Yoksa ad-hoc imzalanır ve macOS izni her yeni derlemede yeniden isteyebilir.
#   EVIDENCE_SIGN_IDENTITY=<ad>   EVIDENCE_SIGN_KEYCHAIN=<yol>
set -euo pipefail

die() { echo "HATA: $*" >&2; exit 1; }
[ "$(uname -s)" = "Darwin" ] || die "yalnız macOS"
for c in go codesign plutil sips iconutil; do command -v "$c" >/dev/null || die "$c yok"; done

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
VER="$(tr -d '[:space:]' < "$ROOT/VERSION")"
[[ "$VER" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "VERSION geçersiz: '$VER'"
SHORT="$VER"
# Çıktı ".noindex" klasöründe: Spotlight atlar, böylece derleme kopyası kurulu uygulamanın yanında
# ikinci bir "Evidence" olarak (ör. Sistem Ayarları'nın uygulama seçicisinde) görünmez.
OUT="$ROOT/dist/build.noindex"
APP="$OUT/Evidence.app"
LSREGISTER=/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister
unregister() { [ -x "$LSREGISTER" ] && "$LSREGISTER" -u "$1" >/dev/null 2>&1 || true; }

# eski konum (0.1.0 öncesi betik): kaydı silinir, kaldırılır
if [ -d "$ROOT/dist/Evidence.app" ]; then
    unregister "$ROOT/dist/Evidence.app"
    rm -rf "$ROOT/dist/Evidence.app"
fi

rm -rf "$APP"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
(cd "$ROOT" && CGO_ENABLED=1 go build -tags webview -trimpath -o "$APP/Contents/MacOS/Evidence" ./cmd/evidence)

# Simge: assets/icon.png (1024 px; yeniden üretmek için: swift scripts/make-icon.swift assets/icon.png)
ICON_SRC="$ROOT/assets/icon.png"
[ -f "$ICON_SRC" ] || die "simge yok: $ICON_SRC"
ICONSET="$(mktemp -d)/AppIcon.iconset"
mkdir -p "$ICONSET"
for s in 16 32 128 256 512; do
    sips -z "$s" "$s" "$ICON_SRC" --out "$ICONSET/icon_${s}x${s}.png" >/dev/null
    sips -z $((s * 2)) $((s * 2)) "$ICON_SRC" --out "$ICONSET/icon_${s}x${s}@2x.png" >/dev/null
done
iconutil -c icns "$ICONSET" -o "$APP/Contents/Resources/AppIcon.icns" || die "simge üretilemedi"
rm -rf "$(dirname "$ICONSET")"

cat > "$APP/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>CFBundleDevelopmentRegion</key><string>tr</string>
    <key>CFBundleExecutable</key><string>Evidence</string>
    <key>CFBundleIconFile</key><string>AppIcon</string>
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
IDENT="${EVIDENCE_SIGN_IDENTITY:-Evidence Local Signing}"
KCARGS=()
[ -n "${EVIDENCE_SIGN_KEYCHAIN:-}" ] && KCARGS=(--keychain "$EVIDENCE_SIGN_KEYCHAIN")
if security find-certificate -c "$IDENT" ${EVIDENCE_SIGN_KEYCHAIN:+"$EVIDENCE_SIGN_KEYCHAIN"} >/dev/null 2>&1; then
    codesign --force --deep ${KCARGS[@]+"${KCARGS[@]}"} -s "$IDENT" "$APP" >/dev/null 2>&1 \
        || die "'$IDENT' ile imzalanamadı (anahtar zinciri kilitli ya da erişim reddedildi?)"
    SIGNED="kalıcı imza: $IDENT"
else
    codesign --force --deep -s - "$APP" >/dev/null 2>&1 || die "ad-hoc imza atılamadı"
    SIGNED="ad-hoc imza (ekran kaydı izni her derlemede sıfırlanabilir; kalıcı imza için scripts/setup-signing.sh)"
fi
codesign --verify --deep --strict "$APP" || die "imza doğrulanamadı"
echo "✅ $APP ($VER, $SIGNED)"
codesign -d -r- "$APP" 2>&1 | sed -n 's/^designated => /   kimlik: /p'
unregister "$APP" # derleme kopyası Launch Services'te uygulama olarak kalmasın

if [ "${1:-}" = "--install" ]; then
    DEST="$HOME/Applications/Evidence.app"
    BUNDLE_ID="io.github.syhgorath.evidence"
    WAS_RUNNING=0
    # Yalnız pencereli uygulama sayılır (argümansız çalışır: open, oturum açılışı). Aynı ikili AI oturumlarında
    # "Evidence mcp -repo …" olarak da çalışır; onlar uygulama değildir, kapatılmaz (eski ikiliyle sürer).
    app_running() { pgrep -xf "$DEST/Contents/MacOS/Evidence" >/dev/null 2>&1; }
    if app_running; then
        WAS_RUNNING=1
        if [ "${2:-}" != "--no-restart" ]; then
            echo "▸ açık Evidence kapatılıyor"
            osascript -e "tell application id \"$BUNDLE_ID\" to quit" >/dev/null 2>&1 || true
            for _ in $(seq 1 50); do
                app_running || break
                sleep 0.1
            done
            app_running && die "Evidence kapanmadı; menü çubuğundan Çık deyip yeniden deneyin"
        fi
    fi
    mkdir -p "$HOME/Applications"
    rm -rf "$DEST"
    cp -R "$APP" "$HOME/Applications/"
    echo "✅ $DEST"
    if [ "$WAS_RUNNING" = 1 ] && [ "${2:-}" != "--no-restart" ]; then
        open "$DEST"
        echo "✅ yeni sürüm açıldı"
    elif [ "$WAS_RUNNING" = 1 ]; then
        echo "  (açık Evidence eski sürümle sürüyor; çıkıp yeniden açınca yeni sürüm devreye girer)"
    fi
    MCP=$(pgrep -f "^$DEST/Contents/MacOS/Evidence mcp" | wc -l | tr -d ' ')
    if [ "$MCP" -gt 0 ]; then
        echo "  ($MCP AI bağlantısı eski sürümle sürüyor; Claude Code'da /mcp ile yeniden bağlanın)"
    fi
fi
