# evidence

Projelerde gördüğün hataları ekran görüntüsüyle kaydet; AI, MCP üzerinden okuyup düzeltsin.

Akış: **açık → çalışılıyor (AI) → düzeltildi (AI) → doğrulandı (sen)**. AI bulguyu kapatamaz.

```bash
CGO_ENABLED=1 go build -tags webview -o evidence ./cmd/evidence   # pencereli; etiketsiz derleme de olur
```

Projede:

```bash
evidence init -p keylab                     # .evidence.json
evidence add -t "Kart taşıyor" -snap        # ekrandan bölge seç (macOS)
evidence add -t "Hata" -clip -d "..."       # panodaki görsel
evidence list                               # aktif bulgular
evidence list -s fixed                      # onay bekleyenler
evidence verify 3                           # kapat
evidence reopen 3 -n "hâlâ taşıyor"
```

## Masaüstü arayüzü

```bash
scripts/setup-signing.sh          # bir kez: kalıcı imza sertifikası (ekran kaydı izni derlemeler arasında kalır)
scripts/build-app.sh --install    # dist/Evidence.app üretir, ~/Applications'a kopyalar
evidence ui                       # pencereli derlemede pencere (go build -tags webview)
evidence ui -browser              # tarayıcıda
```

Projeler, bulgular (Aktif / Onay bekliyor / Tümü), **⌘F** arama, ayrıntı ve geçmiş, düzenleme, Çöp; **⌘N** yeni bulgu:
görseli ⌘V ile yapıştır, sürükle, "Ekrandan seç" ya da "Panodan al". Görseldeki ✎ ile **Gizle** (token, parola gibi
bilgileri düz renkle kapatır), Pikselleştir ya da Kutu; uygulanınca orijinal saklanmaz. Gizli metin için Pikselleştir
değil Gizle kullanın: pikselleştirilmiş yazı bazen geri çözülebilir. Liste 4 saniyede bir
tazelenir, AI'ın yaptığı değişiklikler kendiliğinden görünür.

**Global kısayol ⌃⌥E:** uygulama açıkken (arka planda ya da küçültülmüş) herhangi bir yerde basın → bölgeyi seçin →
form görselle açılır, başlığı yazıp ⌘↵. Değiştirmek için `config.json` (depo kökünde) `{"hotkey": "cmd+shift+e"}`
ya da `EVIDENCE_HOTKEY`; `off` kapatır. Kısayolu ⚙ Ayarlar'dan tuşlara basarak da değiştirebilirsiniz; aynı yerde
"Oturum açılışında başlat" var. Evidence gizliyken kısayolla kayıt yaparsanız, kayıttan sonra Evidence yeniden gizlenir
ve kaldığınız uygulamaya dönersiniz; o uygulamanın adı bağlama `app=` olarak yazılır.

**X-ray:** yakaladığınız bölgenin altındaki yapı da kaydedilir: hangi uygulama/pencere/sayfa, bölgedeki düğme ve
metinler (web içeriğinde HTML id ve sınıfları) ve görüntüdeki yazılar. AI hatanın yerini kodda bununla bulur. Kaydetmeden
önce formda görünür, istemediğiniz parçanın işaretini kaldırırsınız; parolalar alınmaz, token'lar maskelenir. Arayüz
öğeleri için ⚙ Ayarlar'dan Erişilebilirlik izni verin (izin yoksa yalnız uygulama, pencere ve yazılar).

