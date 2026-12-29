# Değişiklik günlüğü

Biçim [Keep a Changelog](https://keepachangelog.com/tr-TR/1.1.0/), sürümleme [SemVer](https://semver.org/lang/tr/).
Sürüm artırma: `VERSION` + bu dosyada `[Unreleased]` içeriğini `## [X.Y.Z] - GG-AA-YYYY` başlığına taşıma (test denetler).

## [Unreleased]

### Eklendi
- **Seçim ile uygulama ayrıldı:** izleme seçimi açıkken uygulama normal çalışır; seçmek için **⌘ basılı tutulur** (vurgu çıkar, tıklama uygulamaya gitmez), bırakınca tıklamalar yine uygulamaya geçer. Böylece menü açıp içindeki öğe seçilebilir. Tekerlek bir dış/iç katmana geçer, ⌘⌥ tıklama öğe ekler, ⌘ ile sürüklemek bölge seçer; vazgeçmek için Durdur ya da ⌃⌥R.
- **İzleme seçiminde katman katman vurgu:** fareyle bir öğenin üstüne gelince (tıklamadan) onu saran bütün katmanlar pencereye kadar çizilir ve yolu yazılır: `Pencere › Grup › [Düğme "Gönder…"]`. ↑ ve ↓ yolda bir dışa ve içe geçer, tıklama işaretli katmanı seçer.
- **Uzun takip:** takip edilen iş için kayıt saatlerce (en çok 6 saat) sürebilir: her an ekran görüntüsü alınmaz, yalnız durum değişince ve tıklamada; her durum satırının o anın görüntüsü olur. Takipte çerçeve kartın tamamını kapsar. PR birleşince ya da kapanınca takip kendiliğinden biter ve son hal formda açılır; 1 saat değişiklik olmazsa kayda not düşer. Menü çubuğunda "PR #387 · CI sürüyor · 1:02:03".
- **İzlemede durum takibi:** takip edilen kartın durumu iki kaynaktan okunur: ekrandaki yazısı (saniyede bir; düğme yazıları sayılmaz) ve kartta PR adresi varsa GitHub (`gh pr view`, 30 sn'de bir, yalnız okuma). Zaman çizgisine `DURUM` satırları düşer: "ekran: açık → CI sürüyor (2 dk sonra)", geri dönüşler "⟲ … 2. kez", ekran ile GitHub uzun süre farklıysa "ayrışma". Evidence ağa yalnız burada, takip sürerken ve senin `gh` girişinle çıkar.
- **İzlemede takip kimliği:** bir karttaki öğe seçilince işin kimliği kartın yazısından çıkarılır (`PR #387`, `#387` ya da dal adı) ve panelde hedef adı olur. Arayüz yeniden çizilip kart başka bir yere geçince öğe bu kimlikle yeniden bulunur, çerçeve oraya geçer ve zaman çizgisine "PR #387 yeni yerinde bulundu" notu düşer (erişilebilirlik izni gerekir).
- **İzlemede Başla ve çoklu seçim:** çerçevenin panelinde **Başla** düğmesi (içine tıklamadan kaydı başlatır). Seçim ekranında ↑ fare altındaki öğenin kapsayıcısına çıkar (ör. düğmeden kartına), ↓ geri iner, ⌥ tıklama öğeyi seçime ekler ya da çıkarır, tıklama ya da Enter bitirir. Birden çok öğe seçilince çerçeve hepsini kapsar, öğeler taşındıkça onları izler ve seçilen öğeler çerçevenin içinde işaretli durur.
- **İzleme modu arka ucu da görür:** izlenen uygulamanın başlattığı süreçler (alt süreçleriyle, tam komut satırı, çıkış kodu ve süre), açtığı ağ bağlantıları ve sistem günlüğüne yazdığı hatalar zaman çizgisine girer (`SÜREÇ`, `AĞ`, `GÜNLÜK`). Her biri ilgili tıklamanın altına bağlanır; tıklamayla ilgisi olmayan düzenli işler tek satırda "arka plan" olarak özetlenir. Tarayıcıda yerel adresli bir arayüz (ör. `http://127.0.0.1:…`) izlenirken tarayıcı değil o adresi sunan uygulama izlenir. Root ya da yeni izin gerekmez; komut satırı ve günlükteki token, şifre ve adres içi parolalar maskelenir. Ayrı bir "derin izleme" modu yok, izleme modunun kendisi derinleşti. Ayrıntılar: `docs/izleme.md`.
- İzleme panelinde **Detay**: izlemeyi bitirmeden o ana kadarki kareler ve zaman çizgisi formda açılır; Kaydet bulguyu kaydedip izlemeyi bitirir, Vazgeç izlemeye döner. **Durdur** her yerde izlemeyi bitirir; seçim ekranının üstünde ipucu şeridi ve Durdur var, seçim sırasında ⌃⌥R de vazgeçirir.
- Menü çubuğundaki açık izleme satırında ✕ (izlemeyi durdurur); satır süreyi önde gösterir ("● 0:12  KeyLab › …").
- **Proje ekle** (kenar çubuğunda "Projeler" yanındaki +): klasör seçilir (Evidence.app'te yerel klasör penceresi, tarayıcıda yol yazılır), ad klasördeki `.evidence.json`'dan ya da klasör adından önerilir; proje bulgusuz da oluşur ve klasör projeye bağlanır.
- **İzleme modu ("MR"):** ⌃⌥R ya da menü çubuğu › İzle…: ekranda bir öğe (fare üstündeyken vurgulanır, tıkla) ya da bölge (sürükle) seçilir; silik bir çerçeve oraya bakmaya devam eder (öğe/pencere taşınırsa çerçeve de taşınır; üstüne başka pencere gelse de izlenen pencerenin içi kaydedilir). Çerçevenin içindeki ilk tıklamayla kayıt başlar. Durdurma: çerçevenin kenarındaki panelde **Durdur**, ⌃⌥R'ye ikinci basış ya da menü çubuğu › İzlemeyi durdur. İzleme sürerken menü çubuğu simgesinde kırmızı ⏺ ve menünün başında hedef satırı ("Uygulama › hedef · ● 0:12"); satıra tıklayınca izlenen uygulama öne gelir ve çerçeve yanıp söner. Hazır bekleyen izleme 10 dakikada kendiliğinden kapanır. Kayıt: değişiklik kareleri, düğmelerin devre dışı/etkin olması, yazı değişiklikleri, yeni/kaybolan öğeler ve yeni çıkan yazılar (OCR) bir zaman çizgisinde. Özet hemen açılır: kareler ve satırlar ✕ ile çıkarılır, başlık son hata yazısından önerilir; kaydedince bulgu olur ve zaman çizgisi MCP'de AI'a gider. En çok 5 dakika ve 10 kare; kaydedilmezse diske hiçbir şey yazılmaz. Tasarım: `docs/izleme.md`.
- **İngilizce arayüz:** Ayarlar › Dil / Language (Türkçe / English). Tercih depodaki `config.json`'da tutulur, her açılışta korunur. Kullanıcının yazdıkları (başlık, açıklama, notlar, bağlam, x-ray) çevrilmez; Evidence'ın geçmişe yazdığı notlar ("oluşturuldu", "düzenlendi: …") çevrilir. Menü çubuğu, bölge seçici ve komut satırı şimdilik Türkçe.
- **Proje ayarları** (araç çubuğunda proje adının yanındaki ⚙): yeniden adlandırma (bulgular, çöpteki bulgular ve bağlı klasördeki `.evidence.json` yeni ada geçer; dolu ada birleştirme yapılmaz), proje klasörü (AI'a bağlama komutu kopyalanabilir) ve disk özeti (bulgu, görsel, boyut, çöp). `evidence link` bağladığı klasörü kendisi kaydeder.
- **Adaptör alımı** (`POST /api/ingest`, `docs/adapters.md`): başka bir uygulama (ör. KeyLab) içeriden bağlamını (konsol hataları, başarısız istekler, ekran, sürüm) gönderir; Evidence bölge seçiciyi açar, dışarıdan x-ray ile birleştirir ve formu proje/başlık/bağlam dolu açar. Oturum çerezi değil ayrı anahtar; adres ve anahtar Evidence açıkken `api.json`'da (0600). `direct: true` doğrudan kaydeder.
- **X-ray (dışarıdan):** yakalanan bölgenin altındaki yapı bulguya eklenir: uygulama (ad, sürüm), pencere başlığı, web içeriğinde sayfa adresi, bölgedeki arayüz öğeleri (rol, başlık, değer, geliştirici kimliği, HTML id ve sınıfları, konum, üst öğe zinciri — macOS erişilebilirlik) ve görüntüdeki yazılar (OCR, Vision; Türkçe destekli). Kaydetmeden önce önizlenir, parça parça çıkarılabilir; ayrıntıda açılır kart; MCP `evidence_get` ve Markdown okunur özetini verir.
- **Yerel bölge seçici:** sürükleyerek bölge, tek tıklamayla pencere seçimi, Esc iptal; seçim sırasında Evidence pencereleri gizlenir. Görüntü seçilen koordinatlarla alınır (x-ray aynı koordinatları kullanır).
- Gizlilik: parola alanlarının değeri hiç alınmaz; token/anahtar/JWT ve `password=`, `Authorization:` gibi değerler maskelenir (tireli adlar, UUID'ler maskelenmez).
- Ayarlar'da Erişilebilirlik izni bölümü (izin yoksa x-ray uygulama, pencere ve OCR ile sınırlı kalır). `evidence ocr <görsel>` komutu.
- **`evidence link`:** projeyi AI'a bağlar: `.evidence.json` (yoksa), `.mcp.json` (Claude Code), `-cursor` ile `.cursor/mcp.json`, `-hook` ile oturum başı hatırlatması (`.claude/settings.local.json`). Dosyadaki diğer sunucular/hook'lar korunur; önce neyin değişeceğini gösterir, onay ister (`-yes`, `-dry-run`); dosya git'te takip ediliyorsa uyarır. Codex için yapılandırma parçasını yazar.
- **Oturum başı hatırlatması** (`evidence hook session-start`): "keylab projesinde 3 açık bulgu (1 yüksek öncelikli), 1 düzeltme onay bekliyor" satırını Claude Code oturumunun bağlamına ekler; bulgu yoksa ya da hata olursa sessiz kalır.
- **Yeniden açılan bulgu:** `evidence_get`, bulgu daha önce düzeltildi sanılıp yeniden açıldıysa AI'ın önceki denemelerini (not, dosyalar) ve kullanıcının yeniden açma notunu yanıtın başında gösterir (`previous_attempts`).
- **Düzeltmede dosyalar ve commit:** `evidence_fixed` / `evidence_comment` isteğe bağlı `files` ve `commit` alır; geçmişte, arayüzde ve Markdown'da görünür.
- **AI bağlantıları:** her `evidence mcp` süreci kendini kaydeder; Ayarlar'da hangi projelerin hangi sürümle bağlı olduğu görünür, eski sürümde kalan bağlantı için kenar çubuğunda uyarı çıkar.
- **Hızlı kayıt akışı:** kısayol (ya da menü "Bulgu yakala") ön plandaki uygulamanın adını bağlama `app=` olarak yazar ve son kullanılan projeyi seçer. Evidence gizliyken başlayan kayıt bitince (ya da vazgeçince) Evidence yeniden gizlenir, odak kaldığın uygulamaya döner.
- **Ayarlar penceresi** (⚙): kısayolu tuşlara basarak kaydetme ya da kapatma; uygulama yeniden başlamadan geçerli olur, `config.json`'a yazılır (diğer alanlar korunur). Kayıt başarısızsa eski kısayol geri yüklenir.
- **Oturum açılışında başlat** (macOS 13+, `SMAppService`); onay gerekiyorsa nerede verileceğini söyler.
- Görsel düzenleyiciye **Ok** ve **Metin** (kırmızı zemin üzerine not) araçları.
- **Öncelik ve etiketler:** bulguya yüksek / normal / düşük öncelik ve etiketler (küçük harf, en çok 10). Formlarda, düzenlemede, CLI'da (`-pri`, `-tag`) ve MCP `evidence_add`'de. Liste yüksek öncelikten başlar; MCP `evidence_list` de önceliğe göre sıralar ve AI'a o sırayla çalışmasını söyler. Etikete tıklamak o etiketle arar; arama etiketleri de kapsar.
- **Arşiv:** kapanmış (doğrulandı / yapılmayacak) bulgu arşivlenir, "Tümü"nden kalkar, yeni "Arşiv" sekmesinde durur; yeniden açılan bulgu arşivden kendiliğinden çıkar. "Kapananları arşivle", CLI `archive` / `unarchive` / `archive -closed`, MCP `status: archived`.
- **Süzgeçler:** kaynak (Hepsi / Sen / AI) ve yalnız görselli.
- **Markdown dışa aktarma:** bulguyu ya da görünen listeyi (arama ve süzgeçlerle) issue'ya yapıştırmak için panoya kopyalar; CLI `evidence export [<no>]`, API `GET /api/export`. Görseller yerel dosya yollarıyla listelenir.
- **Kalite kapısı** (`quality_test.go`, `go test` içinde): dosya/fonksiyon boyutu, karmaşıklık, paket katmanları, dış bağımlılık izin listesi, yasak arayüz API'leri, satır içi stil, ham CSS rengi ve saf modül kuralları. Kurallar: `docs/standards.md`.
- Her `/api/` ucunun oturumsuz istekte 401 döndüğünü kaynak koddaki kayıtlardan denetleyen test.
- Arayüz için bağımlılıksız Node testleri (`internal/web/jstest`, `node --test`): arama kuralı (Go ile aynı örnekler) ve pikselleştirme.
- Komut satırı testleri.
- `AGENTS.md` / `CLAUDE.md`: bu repoda çalışan yapay zekâ ajanları için kurallar (her değişiklikte `scripts/check.sh`, sınır aşılınca bölme).

### Değişti
- CI: macOS pencereli derleme her push'ta değil, haftada bir (pazartesi) ve elle çalışır (`macos.yml`); macOS runner kapasitesi yetmeyince iptal olan iş, koşuyu kırmızı gösteriyordu. Kapı `linux` işi; macOS denetimi her değişiklikte yerelde `scripts/check.sh`.
- MCP ve hook, varsa kurulu `Evidence.app`'in ikilisini kullanır (tek ikili: uygulama güncellenince MCP de güncellenir). `mcp-config` de öyle.
- `build-app.sh --install` açık Evidence'ı düzgünce kapatıp yeni sürümü açar (`--no-restart` ile kapatmaz).
- Süzgeç mantığı (aktif / tümü / arşiv / durum) CLI, API ve MCP'de üç kopya yerine tek yerde: `store.Query`. Durumların Türkçe adları `internal/export`'ta.
- Arayüz tek `app.js` (938 satır) yerine 12 ES modülü (`internal/web/assets/js/`); saf hesaplar (`search.js`, `pixel.js`) ayrı.
- Komut satırı komut tablosuna, web sunucusu konulara göre dosyalara, depo okuma/yardımcı dosyalarına bölündü; davranış değişmedi.
- CSS renkleri tasarım jetonlarına taşındı.

### Düzeltildi
- Bölge seçimi başka bir uygulamadan (ör. KeyLab'ın "Hata bildir" düğmesi) başlayınca Esc vazgeçirmiyordu.
- Tıklanarak seçilen pencerenin önünde başka bir uygulama varsa onun görüntüsü ve yazıları bulguya giriyordu; artık yalnız seçilen pencere alınır. Sürüklenen bölge ekranda göründüğü gibi alınır.
- ⌃⌥E ile hızlı kayıttan ya da adaptörün bölge seçiminden vazgeçince, arkada açık olan Evidence penceresi gizlenmiyor.
- PR takibi kartın tamamını kapsar: kapsam numaranın yazısında (68×6) kalıyor, görüntü çok küçük çıkıyor ve durum okunamıyordu. Kartların ayrı bir öğe olmadığı arayüzlerde (GitArc'ın tuvali) bir kartın düğmesi seçilince ilk PR'ın izlenmesi de düzeldi; hangi karta ait olduğu bilinmeyen öğede takip başlamaz.
- PR kartındaki commit başlığı ve dal adı ("fix: closed tab") artık PR durumu sanılmaz.
- İzleme bulgusunun başlığı seçilen öğenin (ya da takip edilen işin) adıyla başlar: düğme sonradan kaybolunca yerindeki alanın adı yazılıyordu.
- PR takibi, numaranın önünde işaret olan kartta ("✓ #216 feat/…") numarayı atlayıp kesik dal adını izliyordu.
- PR takibinde Başla'ya seçimden hemen sonra basılınca ve durum değişmeyince kayıt Durdur'da sessizce atılıyordu.
- Gizlenmiş Evidence penceresi Dock simgesine tıklayınca geri gelmiyordu.
- İzleme seçiminde ⌘'ye basıp hemen tıklayınca tıklama uygulamaya kaçabiliyordu; tuşa artık dört kat sık bakılır.
- Evidence başka bir uygulamanın arkasında açıkken izleme seçiminden vazgeçilince (Durdur, Esc) penceresi kayboluyordu; artık arkadaki yerine döner.
- Açık duran pencerede listedeki süreler ("34 dk önce") güncellenmiyordu.
- Vurgu çerçevesi öğenin dışına çizilir; küçük kartlarda yazının üstünü kapatıyordu.
- İzleme seçiminde tarayıcıdaki bazı düğmeler vurgulanmıyordu: Chrome büyük bir çizimin üstündeki düğme yerine çizimi, bazen de farenin önceki yerindeki öğeyi bildiriyor. Cevap artık sayfanın öğe ağacıyla düzeltilir ve fare durunca yeniden sorulur. İçi okunamayan büyük çizimlerde (canvas, resim sayılan SVG) bu, yolun yanında yazar.
- **İzin verilmemiş uygulamada öğe seçimi sessizce çalışmıyordu:** macOS 27 Erişilebilirlik iznini hedef uygulama başına da veriyor. İzin artık izlenen uygulamadan gerçekten okuyarak denetlenir; izin yoksa seçim ekranı farenin yanında nedenini yazar. Ayarlar'daki izin satırında **Ayarları aç** düğmesi izin verilmişken de durur (yeni uygulama eklemek için).
- İzleme seçiminde vurgu, Evidence öne gelemese de fareyi izler.
- İzleme seçiminde web içerikli uygulamalarda (KeyLab, Tauri gibi WebKit görünümlü uygulamalar) öğeye tıklayınca öğe yerine bütün pencere seçiliyordu: WebKit erişilebilirlik ağacını ilk sorguda kuruyor. Seçici artık uygulamaya ilk dokunuşta ağaç hazır olana kadar kısa süre bekliyor.
- İzlemede Durdur'dan hemen önce yapılan tıklama, döngü o an meşgulse kayıttan düşebiliyordu.
- Uzun kayıtta uygulamanın arka plandaki düzenli bağlantıları bağlantı sınırını doldurup tıklamaya bağlı bağlantıları düşürebiliyordu; tıklamasız kayıtta arka plan işleri özetlenmiyordu.
- İzleme çerçevesi ve paneli, form açılınca (Detay, Durdur sonrası özet) bulunulan masaüstüne geliyor ve Durdur ya da Kaydet'ten sonra da ekranda donmuş halde ("Kaydediliyor 0:17") kalıyordu: pencereyi öne getirme, Evidence'ın bütün pencerelerini (çerçeve ve panel dahil) öne alıyordu; artık yalnız asıl pencereleri getirir.
- İzlemede bölge seçilince kayıt ekranın o köşesinde o an ne varsa onu alıyordu: başka masaüstüne ya da uygulamaya geçince onlar (ve Evidence'ın kendi formu) kayda giriyordu. Bölge artık altındaki pencerenin kendi görüntüsünden kesilir; altında pencere yoksa kullanıcı başka masaüstündeyken örnek alınmaz.
- Seçim ekranında Esc çalışmıyordu (kenarlıksız katman klavyeyi alamıyordu); ⌃⌥E ve ⌃⌥R seçiminde artık Esc ve üstteki Durdur vazgeçirir.
- İzlemede ekranı dolduran bir pencere seçilince Durdur paneli ekranın dışına (Dock altına) düşüyordu; panel artık sığmazsa çerçevenin içinde sağ üst köşede durur ve hep görünür alanda kalır. Panel hiç gizlenmez (yalnız çerçeve, önüne pencere gelince); görünmez saydam pencereler "örtüyor" sayılmaz.
- İzleme çerçevesi ve paneli her pencerenin üstünde duruyordu (izlenen yerin önüne Evidence ya da başka bir pencere gelince de görünüyordu). Artık izlenen pencere öndeyken görünür, önüne başka pencere gelince gizlenir; kayıt sürer.
- İzleme özetinde başlık önerisi, çok satır yazı çıkınca kaydın kendi özet satırını ("… ve 16 satır daha") başlık yapıyordu.
- İzleme çerçevesi ve paneli başka masaüstüne (Space) geçince kullanıcının peşinden geliyordu; artık seçimin yapıldığı masaüstünde kalır.
- İzleme panelindeki "Durdur" açık sistem temasında okunmuyordu (koyu zeminde koyu yazı, çerçevesiz düğme); panel artık her temada koyu görünümle çizilir.
- Proje adı alanı "Keylab" gibi büyük harfli ya da Türkçe karakterli adlarda "İstenilen biçimi kullanın" diye kaydı durduruyordu; ad artık kendiliğinden düzeltilir ("Keylab" → "keylab", "Şifre Kasası" → "sifre-kasasi"). Komut satırı da klasör adından aynı kuralla ad üretir.
- X-ray önizlemesinde, öğe ya da yazı yokken "nullnull" metni görünüyordu.
- `build-app.sh --install`, uygulama kapalıyken "Evidence kapanmadı" diye duruyordu: bir AI oturumunun çalıştırdığı `Evidence mcp` sürecini açık uygulama sanıyordu. Artık yalnız pencereli uygulama sayılır; eski sürümle süren AI bağlantıları ayrıca bildirilir (`/mcp` ile yeniden bağlanın).
- Seçili proje, süzgeç, kaynak ("Sen/AI"), "Görselli" ve hızlı kaydın önerdiği son proje her açılışta sıfırlanıyordu (pencerenin portu her açılışta değişiyor, tarayıcı belleği porta bağlı). Artık depodaki `config.json`'da tutuluyor.
- `evidence link`, git'in yok saymadığı (commit'e girebilecek) yapılandırma dosyası için de uyarır; önceden yalnız takip edilen dosyalar için uyarıyordu (ör. yeni oluşturulan `.claude/settings.local.json`).

## [0.2.0] - 22-12-2026

### Eklendi
- **Global kısayol** (varsayılan ⌃⌥E): uygulama arka plandayken bölge seçimi → pencere öne gelir, yeni bulgu formu görselle açılır. Ayar: `EVIDENCE_HOTKEY` ya da depo kökündeki `config.json` (`{"hotkey": "cmd+shift+e"}`), `off` kapatır. Kenar çubuğunda kısayol ve sürüm gösterilir; kısayol kaydedilemezse nedeni yazar.
- **Menü çubuğu simgesi:** "Bulgu yakala", "Evidence'ı aç", onay bekleyen/aktif sayıları ve "Çık"; onay bekleyen varsa sayısı simgenin yanında. Pencereyi kapatmak (kırmızı düğme, ⌘W) artık uygulamadan çıkmaz: pencere gizlenir, Dock simgesi kalkar, kısayol çalışmaya devam eder. Çıkış: ⌘Q ya da menüden "Çık".
- **İzin rehberi:** ekran kaydı izni uygulamanın kendisinden denetlenir (`CGPreflightScreenCaptureAccess`) ve istenir (`CGRequestScreenCaptureAccess`). İzin yoksa kenar çubuğunda "Ayarları aç" / "Yeniden başlat" kartı çıkar; kısayol ve "Ekrandan seç" seçimi başlatmadan bu karta yönlendirir. Pencere her öne geldiğinde durum yeniden denetlenir.
- **Düzenleme:** başlık, açıklama, beklenen, adımlar ve bağlam ayrıntı panelinden düzenlenir (⌘↵ kaydeder, Esc vazgeçer); görsel eklenir (dosya, pano, ekrandan, ⌘V), kaldırılır ya da düzenlenir. Her değişiklik geçmişe yazılır. Görseller hiç yinelenmeyen adlar alır.
- **Silme ve Çöp:** "Sil" bulguyu çöpe taşır (AI artık görmez); Çöp görünümünden geri alınır ya da onayla kalıcı silinir, "Çöpü boşalt". Silinen numara yeni bulguya verilmez (`.next` sayacı).
- **Arama (⌘F):** başlık, metin, bağlam ve notlarda; Türkçe büyük/küçük harf ve ı/i, İ/i duyarsız, `#12` numarayla eşleşir. MCP `evidence_list` aracına `query` parametresi.
- **Görsel düzenleyici:** **Gizle** (düz renkle tamamen kapatır; token/parola için güvenli olan), **Pikselleştir** (görünümü korur, gizli metin için güvenli değildir) ve **Kutu** (kırmızı vurgu); geri al. Yeni bulguda kaydetmeden önce de kullanılır, böylece gizli bilgi diske hiç yazılmaz. Uygulanınca orijinal dosya silinir.
- Uygulama simgesi (`assets/icon.png`, `scripts/make-icon.swift` ile CoreGraphics'te çizilir); `.app` paketinde ve arayüzde.
- **Kalıcı imza:** `scripts/setup-signing.sh` kendinden imzalı kod imzalama sertifikası üretir; `build-app.sh` varsa onunla imzalar, ekran kaydı izni derlemeler arasında kalır.
- `evidence version` ve arayüzdeki sürüm satırı derlendiği commit'i de gösterir (`0.2.0 (47ac120)`; commit'lenmemiş değişiklikle derlenmişse belirtir).
- Sürüm tek kaynaktan: kökteki `VERSION` ikiliye gömülür; `CHANGELOG` başlığı testle denetlenir.
- Depo biçim sürümü (`store.json`): daha yeni biçimli depo eski sürümle açılmaz.
- `scripts/release.sh`: denetimler (main, temiz ağaç, origin ile eşit, CHANGELOG başlığı, CI yeşil) → `Evidence.app` zip + CGO'suz CLI ikilileri + `SHA256SUMS` → onay → etiket → GitHub Release → yüklenenleri doğrulama; `--dry-run` hiçbir şey yayınlamaz, `--local-ci` GitHub CI yerine yerel CI'ı çalıştırır.
- `scripts/check.sh`: CI denetimlerinin aynısını yerelde çalıştırır, macOS'ta pencereli derlemeyi de denetler.
- `docs/architecture.md`: bileşenler, veri, durum makinesi, sürümleme ve güvenlik.

### Değişti
- CI ikiye ayrıldı: **linux** işi her push ve PR'da asıl kapıdır (JS ve betik sözdizimi denetimi eklendi); **macos** işi yalnız `main`'e push'ta ve bilgi amaçlıdır (GitHub'ın macOS arm64 kapasitesi yetersiz kaldığında iş başlamadan iptal oluyordu).

### Düzeltildi
- `hidden` özniteliği `display` kuralı olan öğelerde (ör. süzgeç düğmeleri) çalışmıyordu.
- `build-app.sh` çıktısı `dist/build.noindex/`'e taşındı ve Launch Services kaydı silinir: derleme kopyası artık kurulu uygulamanın yanında ikinci bir "Evidence" olarak görünmüyor.

## [0.1.0] - 22-12-2026

### Eklendi
- Dosya tabanlı bulgu deposu (bulgu başına klasör, atomik yazma, proje kilidi).
- stdio MCP sunucusu: `evidence_list`, `evidence_get` (görsellerle), `evidence_start`, `evidence_fixed`, `evidence_comment`, `evidence_add`; `bulgulara-bak` prompt'u. AI bulguyu kapatamaz.
- CLI: `init`, `add` (`-snap`, `-clip`, `-i`), `list`, `show`, `verify`, `reopen`, `wontfix`, `note`, `projects`, `ui`, `mcp`, `mcp-config`.
- Masaüstü arayüzü: tokenlı yerel API, gömülü pencere (`-tags webview`), `Evidence.app` betiği.
