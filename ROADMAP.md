# Yol haritası

Sıra bağlayıcı değildir. Her aşamanın sonunda "bitti" ölçütü yazılıdır; ölçüt sağlanmadan sonraki aşamaya geçilmez.

İlke: **kaydetmek 5 saniyeyi geçmemeli**, **veriler yerelde kalmalı**, **AI düzeltir, sen kapatırsın**.

## 0. Temel (tamamlandı, 0.1.0)

- Dosya tabanlı depo: bulgu başına klasör (`finding.json` + görseller), atomik yazma, proje kilidi.
- stdio MCP sunucusu: `evidence_list`, `evidence_get` (görsellerle), `evidence_start`, `evidence_fixed`, `evidence_comment`, `evidence_add`; `bulgulara-bak` prompt'u. AI `verified`/`wontfix` yazamaz.
- CLI: `init`, `add` (`-snap`, `-clip`, `-i`), `list`, `show`, `verify`, `reopen`, `wontfix`, `note`, `mcp`, `mcp-config`.
- Masaüstü arayüzü: tokenlı yerel API, gömülü pencere, `Evidence.app` betiği.

## 1. Yakalama hızı (masaüstü)

Amaç: uygulama arka plandayken tek kısayolla kayıt.

- [x] **Global kısayol** (⌃⌥E): Carbon `RegisterEventHotKey` (cgo). Basınca bölge seçimi → pencere öne gelir, form görselle açılır. Kısayol `config.json`/`EVIDENCE_HOTKEY` ile değişir. Ayarlar ekranından tuşlara basarak değişir; hızlı kayıt bitince Evidence yeniden gizlenir.
- [x] **Menü çubuğu simgesi** (`NSStatusItem`): pencere kapalıyken de çalışır; menüde "Bulgu yakala", aktif/onay bekleyen sayıları, "Pencereyi aç".
- [x] **Son projeyi hatırla**; hızlı kayıtta ön plandaki uygulamanın adı bağlama (`app=`) otomatik yazılır.
- [x] **İşaretleme**: Gizle (düz kapatma), Pikselleştir, Kutu, Ok, Metin; orijinal saklanmaz.
- [x] **Kalıcı imza**: ad-hoc imza her derlemede değiştiği için ekran kaydı izni sıfırlanıyor. Yerel kendinden imzalı sertifika ile imzalama (betik sertifikayı bir kez oluşturur) → izin derlemeler arasında kalır.
- [x] **İzin rehberi**: ilk açılışta ekran kaydı izni yoksa bunu anlatan ve Sistem Ayarları'nı açan kart.
- [x] Oturum açılışında başlatma (isteğe bağlı, `SMAppService`).

Bitti: arka plandaki başka bir uygulamadayken kısayol → bölge → başlık → ↵ ile kayıt 5 saniyenin altında; yeniden derlemeden sonra izin istenmiyor.

## 2. Arayüz ve yönetim

