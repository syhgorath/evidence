# Değişiklik günlüğü

Biçim [Keep a Changelog](https://keepachangelog.com/tr-TR/1.1.0/), sürümleme [SemVer](https://semver.org/lang/tr/).
Sürüm artırma: `VERSION` + bu dosyada `[Unreleased]` içeriğini `## [X.Y.Z] - GG-AA-YYYY` başlığına taşıma (test denetler).

## [Unreleased]

## [0.2.0] - 22-12-2026

### Eklendi
- **Global kısayol** (varsayılan ⌃⌥E): uygulama arka plandayken bölge seçimi → pencere öne gelir, yeni bulgu formu görselle açılır. Ayar: `EVIDENCE_HOTKEY` ya da depo kökündeki `config.json` (`{"hotkey": "cmd+shift+e"}`), `off` kapatır. Kenar çubuğunda kısayol ve sürüm gösterilir; kısayol kaydedilemezse nedeni yazar.
- **Kalıcı imza:** `scripts/setup-signing.sh` kendinden imzalı kod imzalama sertifikası üretir; `build-app.sh` varsa onunla imzalar, ekran kaydı izni derlemeler arasında kalır.
- Sürüm tek kaynaktan: kökteki `VERSION` ikiliye gömülür; `CHANGELOG` başlığı testle denetlenir.
- Depo biçim sürümü (`store.json`): daha yeni biçimli depo eski sürümle açılmaz.
- `docs/architecture.md`: bileşenler, veri, durum makinesi, sürümleme ve güvenlik.
- `evidence version` ve arayüzdeki sürüm satırı derlendiği commit'i de gösterir (`0.2.0 (47ac120)`; commit'lenmemiş değişiklikle derlenmişse belirtir).
- `scripts/release.sh`: denetimler (main, temiz ağaç, origin ile eşit, CHANGELOG başlığı, CI yeşil) → `Evidence.app` zip + CGO'suz CLI ikilileri + `SHA256SUMS` → onay → etiket → GitHub Release → yüklenenleri doğrulama; `--dry-run` hiçbir şey yayınlamaz, `--local-ci` GitHub CI yerine yerel CI'ı çalıştırır.
- `scripts/check.sh`: CI denetimlerinin aynısını yerelde çalıştırır, macOS'ta pencereli derlemeyi de denetler.

### Değişti
- CI ikiye ayrıldı: **linux** işi her push ve PR'da asıl kapıdır (JS ve betik sözdizimi denetimi eklendi); **macos** işi yalnız `main`'e push'ta ve bilgi amaçlıdır (GitHub'ın macOS arm64 kapasitesi yetersiz kaldığında iş başlamadan iptal oluyordu).
- Uygulama simgesi (`assets/icon.png`, `scripts/make-icon.swift` ile CoreGraphics'te çizilir); `.app` paketinde ve arayüzde.

- **Menü çubuğu simgesi:** "Bulgu yakala", "Evidence'ı aç", onay bekleyen/aktif sayıları ve "Çık"; onay bekleyen varsa sayısı simgenin yanında. Pencereyi kapatmak (kırmızı düğme, ⌘W) artık uygulamadan çıkmaz: pencere gizlenir, Dock simgesi kalkar, kısayol çalışmaya devam eder. Çıkış: ⌘Q ya da menüden "Çık".
- **İzin rehberi:** ekran kaydı izni uygulamanın kendisinden denetlenir (`CGPreflightScreenCaptureAccess`) ve istenir (`CGRequestScreenCaptureAccess`). İzin yoksa kenar çubuğunda "Ayarları aç" / "Yeniden başlat" kartı çıkar; kısayol ve "Ekrandan seç" seçimi başlatmadan bu karta yönlendirir. Pencere her öne geldiğinde durum yeniden denetlenir.

- **Düzenleme:** başlık, açıklama, beklenen, adımlar ve bağlam ayrıntı panelinden düzenlenir (⌘↵ kaydeder, Esc vazgeçer); görsel eklenir (dosya, pano, ekrandan, ⌘V), kaldırılır ya da düzenlenir. Her değişiklik geçmişe yazılır. Görseller hiç yinelenmeyen adlar alır.
- **Silme ve Çöp:** "Sil" bulguyu çöpe taşır (AI artık görmez); Çöp görünümünden geri alınır ya da onayla kalıcı silinir, "Çöpü boşalt". Silinen numara yeni bulguya verilmez (`.next` sayacı).
- **Arama (⌘F):** başlık, metin, bağlam ve notlarda; Türkçe büyük/küçük harf ve ı/i, İ/i duyarsız, `#12` numarayla eşleşir. MCP `evidence_list` aracına `query` parametresi.
- **Görsel düzenleyici:** **Gizle** (düz renkle tamamen kapatır; token/parola için güvenli olan), **Pikselleştir** (görünümü korur, gizli metin için güvenli değildir) ve **Kutu** (kırmızı vurgu); geri al. Yeni bulguda kaydetmeden önce de kullanılır, böylece gizli bilgi diske hiç yazılmaz. Uygulanınca orijinal dosya silinir.

### Düzeltildi
- `hidden` özniteliği `display` kuralı olan öğelerde (ör. süzgeç düğmeleri) çalışmıyordu.
- `build-app.sh` çıktısı `dist/build.noindex/`'e taşındı ve Launch Services kaydı silinir: derleme kopyası artık kurulu uygulamanın yanında ikinci bir "Evidence" olarak görünmüyor.

## [0.1.0] - 22-12-2026

### Eklendi
- Dosya tabanlı bulgu deposu (bulgu başına klasör, atomik yazma, proje kilidi).
- stdio MCP sunucusu: `evidence_list`, `evidence_get` (görsellerle), `evidence_start`, `evidence_fixed`, `evidence_comment`, `evidence_add`; `bulgulara-bak` prompt'u. AI bulguyu kapatamaz.
- CLI: `init`, `add` (`-snap`, `-clip`, `-i`), `list`, `show`, `verify`, `reopen`, `wontfix`, `note`, `projects`, `ui`, `mcp`, `mcp-config`.
- Masaüstü arayüzü: tokenlı yerel API, gömülü pencere (`-tags webview`), `Evidence.app` betiği.