**İzleme ve takip (⌃⌥R):** ⌘ basılı tutup ekranda bir öğe ya da bölge seçin (tekerlek kapsayıcıya çıkar, ⌥ ile
tıklama birden çok öğe seçer; ⌘ bırakılınca uygulama normal çalışır); silik bir çerçeve oraya bakar, **Başla** ya da çerçevenin içine ilk tıklama kaydı başlatır. Değişiklik
kareleri, düğme durumları, yeni yazılar ve izlenen uygulamanın arka planı (başlattığı süreçler, bağlantılar, günlük
hataları) tıklamalara bağlı bir zaman çizgisine yazılır; **Durdur** son hali, **Detay** o ana kadarkini formda açar.
Seçilen öğe bir işe aitse (kartta `PR #387`) Evidence işi takip eder: arayüz yeniden çizilse de onu bulur, durumunu
ekrandan ve kartta PR adresi varsa GitHub'dan (`gh pr view`, yalnız okuma) okur, değişiklikleri görüntüleriyle yazar,
saatlerce sürebilir ve PR birleşince kendiliğinden biter. Tasarım: [docs/izleme.md](docs/izleme.md).

**Adaptörler:** bir uygulama içeriden bağlamını (konsol hataları, başarısız istekler, açık ekran, sürüm) Evidence'a
gönderebilir; Evidence bölge seçtirip x-ray ile birleştirir. KeyLab'da üst çubuktaki **Hata bildir** (⌃⌥B). Kendi
uygulamanız için protokol: [docs/adapters.md](docs/adapters.md).

**Menü çubuğu:** pencereyi kapatmak uygulamadan çıkmaz; Evidence menü çubuğunda kalır ("Bulgu yakala",
"Evidence'ı aç", onay bekleyen sayısı). Çıkmak için ⌘Q ya da menüden "Çık".

**Ekran kaydı izni:** yoksa kenar çubuğunda bir kart çıkar: "Ayarları aç" → listede Evidence'ı açın → "Yeniden başlat".
İzin karışırsa sıfırlamak için: `tccutil reset ScreenCapture io.github.syhgorath.evidence` "Ekrandan seç" için Evidence.app'e
ekran kaydı izni verin (Sistem Ayarları › Gizlilik ve Güvenlik › Ekran ve Sistem Ses Kaydı).
`setup-signing.sh` çalıştırılmadıysa (ad-hoc imza) macOS bu izni her yeni derlemede yeniden ister.

Arayüz yalnız 127.0.0.1'de çalışır; tek kullanımlık açılış jetonu oturum çerezine çevrilir,
Host ve Origin denetlenir.

## AI'a bağlamak

```bash
evidence link -repo <proje klasörü> -hook     # .mcp.json + oturum başı hatırlatması; önce gösterir, onay ister
evidence link -repo <proje klasörü> -cursor   # Cursor için de
```

`link` dosyadaki diğer sunucuları korur, yalnız `evidence` girdisini ekler. Komut olarak kurulu `Evidence.app`'in
ikilisi yazılır; uygulama güncellenince MCP de güncellenir (açık AI oturumunda `/mcp` ile yeniden bağlanın —
Ayarlar › AI bağlantıları eski sürümde kalanları gösterir).
Sonra sohbette "bulgulara bak" de (Claude Code'da `/mcp__evidence__bulgulara-bak` prompt'u da var).

Depo: `$EVIDENCE_HOME`, yoksa `~/Library/Application Support/evidence/projects/<proje>/<no>/`
(`finding.json` + `shot-N.png|jpg`).

MCP araçları: `evidence_list`, `evidence_get` (görseller image olarak, büyükse 1568 px'e küçültülür),
`evidence_start`, `evidence_fixed` (not zorunlu), `evidence_comment`, `evidence_add`.

Mimari, veri biçimi ve sürümleme: [docs/architecture.md](docs/architecture.md) · Yol haritası: [ROADMAP.md](ROADMAP.md) · Değişiklikler: [CHANGELOG.md](CHANGELOG.md)

Geliştirme: `scripts/check.sh` (yerel CI + kalite kapısı, kurallar: [docs/standards.md](docs/standards.md); ajanlar için [AGENTS.md](AGENTS.md)) · sürüm: `scripts/release.sh --local-ci --dry-run`, sonra `scripts/release.sh --local-ci`