- [x] Arama (başlık/açıklama/not/bağlam/etiket, #no), kaynak ve görsel süzgeci.
- [x] Bulgu düzenleme (metinler, bağlam, görsel ekle/çıkar/düzenle) ve **silme** (Çöp, geri alma, onaylı kalıcı silme), **arşiv**.
- [x] Öncelik (yüksek/normal/düşük) ve etiket; MCP listesi önceliğe göre sıralanır.
- [x] Markdown dışa aktarma (tek bulgu ya da görünen liste) — issue'ya yapıştırmak için.
- [x] Proje ayarları: yeniden adlandırma, proje klasörünü bağlama (repo yolu), görsel sayısı/boyut özeti.
- [x] İngilizce arayüz (TR/EN, KeyLab'daki ifade tablosu yaklaşımı). Menü çubuğu, bölge seçici ve CLI henüz Türkçe.

## 3. AI döngüsü

- [x] **`evidence link`**: projenin `.mcp.json` (Claude Code), `.cursor/mcp.json` ve Codex yapılandırmasına girdiyi ekler; mevcut dosyayı bozmadan, önce farkı gösterip onay ister. Arayüzde de "Bu projeyi AI'a bağla" düğmesi.
- [x] **Oturum başı hatırlatma**: Claude Code `SessionStart` hook'u için hazır parça — "keylab'da 3 açık bulgu var" satırını bağlama ekler (isteğe bağlı kurulum).
- [ ] `evidence_get` görsel kırpma: büyük ekran görüntüsünde işaretlenen bölge ayrıca yakın plan olarak gönderilir.
- [x] Yeniden açılan bulguda AI'a önceki denemesini ve kullanıcının notunu öne çıkaran özet.
- [x] `evidence_fixed` notunda değişen dosyalar ve commit (varsa) ayrı alan olarak saklanır; arayüzde gösterilir.
- [ ] MCP **resources**: `evidence://<proje>/<no>` — istemciler bulguyu kaynak olarak ekleyebilsin.

- [x] Tek ikili (MCP kurulu uygulamanın ikilisini kullanır), `--install` yeniden başlatır, AI bağlantıları ve sürüm uyarısı.
- Kalan: arayüzden "Bu projeyi AI'a bağla" (proje klasörünü bağlama ile birlikte), Cursor/Codex için gerçek ortamda deneme.

Bitti: yeni bir repoda `evidence link` → yeni Claude oturumu → "bulgulara bak" ek ayar gerekmeden çalışıyor.

## 3.5 X-ray (dışarıdan) — tamamlandı

- [x] Yerel bölge seçici (koordinatlı yakalama, pencere seçimi).
- [x] Erişilebilirlik ağacından bölgedeki öğeler; uygulama, pencere, sayfa adresi.
- [x] OCR (Vision).
- [x] Maskeleme, kaydetmeden önce önizleme ve parça seçimi; MCP/Markdown özeti.
- Kalan: görsel dosyası için renk/boyut bilgisi; Chrome'da DOM kimliklerinin gerçek ortamda denenmesi.

## 3.6 İzleme modu ("MR", tasarım: [docs/izleme.md](docs/izleme.md))

- [x] Aşama 1, dışarıdan izleme: ⌃⌥R / menü "İzle…" → öğe ya da bölge → silik çerçeve; çerçeve içindeki ilk
  tıklamayla kayıt, kenardaki Durdur; değişiklik kareleri, öğe durumu (devre dışı/yazı/yeni öğe), OCR farkı →
  zaman çizgisi; özet formunda kare ve satır çıkarma; MCP/Markdown özeti.
- [x] Aşama 2, dışarıdan arka uç (ilk hedef GitArc): izlenen uygulamanın süreçleri (alt süreçler, komut satırı,
  çıkış kodu), TCP bağlantıları ve sistem günlüğü aynı zaman çizgisinde, tıklamalara bağlı; düzenli işler "arka plan"
  satırında. Ayrı "derin izleme" modu yok (kullanıcı kararı). Root/izin gerekmez.
- [x] Uçtan uca izleme testi (`watch_e2e_darwin_test.go`): ayrı bir hedef uygulamada tıklama, Detay, Durdur, Kaydet;
  `check.sh`'ta her seferinde. Kısayol, seçim ekranı, masaüstleri ve izinler elle denenir.
- [x] **Takip** (`docs/izleme.md` "Takip"): seçilen işi (GitArc'ta PR) son haline kadar izlemek: Başla düğmesi ve
  çoklu seçim (↑/↓/⌥), kimlik (`PR #387`) ve arayüz yeniden çizilince yeniden bulma, ekran + `gh pr view` (salt
  okuma) durumları, geri dönüşler ve süreler, 6 saate kadar kontrol noktalı kayıt, birleşti/kapandı'da biter.
  Gerileme mutantları (`testdata/mutants.txt`) her hata düzeltmesiyle büyür.
- [~] **Takibi gerçek GitArc'ta denemek** (2026-12-29; ayrıntı `docs/izleme.md` "Gerçek GitArc denemeleri"): öğe seçimi
  ve kayıt çalışıyor. Kalan: düzeltmeden sonra bir PR kartında numaranın izlendiğini görmek (kullanıcıda) ve GitArc'ın
  gerçek durum yazılarının tanınması.
- [x] Takip kapsamı kartın tamamı (kart ağaçta yoksa öğe dizisi, `internal/watch/card.go`).
- [x] Bulgu başlığı seçilen öğenin adıyla başlar.
- [ ] GitArc kartlarına PR adresi (olmadan GitHub durumu okunamıyor) ve `role="group"` + ad (GitArc reposunda).
- [x] ⌃⌥E'den vazgeçince arkada açık olan Evidence penceresi yerinde kalır.
- [ ] OCR ile takip kimliği (erişilebilirlik izni yokken).
- [ ] Aşama 3, içeriden kayıt: izleme başlarken uygulamaya "kaydet", Durdur'da "ver"; dışarıdan görülemeyenler
  (isteklerin içeriği, kod konumu, alt süreç çıktısı). Paket mi protokol mü burada karara bağlanır.
- [ ] Tarayıcı eklentisi (Chrome, sonra; kullanıcı kararı 2026-12-24): izlenen sekmenin istekleri (yöntem, yol,
  durum, yanıt) ve konsol hataları, tıklanan öğenin tam kimliği; aynı zaman çizgisine `İSTEK`/`KONSOL` olarak.
  Evidence'la Chrome'un yerel mesajlaşmasıyla (açık port yok). Açık karar: `chrome.debugger` (tam yanıt gövdesi,
  izleme süresince sekmede sarı şerit) mı, sayfaya `fetch`/`XHR` sarmalayıcısı mı (şeritsiz, bazı istekleri
  kaçırabilir). Masaüstü (Tauri/WebView) uygulamalarında işe yaramaz; orası aşama 3.
- [ ] GitArc'ın kendi mesajlarını sistem günlüğüne yazması (GitArc reposunda): günlük katmanı orada şimdilik yalnız
  sistemin yazdıklarını görüyor.
- [ ] Birden çok çerçeve (tek kayıt, ortak zaman çizgisi, [A]/[B] kaynak etiketi önerisi).
- [ ] İzleme kısayolunu ayarlardan değiştirme.

## 4. Adaptörler (uygulamanın içinden kayıt + otomatik bağlam)

Amaç: Jam/Shake benzeri — kayıt uygulamanın içinden açılır, AI'ın işine yarayan bağlam kendiliğinden eklenir.

- [~] ~~Modül yolu / store paketini dışa açmak~~: yerine yerel HTTP protokolü (`/api/ingest`) seçildi — adaptör Evidence'ın koduna bağımlı olmaz, kayıt yine kullanıcının önizlemesinden geçer.
- [x] **Adaptör API'si**: masaüstü uygulaması çalışırken `api.json` (port + adaptör jetonu, `0600`) yazar; adaptörler bununla `POST /api/ingest` çağırır. Jeton tarayıcı oturum çerezinden ayrıdır. Protokol: `docs/adapters.md`.
- [ ] **Bağlam sözleşmesi** (`context` alanları için ortak adlar): `app`, `version`, `screen`/`route`, `url`, `os`, `console` (son N satır), `network` (son başarısız istekler: yöntem, yol, durum — gövde yok), `error` (yığın izi). Boyut sınırları ve **gizli bilgi maskeleme** (token, parola, Authorization başlığı) adaptörde zorunlu.
- [x] **KeyLab adaptörü** (KeyLab main'inde, v4.0.16'da; 2026-12-29'da yalıtılmış bir kopyayla uçtan uca denendi): üst çubukta "Hata bildir" (⌃⌥B), yalnız Evidence açıkken görünür. Açık sayfa, sunucu adı, sekme, sürüm, son konsol hataları ve başarısız istekler arka uçtan `/api/ingest`'e gider; Evidence bölge seçtirip x-ray ile birleştirir. Sunucu adresi/kullanıcı, gövde, başlık, sorgu dizesi gönderilmez.
- [ ] **Web adaptörü** (JS, tek dosya): geliştirme ortamında kısayolla açılan küçük form; konsol ve ağ halkası tamponu; ekran görüntüsü olarak sekme yakalama ya da masaüstü uygulamasının bölge seçimi.
- [ ] İleride: iOS/Swift ve Flutter adaptörleri (simülatörde sallama hareketi).

Bitti: KeyLab'da kısayol → bulgu evidence'ta, bağlamda ekran + sürüm + son hata var; AI bu bağlamla hatayı kullanıcı açıklama yazmadan bulabiliyor (en az bir gerçek örnekte).

## 5. Dağıtım

- [ ] **0.3.0 sürümü** (ertelendi, kullanıcı kararı 2026-12-29): `CHANGELOG.md` `[Unreleased]` birikti; `scripts/release.sh`, kullanıcı onayıyla.
- [x] Sürümleme ve `CHANGELOG.md`.
- [x] Sürüm betiği (`scripts/release.sh`): `Evidence.app` zip + CGO'suz CLI ikilileri + SHA256, etiket ve Release. Kalan: GitHub Actions'ta otomatik derleme, imzalı özet.
- [ ] Uygulama içi güncelleme (KeyLab'daki imzalı güncelleme akışı örnek alınır; kendiliğinden ağa çıkmaz).
- [ ] Homebrew cask/formülü.
- [ ] Apple Developer ID ve noter onayı (ücretli; karar bakımcıda).

## 6. Sunucu modu (ekip) — sonra

Yalnız birden çok makine ya da kişi gerektiğinde.

- [ ] Aynı çekirdek, `evidence serve` ile ağda: kullanıcı başına jeton, HTTPS (ters vekil arkasında).
- [ ] Uzak MCP (streamable HTTP) — AI istemcileri sunucuya doğrudan bağlanır.
- [ ] Yerel ↔ sunucu eşitleme ya da yalnız sunucu modu (karar o aşamada).
- [ ] Kim kaydetti / kim doğruladı alanları, proje başına yetki.

## Açık sorular

- Görsel saklama: eski, kapanmış bulguların görselleri ne zaman temizlenir? (öneri: kapanıştan 90 gün sonra küçültülmüş sürüm kalsın)
- AI'ın kendiliğinden bulgu eklemesi (`evidence_add`) varsayılan açık mı kalmalı, yoksa projede ayarla mı açılmalı?
- Bulgular repo içinde (`.evidence/`, git'e girebilir) mi tutulmalı, yoksa her zaman kullanıcı klasöründe mi? Bugün: kullanıcı klasörü.
