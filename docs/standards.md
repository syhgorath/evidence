# Kod standartları ve kalite kapısı

Amaç: kodun büyüyüp sonradan büyük bir refaktör gerektirecek hale gelmesini **baştan engellemek**. Kurallar yazılı
öneri değil, test: [`quality_test.go`](../quality_test.go) `go test ./...` içinde çalışır; `scripts/check.sh` ve CI
bir kural bozulunca kırmızı olur. Sınır aşılırsa çözüm sınırı yükseltmek değil, kodu konusuna göre bölmektir.
Bir sınırı gerçekten değiştirmek gerekiyorsa değer `quality_test.go`'da gerekçesiyle değişir; diff'te görünür.

## Otomatik denetlenen kurallar

| Kural | Sınır | Neden |
|---|---|---|
| Go dosyası (üretim) | ≤ 400 satır | Tek dosya tek konu; okuyan baştan sona tutabilsin |
| Go test dosyası | ≤ 500 satır | |
| Go fonksiyonu (üretim) | ≤ 60 satır | Bir ekranda okunabilsin |
| Fonksiyon karmaşıklığı | ≤ 15 (if/for/case/&&/\|\| + 1) | Dallar ayrı, adlı fonksiyonlara |
| JS dosyası | ≤ 300 satır | Arayüz ES modülleri: bir modül bir bölüm |
| CSS / HTML | ≤ 320 / ≤ 200 satır | |
| Betik (`.sh`, `.swift`) | ≤ 200 satır | |
| Paket katmanları | aşağıdaki tablo | Bağımlılık yönü tek: alt katman üst katmanı bilmez |
| Dış bağımlılık | yalnız izin listesi (`webview_go`, yalnız `cmd/evidence`) | Yeni bağımlılık gerekçe ister |
| Yasak JS API'leri | `innerHTML`, `outerHTML`, `insertAdjacentHTML`, `document.write`, `eval`, `new Function`, dizgeli `setTimeout`, `localStorage`/`sessionStorage` | XSS; metin `textContent`/`el()` ile yazılır. Pencerenin portu her açılışta değişir, depolama porta bağlıdır: kalıcı tercih `/api/prefs` (config.json) |
| HTML | satır içi `style=` ve `onclick=` yok | CSP (`script-src 'self'`, `style-src 'self'`) |
| CSS renkleri | ham renk yalnız `:root` jetonlarında, bileşenler `var(--…)` | Tema tutarlılığı (açık/koyu) |
| Saf JS modülleri | `ago.js`, `search.js`, `pixel.js`, `keys.js`, `xraydata.js`, `i18ndata.js`, `phrases-en.js`, `slug.js`: içe aktarma ve DOM yok | Node ile bağımlılıksız test edilebilsin |
| API oturumu | her `/api/` kaydı oturumsuz istekte 401 (`routes_test.go`) | Yeni uçta `auth` unutulamaz |
| Sürüm | `VERSION` geçerli SemVer ve `CHANGELOG.md`'de başlığı var | Sürüm notu unutulamaz |
| Sağlayıcı biçiminde anahtar yok | `sk_live_…`, `ghp_…`, `AKIA…`, `xoxb-…` testlerde bile yasak | GitHub gizli bilgi taraması push'u reddeder; sahte değerler `demo_…` |
| Node testleri dosya adıyla | `node --test jstest/*.test.mjs` (klasör değil), `ci.yml` ve `check.sh`'te (`ci_test.go`) | Node 24 klasörü modül sanıp düşer; yerel (Node 26) yeşilken CI kırmızı kalır |

### Paket katmanları

```
cmd/evidence  ──▶ her şey (giriş noktası; pencere, menü, kısayol burada)
internal/web  ──▶ store, capture, export
internal/mcp  ──▶ store
internal/export ──▶ store
internal/watch  ──▶ store   (izleme modunun saf kayıt mantığı)
internal/store, internal/capture, internal/clientcfg, evidence (kök)  ──▶ iç paket yok
```

Yeni paket eklenince `quality_test.go` içindeki `allowedImports`'a katmanıyla birlikte yazılır; yazılmazsa test düşer.

## Denetim dışı ama uyulan kurallar

- **Güvenlik:** sunucu yalnız `127.0.0.1`; oturum çerezi `HttpOnly`+`SameSite=Strict`; `Host` ve yazma isteklerinde
  `Origin` denetlenir; durum değiştiren uç `POST`. Dışarıdan gelen metin (bulgu, görsel adı) veri olarak işlenir.
- **Gizli bilgi:** görsellerde token/parola için "Gizle" (düz kapatma); pikselleştirme gizlilik sağlamaz.
- **Arayüz dili:** arayüz Türkçe yazılır; her yeni metnin İngilizcesi `phrases-en.js`'e eklenir (`jstest/i18n.test.mjs` `index.html`'deki ve JS'teki düz Türkçe dizgeleri denetler). Kullanıcı verisi gösteren öğeye `translate: 'no'`.
- **Arayüz:** çerçeve yok (düz HTML/CSS/JS, ES modülleri); WKWebView'de `confirm()`/`alert()` çalışmaz, kendi
  pencerelerimiz kullanılır; arka plan yenilemesi yalnız veri değişince yeniden çizer ve açık formu ezmez.
- **Test:** her yeni davranış testle gelir; bir düzeltme, düzeltme kapalıyken düşen bir testle kanıtlanır.
- **Gerileme mutantları** (`testdata/mutants.txt`, çalıştırıcı `mutants_test.go`): düzeltilen her hata, testiyle
  birlikte listeye bir blokla girer: hatayı geri getiren küçük değişiklik (eski/yeni metin), çalışacak test komutu ve
  beklenen düşüş satırı. `check.sh` her mutantı reponun geçici kopyasında uygular; test düşmezse (mutant yaşarsa)
  CI kırılır. Böylece "bu hata bir daha çıkmasın" kalıcı ve denetlenir olur; kod değişip eski metin bulunamazsa
  `TestMutantsWellFormed` her `go test`'te söyler, mutant yeni koda göre güncellenir. Düşüş, test adıyla
  doğrulanır: derleme hatası "yakaladı" sayılmaz.
- **Uçtan uca izleme testi** (`cmd/evidence/watch_e2e_darwin_test.go`): izleme akışındaki her hata önce bu testte
  (ayrı hedef uygulama, gerçek çerçeve/panel/yakalama) üretilir, sonra düzeltilir.
- **Belgeler:** kullanıcıya görünen değişiklik `CHANGELOG.md` `[Unreleased]` altına; mimari değişiklik
  `docs/architecture.md`'ye yazılır.

## Doğrulama

```bash
scripts/check.sh      # gofmt, vet, -race testler (kalite kapısı dahil), derlemeler, node testleri, betik sözdizimi
```

GitHub CI'da aynı denetimlerin `linux` işi kapıdır; macOS pencere derlemesi her değişiklikte yerelde `check.sh` ile, GitHub'da haftada bir (`macos.yml`) denetlenir.
