# Mimari

```
                ┌──────────────────────── evidence (tek ikili) ────────────────────────┐
  AI istemcisi  │  evidence mcp   ──┐                                                   │
  (Claude Code, │  (stdio MCP)      │                                                   │
   Cursor …) ◀──┤                   ├──▶ internal/store ──▶ ~/Library/Application Support/evidence
                │  evidence ui    ──┤     (dosya deposu)        store.json, config.json, projects/
  Kullanıcı  ◀──┤  (webview +       │                                                   │
                │   yerel API)    ──┘   internal/capture (screencapture, pano)          │
                │  evidence add/list/verify … (CLI)                                     │
                └───────────────────────────────────────────────────────────────────────┘
```

Tüm yüzler (CLI, MCP, arayüz) aynı depo paketini kullanır; aralarında süreç ya da ağ bağı yoktur.
Aynı anda çalışan birden çok süreç (ör. açık pencere + AI'ın MCP sunucusu) proje başına dosya kilidiyle sıraya girer.

## Paketler

| Paket | Görev |
|---|---|
| `evidence` (kök) | Sürüm (`VERSION` gömülü) |
| `cmd/evidence` | CLI, `ui` ve `mcp` giriş noktaları; pencere, menü ve global kısayol (`-tags webview`, cgo) |
| `internal/store` | Bulgu deposu, proje çözümleme (`.evidence.json`), biçim sürümü |
| `internal/mcp` | stdio JSON-RPC 2.0 MCP sunucusu (`server.go`, araç tanımları `tools.go`), görsel küçültme |
| `internal/export` | Markdown dışa aktarma, durum/öncelik adları |
| `internal/web` | Arayüzün yerel HTTP API'si (`server.go` + `handlers_*.go`) ve gömülü varlıklar (`assets/`: `index.html`, `app.css`, `js/` ES modülleri) |
| `internal/capture` | macOS bölge yakalama ve panodan görsel okuma |

Kod kuralları ve otomatik kalite kapısı: [standards.md](standards.md).

### Arayüz modülleri (`internal/web/assets/js/`)

`main` (olay bağlantıları) → `sidebar`, `list`, `detail`, `shots`, `newform`, `editor`, `system`, `refresh`,
`settings`, `project`; ortak durum ve yardımcılar `core`; saf hesaplar `search` (store.Match ile aynı kural), `pixel`,
`keys`, `xraydata`, `i18ndata` (DOM yok, Node testli).

Dil: arayüz Türkçe yazılır. İngilizce seçiliyse `i18n` açılışta sayfadaki metinleri ve sonradan eklenenleri
(MutationObserver) `phrases-en.js` tablosuyla çevirir; modüller metinlerini değiştirmez. Kullanıcı verisi gösteren
öğeler `translate="no"` taşır ve çevrilmez. Tercih `config.json`'da (`/api/lang`); hatırlanan seçimler (proje, süzgeçler) de orada (`/api/prefs`):
pencerenin adresi her açılışta başka porttadır, `localStorage` kalıcı değildir (kalite kapısı yasaklar).

## Veri

```
<kök>/store.json                     {"format": 1}
<kök>/config.json                    {"hotkey": "ctrl+alt+e", "lang": "tr", "ui": {"project": …, "filter": …}}   (isteğe bağlı)
<kök>/projects/<proje>/.lock
<kök>/projects/<proje>/.next                       sonraki bulgu numarası (silinen numara yeniden verilmez)
<kök>/projects/<proje>/project.json               {"repo": "/…"} bağlı klasör (isteğe bağlı)
<kök>/trash/<proje>/<no>/{finding.json, shot-N, .deleted}   çöp (geri alınabilir)
<kök>/projects/<proje>/<no>/finding.json
<kök>/projects/<proje>/<no>/shot-N.png|jpg
```

- Kök: `$EVIDENCE_HOME`, yoksa `~/Library/Application Support/evidence`.
- Yazmalar geçici dosya + `fsync` + `rename` ile atomik; bulgu numarası proje kilidi altında verilir.
- Görsel adları bulgu içinde hiç yinelenmez (`next_shot`): düzenlenen ya da silinen görselin adı yeni görsele verilmez, böylece önbellekteki eski (ör. gizlenmemiş) görsel gösterilmez. Görsel düzenlenince orijinal dosya silinir.
- Yeniden adlandırma proje ve çöp klasörlerini `rename` ile taşır, bulguların `project` alanını yeniler ve bağlı klasördeki `.evidence.json` eski adı gösteriyorsa yeni adı yazar (diğer alanlar ve dosya izni korunur). Dolu ada taşınmaz; birleştirme yok.
- Silme bulgu klasörünü `trash/` altına taşır (aynı dosya sisteminde `rename`); AI (MCP) çöpü görmez. Kalıcı silme yalnız çöpten.
- Dışarıdan gelen metin temizlenir (denetim karakterleri, uzunluk sınırları), görsel türü içerikten denetlenir (PNG/JPEG, ≤ 20 MiB, ≤ 10 adet).

### Durum makinesi

```
open ──▶ in_progress ──▶ fixed ──▶ verified
  ▲            │            │
  └────────────┴── reopen ──┘          wontfix (kullanıcı)
```

Kapanmış bulgu **arşivlenebilir** (`archived`): `Query("all")` arşivi göstermez, `Query("archived")` yalnız arşivi
gösterir; yeniden açılan bulgu arşivden kendiliğinden çıkar. Süzgeç kuralları tek yerde (`store.Query`); CLI, API ve
MCP bunu kullanır. Öncelik (`high` / boş=normal / `low`) ve etiketler isteğe bağlı alanlardır (biçim sürümü değişmedi).

AI (MCP) yalnız `in_progress` ve `fixed` yazabilir, kapalı (`verified`/`wontfix`) bulguyu değiştiremez, yalnız not ekler.
Kullanıcı her duruma geçebilir. Her geçiş `history`'ye kim (`user`/`ai`), ne zaman ve notla yazılır.

## Sürümleme

Üç ayrı sürüm vardır; birbirinden bağımsız artar:

| Ne | Nerede | Ne zaman artar |
|---|---|---|
| **Uygulama** (SemVer) | `VERSION` → `evidence.Version()` (ikiliye gömülü), `Info.plist`, `/api/info`, MCP `serverInfo` | Her yayında. `CHANGELOG.md`'de `## [X.Y.Z] - GG-AA-YYYY` başlığı zorunlu (`TestVersionConsistency`) |
| **Depo biçimi** | `store.Format`, `<kök>/store.json` | `finding.json` ya da klasör düzeni geriye uyumsuz değişince. Yeni sürüm eski biçimi taşır; eski sürüm yeni biçimi **açmaz** (`ErrNewerFormat`), veri bozulmaz |
| **MCP protokolü** | `internal/mcp` `supportedProtocols` | İstemcinin istediği desteklenen en yeni sürüm seçilir |

Uyumluluk kuralları:
- `finding.json`'a alan **eklemek** biçim artırmaz (bilinmeyen alanlar okunurken yok sayılır, `omitempty`).
- Alan silmek, adını ya da anlamını değiştirmek biçimi artırır ve `Open` içinde taşıma gerektirir.
- MCP araç adları ve zorunlu parametreleri kararlı API'dir; değişiklik yeni araç adıyla yapılır, eskisi bir sürüm boyunca kalır.

`evidence version` ve arayüz, Go'nun derlemeye gömdüğü VCS bilgisinden commit'i de gösterir: `0.2.0 (47ac120)`;
commit'lenmemiş değişiklikle derlenmişse bu da yazılır. Böylece açık uygulamanın ya da MCP ikilisinin hangi koddan
derlendiği tek bakışta görülür.

**CI:** GitHub'da `ci.yml` içindeki `linux` işi her push ve PR'da çalışan kapıdır. macOS pencereli derlemesi ayrı
`macos.yml` iş akışında haftada bir (pazartesi) ve elle (`gh workflow run macos.yml`) çalışır: macOS runner kapasitesi
yetersiz kaldığında iş başlamadan iptal oluyor ve iptal, her koşuyu kırmızı gösteriyordu. Aynı denetimlerin tamamı,
macOS pencere derlemesi dahil, her değişiklikte yerelde `scripts/check.sh` ile çalışır. Self-hosted runner kullanılmaz: repo public olduğu
için dışarıdan gelen bir PR geliştiricinin makinesinde kod çalıştırabilirdi.

Sürüm çıkarma: `VERSION`'ı artır, `CHANGELOG.md`'de `[Unreleased]` içeriğini yeni başlığa taşı, commit → `main`'e it →
GitHub CI (linux) yeşil ya da `--local-ci` → `scripts/release.sh --dry-run` (denetler ve derler, yayınlamaz) → `scripts/release.sh` (onay → `vX.Y.Z`
etiketi → GitHub Release: `Evidence-X.Y.Z-macos.zip`, CGO'suz CLI ikilileri, `SHA256SUMS`; yüklenenler indirilip doğrulanır).

## Güvenlik

- **Yerel API:** yalnız `127.0.0.1`, rastgele port. Açılış adresindeki tek kullanımlık jeton `HttpOnly`, `SameSite=Strict` oturum çerezine çevrilir. `Host` başlığı denetlenir (DNS rebinding), yazma isteklerinde `Origin` aynı köken olmalı. Sıkı CSP (`'self'`).
- **AI'a bağlama:** `evidence link` `internal/clientcfg` ile `.mcp.json` / `.cursor/mcp.json` / `.claude/settings.local.json`'a yalnız evidence girdisini yazar (diğerleri korunur). Komut, varsa kurulu `Evidence.app`'in ikilisidir (tek ikili). Her `evidence mcp` süreci `<kök>/run/mcp-<pid>.json` yazar, çıkışta ve sonlandırma sinyalinde siler; uygulama `GET /api/mcp` ile bağlantıları ve uygulamadan farklı sürümdekileri gösterir (yaşamayan sürecin kaydı okurken silinir).
- **MCP:** stdio; sunucu tek projeye bağlıdır (`-repo` / `.evidence.json`), başka projenin bulgularını göremez. Bulgu metni AI'a veri olarak sunulur; sunucu talimatı bunu açıkça söyler.
- **Görsel yolu:** yalnız bulgunun kendi listesindeki dosya adları okunur (yol dışına çıkılamaz).

## macOS bütünleşmesi

- **Pencere:** `webview_go` (WKWebView), yalnız `-tags webview` derlemesinde. Ana menü cgo ile kurulur (yoksa ⌘C/⌘V/⌘Q çalışmaz).
- **Global kısayol:** Carbon `RegisterEventHotKey` — erişilebilirlik izni gerektirmez. Basınca: `screencapture -i` (goroutine) → görsel sunucuda tek kullanımlık bekletilir → ana iş parçacığında uygulama öne gelir, `evidenceQuickCapture(id)` ile form görselle açılır. Esc ile iptalde hiçbir şey olmaz. Ayar: `EVIDENCE_HOTKEY` > `config.json` > `ctrl+alt+e`; `off` kapatır. Tuş kodları fiziksel (ANSI) konumdur.
- **Menü çubuğu ve yaşam döngüsü:** `NSStatusItem` (şablon simge, cgo). Pencerenin kapatma düğmesi ve ⌘W pencereyi gizler ve uygulamayı `accessory` etkinleştirme politikasına alır (Dock'ta görünmez); "Evidence'ı aç" ya da kısayol `regular`'a döndürüp öne getirir; uygulama açıkken Dock/`open` ile yeniden açmak da öyle (`reopen_darwin.go`). Çıkış yalnız ⌘Q / menüden "Çık". Sayılar 5 sn'de bir depodan hesaplanır, değiştiyse ana iş parçacığında güncellenir.
- **Hızlı kayıt:** kısayol ya da menü "Bulgu yakala" → (ana iş parçacığında) ön plandaki uygulama `NSWorkspace` ile ve pencerenin açık olup olmadığı okunur → `screencapture -i` → form `app=<uygulama>` bağlamı ve son projeyle açılır. Pencere gizliyken başladıysa form kapanınca `POST /api/window/hide` ile `[NSApp hide:]` çağrılır; odak önceki uygulamaya döner.
- **Ayarlar:** `GET /api/settings`, `POST /api/settings/hotkey` (ana iş parçacığında yeniden kayıt; başarısızsa eski kısayol geri; `config.json`'a yazılır), `POST /api/settings/login-item` (`SMAppService.mainAppService`, macOS 13+). Tarayıcı modunda salt okunur.
- **X-ray:** "Ekrandan seç" ve kısayol yerel seçim katmanını açar (`overlay_darwin.go`: her ekrana yarı saydam pencere; sürükleme = bölge, tıklama = pencere; Evidence pencereleri seçim sırasında ekrandan kaldırılır). Seçilen koordinatlarla `screencapture -R` görüntüyü, `xray_darwin.go` erişilebilirlik ağacını (bölgede 5×5 nokta, `AXUIElementCopyElementAtPosition`, 1 sn zaman aşımı; WebKit/Chrome'da `AXDOMIdentifier`, `AXDOMClassList`, `AXWebArea` → `AXURL`), `ocr_darwin.go` yazıları (Vision) okur. Sonuç `store.SanitizeXRay`'den geçer (sınırlar, parola alanı değeri atılır, gizli bilgi maskelenir) ve bekleyen yakalamayla arayüze gelir; kullanıcı önizlemede parçaları seçer. Erişilebilirlik izni yoksa öğeler atlanır.
- **İzleme ("MR", [izleme.md](izleme.md)):** ⌃⌥R / menü "İzle…" → seçicinin izleme modu (fare altındaki öğe uygulamanın kendi erişilebilirlik ağacından vurgulanır; tıklama = öğe, sürükleme = bölge). `watch_darwin.go` hedefin dışına tıklamaları geçiren silik çerçeve ve Durdur paneli koyar (ekran paylaşımına kapalı) ve küresel tıklamaları izler. `watch_flow.go` 300 ms'de bir örnek alır: öğe/pencere modunda `screencapture -l` ile pencerenin kendi görüntüsünden kesit (üstü örtülse de), bölge modunda ekran; öğeler yalnız hedef uygulamadan. Hazırken alınan son örnek "önce" karesidir; çerçeve içindeki ilk tıklamayla kayıt başlar. `internal/watch` imza farkıyla kare, öğe kimliğiyle durum farkı, OCR farkıyla yazı olayları üretir ve en çok 10 kare seçer. Sonuç bekleyen yakalama (çok kare + x-ray `timeline`) olarak forma gelir; arayüz çıkarılan karelere göre görsel numaralarını yeniden sıralar. Süreç gözlemcisi (`probe_*.go`) aynı döngüye kanalla bağlanır: izlenen uygulamanın (tarayıcıdaki yerel adreste o portu dinleyen sürecin) süreç ağacı (kqueue), TCP bağlantıları (`proc_pidfdinfo`) ve günlüğü (`log stream`); `internal/watch` bunları tıklamalara bağlar, arka planı özetler. Yerel parçalar gerçek süreçlerle `probe_darwin_test.go`'da sınanır (`-tags webview`). Seçimden sonraki akış `runWatch`'tadır (sonucu forma `out` ile verir); `watch_e2e_darwin_test.go` onu clang'la derlenen ayrı bir hedef uygulamada uçtan uca sürer (AppKit işleri test ikilisinin ana iş parçacığında, `appkit_darwin_test.go`). Seçim ekranındaki öğe seçimi (↑ kapsayıcı, ↓ geri, ⌥ ekle) `internal/watch/pick.go`'daki genel `Picker`'dadır; `pick_darwin.go` onu erişilebilirlik ağacına (`axTree`, `axgeom_darwin.go`) bağlar, seçim katmanı fare/tuş olaylarını oraya verir; hedef birden çok öğe taşıyabilir (`watchTarget.elems`), çerçeve hepsini kapsar. Takip: seçimde kimlik (`internal/watch/ident.go`), kaybolunca yeniden bulma (`watch_target.go` `refind`), durum (`internal/watch/state.go`; ekran `track_darwin.go`, GitHub `track_gh.go`: yalnız `gh pr view <PR adresi>`, Evidence'ın ağa çıktığı tek yer). Formu açan `showWindow` yalnız başlık çubuklu, panel olmayan pencereleri öne getirir; çerçeve, panel ve seçim katmanı kendi akışlarına aittir.
- **Adaptörler:** Evidence.app açıkken `<kök>/api.json` (adres + ayrı anahtar, 0600) yazılır. `POST /api/ingest` çerez değil `Authorization: Bearer` ister; istek `ingestFlow`'a gider: bölge seçici + dışarıdan x-ray, adaptörün x-ray'iyle `mergeXRay` (uygulama dışarıdan; adres ve bölümler adaptörden), form doldurulmuş açılır. Protokol: [adapters.md](adapters.md).
- **İzin rehberi:** izin denetimi süreç içinden `CGPreflightScreenCaptureAccess` (istem göstermez), istek `CGRequestScreenCaptureAccess` (ilk seferde sistem istemi, uygulamayı Ayarlar listesine ekler; reddedilmişse Ayarlar açılır). Yakalamayı yapan `screencapture` alt süreci izni Evidence'tan (sorumlu süreç) devralır. İzin yeniden başlatmada geçerli olduğu için arayüz `/api/relaunch` ile ayrık bir `open` süreci başlatıp çıkar.
- **Ekran kaydı izni ve imza:** macOS izni uygulamanın imza kimliğine (designated requirement) bağlar. Ad-hoc imzada kimlik içerik özetidir ve her derlemede değişir → izin sıfırlanır. `scripts/setup-signing.sh` bir kez kendinden imzalı kod imzalama sertifikası üretir; `build-app.sh` onunla imzalar ve kimlik `certificate leaf = H"…"` olur, derlemeler arasında sabit kalır. Sertifika sistem güvenine eklenmez, yalnız kod imzalar (CA değildir).
