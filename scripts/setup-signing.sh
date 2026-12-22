#!/usr/bin/env bash
# Kalıcı yerel kod imzası: kendinden imzalı bir kod imzalama sertifikası üretip anahtar zincirine ekler (bir kez).
# Neden: ad-hoc imza her derlemede değişir; macOS ekran kaydı iznini imzaya bağladığı için izin her derlemede sıfırlanır.
# Aynı sertifikayla imzalanan derlemeler aynı "designated requirement"ı taşır, izin kalır.
#
# Kullanım: scripts/setup-signing.sh            (giriş anahtar zinciri)
#   EVIDENCE_SIGN_KEYCHAIN=<yol>                 başka anahtar zinciri (testler için)
#   EVIDENCE_SIGN_IDENTITY=<ad>                  sertifika adı (varsayılan: Evidence Local Signing)
#
# Güvenlik: sertifika yalnız kod imzalama içindir (CA değildir, başka sertifika imzalayamaz), sistem güven
# ayarlarına eklenmez. Özel anahtar yalnız anahtar zincirinde durur; geçici dosyalar silinir.
# İlk imzalamada macOS "codesign anahtara erişmek istiyor" diye sorabilir: "Her Zaman İzin Ver" deyin.
set -euo pipefail

die() { echo "HATA: $*" >&2; exit 1; }
[ "$(uname -s)" = "Darwin" ] || die "yalnız macOS"
NAME="${EVIDENCE_SIGN_IDENTITY:-Evidence Local Signing}"
KC="${EVIDENCE_SIGN_KEYCHAIN:-$HOME/Library/Keychains/login.keychain-db}"
OPENSSL=/usr/bin/openssl # macOS'un LibreSSL'i: PKCS#12 çıktısını security import okuyabilir
for c in security codesign "$OPENSSL"; do command -v "$c" >/dev/null || die "$c yok"; done

if security find-certificate -c "$NAME" "$KC" >/dev/null 2>&1; then
    echo "✅ '$NAME' zaten var ($KC)"
    exit 0
fi

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
cat > "$TMP/cfg" <<CFG
[req]
distinguished_name = dn
x509_extensions = ext
prompt = no
[dn]
CN = $NAME
[ext]
basicConstraints = critical, CA:false
keyUsage = critical, digitalSignature
extendedKeyUsage = critical, codeSigning
subjectKeyIdentifier = hash
CFG
"$OPENSSL" req -x509 -newkey rsa:2048 -nodes -sha256 -days 3650 \
    -keyout "$TMP/key.pem" -out "$TMP/cert.pem" -config "$TMP/cfg" 2>/dev/null || die "sertifika üretilemedi"
PASS="$("$OPENSSL" rand -hex 16)"
"$OPENSSL" pkcs12 -export -inkey "$TMP/key.pem" -in "$TMP/cert.pem" -name "$NAME" \
    -out "$TMP/id.p12" -passout "pass:$PASS" 2>/dev/null || die "PKCS#12 üretilemedi"
security import "$TMP/id.p12" -k "$KC" -P "$PASS" -T /usr/bin/codesign >/dev/null || die "anahtar zincirine eklenemedi"
echo "✅ '$NAME' eklendi ($KC)"
echo "   Sıradaki: scripts/build-app.sh --install"
