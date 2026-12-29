# İzleme modu (MR) — tasarım taslağı

Durum (2026-12-29): **aşama 1** (dışarıdan arayüz), **aşama 2** (dışarıdan arka uç: süreç, ağ, günlük) ve **takip**
(bir işi, ör. GitArc'ta bir PR'ı son haline kadar izlemek) uygulandı; hepsi uçtan uca ve gerileme mutantlarıyla
testli. Aşama 3 (içeriden kayıt) ve tarayıcı eklentisi sonra. Gerçek kullanımda görülenler: "Gerçek GitArc denemeleri".
Kod: `internal/watch` (saf mantık: kayıt, seçim, kimlik, durum), `cmd/evidence/watch_flow.go` (döngü),
`watch_sample.go` (örnekler), `watch_target.go` (hedef, yeniden bulma), `track_darwin.go` / `track_gh.go` (takip
durumu), `watch_darwin.go` (çerçeve, panel), `overlay_darwin.go` + `pick_darwin.go` (seçim ekranı), `probe_*.go`
(süreç gözlemcisi).

## Neden

Ekran görüntüsü ve x-ray tek bir anı gösterir ("röntgen"). Hataların çoğu ise bir süreçtir: düğmeye basılır,
düğme kilitlenir, arka planda iş başlar, bir süre sonra hata çıkar, arayüz bir kart gösterir. Bunu yapay zekâya
sözle anlatmak zordur. İzleme modu bu süreci kaydeder ("MR"): değişiklik anlarının görüntüleri ve bir zaman çizgisi.

## Kararlar (2026-12-23, kullanıcıyla)

| Konu | Karar |
|---|---|
| Yakalayıcılar | İki tane: **standart** (bugünkü, ⌃⌥E) ve **izleme** (ayrı kısayol/düğme). |
| Ne izlenir | Ekranda seçilen bir **öğe** ya da bir **bölge**. Seçim silik bir çerçeve olarak ekranda kalır. |
| Çerçeve neye bağlı | Öğe seçildiyse **o öğeye** (pencere taşınırsa çerçeve de taşınır). Bölge seçildiyse ekrandaki **yerinde sabit**. Kullanıcı başka ekranlara geçse de çerçeve oraya bakmaya devam eder, kullanıcının peşinden dolaşmaz. |
| Ne zaman başlar | **İşlem başlayınca:** çerçeve kurulur ve "hazır" bekler; kayıt, çerçevenin içindeki ilk tıklamayla başlar. |
| Ne zaman biter | Çerçevenin hemen kenarındaki küçük **Durdur** düğmesiyle. |
| Sonuç | Hemen bir **özet** açılır: kareler ve zaman çizgisi satırları ✕ ile çıkarılabilir, açıklama eklenir. Kaydedince projenin bulgularına eklenir; o projenin AI ajanı MCP ile ele alır. |

## Detay ve Durdur (kullanıcı kararı, 2026-12-23)

- **Durdur** her yerde izlemeyi bitirir: seçim ekranında (üstteki şeritte; Esc ve ⌃⌥R de vazgeçirir), hazırda ve
  kayıt sürerken. Kayıt varsa son hali formda açılır: Kaydet = bulgu, Vazgeç = atılır (izleme bitmiştir).
- **Detay** (yalnız kayıt sürerken) izlemeyi bitirmeden o ana kadarkini formda gösterir. Formda **Kaydet** bulguyu
  kaydeder ve izlemeyi bitirir; **Vazgeç** formu kapatır, izleme kaldığı yerden sürer.
- Menü çubuğundaki ✕ ve "İzlemeyi durdur" Durdur'dur.

## Durdurma ve görünürlük (ilk denemeden sonra)

- Durdur üç yoldan: çerçevenin kenarındaki panel, ⌃⌥R'ye ikinci basış, menü çubuğu › "İzlemeyi durdur".
- Menü çubuğu: izleme sürerken simgede kırmızı ⏺; menünün başında "Uygulama › hedef · durum" satırı. Satıra
  tıklayınca izlenen uygulama öne gelir (öğenin penceresi kaldırılır) ve çerçeve üç kez yanıp söner.
- Çerçeve iki tonlu (koyu alt çizgi + açık/kırmızı kesikler): açık ve koyu zeminde görünür. Panelin açık kenarı var.
- Hazır bekleyen (henüz tıklanmamış) izleme 10 dakikada kendiliğinden kapanır.
- Çerçeve ve panel yalnız izlenen pencere öndeyken görünür; önüne başka pencere (Evidence dahil) gelince gizlenir,
  kayıt sürer. (macOS başka uygulamanın penceresinin hemen üstüne dizmeye izin vermiyor: denendi, en öne çıkıyor.)
- Çerçeve ve panel yalnız seçimin yapıldığı masaüstünde (Space) durur; başka masaüstüne geçen kullanıcının peşinden
  gelmez. Menüdeki satır izlenen uygulamaya (ve masaüstüne) götürür.
- Form açılırken (Detay, Durdur sonrası özet) yalnız Evidence'ın asıl pencereleri öne gelir; çerçeve ve panel kendi
  akışlarında kalır. (İlk gerçek GitArc denemesinde hepsi öne geliyordu: Detay'da çerçeve bulunulan masaüstüne
  taşınıyor, Durdur ve Kaydet'ten sonra "Kaydediliyor 0:17" diye donmuş kalıyordu; uçtan uca test bunu denetler.)
- Birden çok çerçeve sonraya bırakıldı (tek kayıt, ortak zaman çizgisi, [A]/[B] kaynak etiketi önerisiyle).

## Aşamalar

1. **Dışarıdan izleme (bu taslak).** Her uygulamada çalışır, uygulamaya hiçbir şey eklenmez. Görüntü, erişilebilirlik
   (öğelerin durumu) ve OCR ile **arayüz** zincirini görür: tıklandı → düğme kilitlendi → yazı değişti → hata kartı çıktı.
2. **Dışarıdan arka uç (yapıldı, 2026-12-24, ilk hedef GitArc):** süreç, ağ ve günlük katmanları; aşağıda
   "Süreç, ağ, günlük". Uygulamaya yine hiçbir şey eklenmez.
3. **İçeriden kayıt (sonra).** Dışarıdan görülemeyen **arka uç** (isteklerin içeriği, fonksiyon/kod konumu, alt
   sürecin çıktısı) için. İzleme başlarken Evidence uygulamaya "kaydet", Durdur'da "ver" der; uygulama yalnız
   o aralıkta kayıt tutar, öncesinde hiçbir şey yapmaz. Paket mi protokol mü sorusu, aşama 1'de Evidence'ın neye
   ihtiyaç duyduğu netleşince yanıtlanacak.

Tarayıcı eklentisi (sonra, kullanıcı kararı 2026-12-24): tarayıcıda çalışan arayüzler için uygulamaya dokunmadan
"içeriden" kayıt: izlenen sekmenin istekleri ve yanıtları, konsol hataları, tıklanan öğenin tam kimliği. Ayrı mod
değil, aynı zaman çizgisine yeni türler. Açık karar ve ayrıntılar: ROADMAP 3.6.

## Aşama 1 akışı

```
İzle kısayolu (öneri ⌃⌥R) ya da menü çubuğu › "İzle…"
  → seçici: fare bir öğenin üstündeyken öğe vurgulanır (tıkla = öğe), sürükle = bölge, Esc = vazgeç
  → silik çerçeve + kenarında küçük panel:  ● Hazır — Başla ya da içine tıklayın   [Başla] [Durdur]
  → çerçeve içinde ilk tıklama:              ● Kaydediliyor 0:07         [Durdur]
  → Durdur → özet penceresi → Kaydet → bulgu
```

## Ne kaydedilir

Kayıt boyunca yaklaşık saniyede 4 kez (250 ms) örnek alınır; **yalnız değişiklikler** saklanır.

| Kaynak | Olay | Örnek |
|---|---|---|
| Fare (çerçeve içi) | tıklama | `TIK  "Merge" düğmesi` |
| Erişilebilirlik (öğe ve alt öğeleri) | etkin/devre dışı, yazı/değer, yeni/kaybolan öğe, odak | `ARAYÜZ  "Merge" devre dışı oldu` · `ARAYÜZ  yeni öğe: "Kuyruk koşusu durdu"` |
| Görüntü | görünür değişiklik → **kare** | `KARE 3` (küçültülmüş farkla eşik; titreşim/imleç yanıp sönmesi sayılmaz) |
| OCR (yalnız karelerde) | yeni çıkan / kaybolan yazı | `YAZI  + "Kuyruk koşusu durdu (blocked)"` |

Zaman çizgisi örneği (AI'a giden biçim):

```
+0.00  TIK     "Merge" (AXButton, PR #380 kartı)                 [kare 1]
+0.02  ARAYÜZ  "Merge" devre dışı · yazı "Kuyrukta…"             [kare 2]
+2.10  YAZI    + "Kuyruk koşusu durdu (blocked)"                  [kare 3]
+2.11  ARAYÜZ  yeni öğe: AXGroup "KRİTİK · İŞLEM HATASI"
+2.15  ARAYÜZ  "Merge" etkin
```

Gizlilik: bugünkü x-ray kuralları aynen geçerli (güvenli alan değerleri alınmaz, yazılar maskelenir). Kayıt yalnız
bellekte tutulur; özet penceresinde kaydedilmezse hiçbir şey diske yazılmaz.

## Özet penceresi

- **Film şeridi:** kareler küçük resim olarak; her birinde ✕ (çıkar) ve ✎ (bugünkü görsel düzenleyici: gizle, işaretle).
  Varsayılan seçim: ilk kare, son kare ve olay olan kareler; en çok 10 (bugünkü bulgu sınırı).
- **Zaman çizgisi:** satırlar; her birinde ✕. Satıra tıklayınca ilgili kare büyür.
- **Başlık** (son hata yazısından öneri), **açıklama**, **proje** (bugünkü hızlı kayıttaki gibi), öncelik/etiket.
- **Kaydet** → bulgu; **Vazgeç** → hiçbir şey kalmaz.

## Bulgu ve MCP

- Görseller: seçilen kareler (`shot-N.png`), zaman çizgisindeki `[kare N]` bunlara işaret eder.
- X-ray'e yeni bölüm: `timeline` (olaylar: göreli zaman, tür, metin, kare). Sınırlar ve maskeleme `SanitizeXRay`'de.
- `evidence_get` özetinde zaman çizgisi metin olarak (yukarıdaki biçim) ve kareler görsel olarak gider.
- Bulgu "izleme" kaynağıyla işaretlenir (listede küçük bir ⏺ rozeti).

## Teknik notlar (macOS)

- **Çerçeve:** kenarlıksız, saydam, tıklamaları geçiren (`ignoresMouseEvents`) üst düzey pencere; Durdur paneli ayrı,
  tıklanabilir küçük bir pencere. İkisi de x-ray'de ve karelerde görünmez (görüntü alınırken dışarıda bırakılır).
- **Öğe modunda görüntü pencereden alınır** (pencere kimliğiyle): üstüne başka pencere gelse ya da kullanıcı başka
  masaüstüne geçse de izlenen pencerenin içi kaydedilir. Pencere küçültülürse kayıt "pencere gizli" olayı yazar.
  **Bölge modunda** da, bölgenin altında bir pencere varsa o pencerenin görüntüsünden kesilir (önce ekrandan
  alınıyordu; kullanıcı başka masaüstüne/uygulamaya geçince onlar kayda giriyordu). Altında pencere yoksa ekrandan
  alınır, kullanıcı çerçevenin masaüstünde değilken örnek alınmaz.
- **Tıklama algılama:** küresel fare izleme; Erişilebilirlik izni gerekir (x-ray zaten istiyor). İzin yoksa kayıt
  ilk görünür değişiklikle başlar.
- **Erişilebilirlik:** öğe alt ağacının (en çok ~60 öğe) durumu her örnekte okunur ve bir öncekiyle karşılaştırılır.
- **Güvenlik sınırları:** en çok 5 dakika (sonra kendiliğinden durur ve özeti açar), en çok 60 kare bellekte.
- **Test:** fark algılama, olay üretimi (öğe ağacı karşılaştırması), zaman çizgisi metni ve kare seçimi saf Go/JS
  modülleri olarak birim testli. Seçimden sonraki akış (`runWatch`) uçtan uca testli
  (`cmd/evidence/watch_e2e_darwin_test.go`, `check.sh`'ta her seferinde): clang ile derlenen ayrı bir hedef
  uygulamanın penceresinde gerçek çerçeve, panel, yakalama ve gözlemciyle; tıklama, Detay, Durdur ve Kaydet
  uygulamadaki giriş noktalarından verilir, her adımda çerçeve/panelin durumu ve forma giden sonuç denetlenir.
  Ekran kaydı izni yoksa atlanır. Elle denenenler: kısayol ve seçim ekranı, masaüstleri arası geçiş, gerçek fare,
  izinler.

## Süreç, ağ, günlük (aşama 2; kullanıcı kararları 2026-12-24)

Kararlar: ilk hedef GitArc; katmanlar süreç, ağ, günlük; **ayrı bir "derin izleme" modu yok**: aynı izleme modu bu
katmanlarla derinleşir, kayıt, çerçeve, özet ve MCP ortak kalır (birini geliştirmek hepsini geliştirir).

Kök süreç: izlenen pencerenin uygulaması; tarayıcıda yerel bir adres açıksa (`http://127.0.0.1:PORT`, x-ray'in
`AXURL`'si) o portu dinleyen süreç (terminalden çalışan GitArc, KeyLab, Evidence). Yalnız kök ve onun alt süreçleri
izlenir; sistemin geri kalanı değil. Root, yeni izin ya da imza yetkisi gerekmez (kullanıcının kendi süreçleri).

| Katman | Nasıl (`cmd/evidence/probe_*.go`) | Zaman çizgisinde |
|---|---|---|
| Süreç | kqueue `EVFILT_PROC` (alt süreç, exec, çıkış kodu; torunlar dahil, birkaç ms'lik `git` de), `KERN_PROCARGS2` | `SÜREÇ  git push … → çıkış 1 (1.2 sn)`; alt süreç girintili |
| Ağ | 100 ms'de bir `proc_pidfdinfo` TCP soketleri; gelen bağlantılar (arayüzün yardımcıya istekleri) atlanır | `AĞ  └ bağlantı: 140.82.121.4:443 (git-remote-https)` |
| Günlük | `log stream --style ndjson`: kök ve o an çalışan alt süreçlerin hata/ciddi hata kayıtları ve uygulamanın paket kimliğiyle başlayan alt sisteminin kayıtları | `GÜNLÜK  gitarc: hata: push reddedildi` |

Tıklamaya bağlama (`internal/watch/procs*.go`): tıklamadan sonraki 10 sn içinde başlayan süreç o tıklamaya bağlanır;
tıklamaya bağlı sürecin alt süreci, pencere dışında başlasa da ona bağlıdır. Hiçbir tıklamaya bağlanamayan süreç ve
bağlantılar (uygulamanın düzenli işleri, ör. "git status") tek satırda özetlenir: `arka plan (tıklamaya bağlı değil):
git status ×12, git fetch ×2 (1 hatalı)`. Kayıtta hiç tıklama yoksa özetlenmez. Günlük satırları her zaman yazılır.
Sınırlar: 80 süreç, 40 bağlantı, 40 günlük satırı; zaman çizgisi en çok 200 olay (aşan son kısaltılır, not düşülür).

Gizlilik: komut satırı ve günlükte token, `Authorization`, `--token X`, `https://kullanıcı:şifre@` maskelenir.

Görülemeyenler (aşama 3'e kalır): isteklerin içeriği (HTTPS), alt sürecin çıktısı (stdout/stderr başlatana gider),
fonksiyon ve kod konumu, tarayıcıdaki sitenin istekleri (tarayıcının sürecinden geçer), 100 ms'den kısa bağlantılar
(süreç biterken son kez okunur, yine de kaçabilir). GitArc kendi mesajlarını sistem günlüğüne yazmıyor (yardımcının
çıktısı Tauri'nin stderr'ine gider); günlük katmanı GitArc'ta şimdilik yalnız sistemin yazdıklarını görür.

## Takip: bir işi son haline kadar izlemek (yapıldı; kullanıcı kararları 2026-12-25)

İstek: GitArc'ta bir kartta "Create PR" → o öğe ve sonra gittiği yer, PR birleşene kadar adım adım izlensin;
kullanıcı hareketleri (tıkladı, bekledi) ve geri dönüşler ("CI sürüyor"dan çıkıp yeniden ona dönmek) yakalansın.

Kararlar: doğruluğun kaynağı **hem ekran hem GitHub** (`gh`, salt okuma); takip **birkaç saat** sürebilir; önce
**GitArc**; her adım uçtan uca testle, bulunan her hata kalıcı testle ve o testin hatayı yakaladığını gösteren
**gerileme mutantıyla** gelir. Ayrı mod yok: izleme modu "takip edilen iş" ve "uzun süre" yeteneği kazanır.

Adımlar (her biri ayrı commit: ee97f20, 3d36edb, a1e74f4, b4fa9a9, c98fe9b):

0. **Gerileme mutantları** (yapıldı; çalıştırıcı `mutants_test.go`, liste `testdata/mutants.txt`): her satır bir hata: dosya, hatayı
   geri getiren değişiklik, onu yakalaması gereken test. Betik uygular, testin düştüğünü doğrular, geri alır. İlk
   satırlar bugüne kadarki düzeltmeler (pencereleri öne getirme filtresi, alt süreç tıklama mirası, arka plan özeti,
   gizli bilgi maskeleri, Durdur/Detay akışı). `check.sh`'a girer; kural `docs/standards.md` ve `AGENTS.md`'ye.
   Hazır mutasyon araçları (gremlins vb.) yeni dış araç: kullanıcıya sorulur.
1. **Seçim** (yapıldı): çerçeve panelinde **Başla** (içine tıklamak da başlatır; kayıt başlayınca yerini Detay
   alır). Seçim ⌘ basılıyken yapılır, bırakınca fare uygulamanındır. Üzerine gelinen öğeyi saran katmanların hepsi çizilir, yolu yazılır; ↑ kapsayıcıya çıkar (aynı dikdörtgenli sarmalayıcılar atlanır), ↓ geri iner, ⌥ tıklama
   öğeyi seçime ekler/çıkarır, tıklama ya da Enter bitirir; öğeler tek uygulamadan. Çoklu seçimde tek çerçeve
   (kapsayan dikdörtgen) öğeler taşındıkça onları izler, seçilen öğeler içinde turuncu işaretli. Mantık
   `internal/watch/pick.go` (sahte ağaçla testli), erişilebilirlik bağdaştırıcısı `axgeom_darwin.go`; gerçek ağaçla
   uçtan uca test `watch_select_darwin_test.go`. Seçim katmanının tuş/fare yapıştırıcısı elle denenir.
2. **Kimlik** (yapıldı): seçilen öğeden yukarı doğru, yazısında (kendisi ve içindekiler) `PR #387` / `#387` ya da
   dal adı (`feat/…`) geçen en küçük kapsayıcı kapsamdır (kart); kimlik, kapsamın rolü, kimliğin kapsamdaki derinliği
   ve seçilen öğelerin rolü ve yazısı saklanır. Öğelerden biri kaybolunca (arayüz yeniden çizildi, kart başka yere
   geçti) saniyede en çok bir kez pencerenin ağacında kimliği taşıyan yazı aranır; oradan yukarı, kapsamın rolündeki
   ve seçilen öğelerin hepsini içeren ilk kapsayıcı kart sayılır (başlık grubu değil), öğeler onun içinde rol ve
   yazılarıyla bulunur; çerçeve oraya geçer, kayda "PR #387 yeni yerinde bulundu" notu düşer. Panelde hedef adı
   kimliktir ("Google Chrome › PR #387"). Erişilebilirlik yoksa kimlik çıkmaz (OCR ile kimlik sonraya). Mantık
   `internal/watch/ident.go` (sahte ağaçla testli; `#3871` `#387` sayılmaz), uçtan uca test kartı yeniden kurar.
3. **Durum** (yapıldı): kartın düğme dışı yazıları (ekran, saniyede bir; "Kuyruktan çıkar" gibi düğme yazıları
   sayılmaz) ve kartta GitHub PR adresi varsa `gh pr view <adres> --json state,mergeStateStatus,statusCheckRollup,
   reviewDecision` (30 sn'de bir) ortak durumlara çevrilir: açık, CI sürüyor, CI düştü, CI iptal, inceleme bekliyor,
   değişiklik istendi, kuyrukta, güncelleniyor, engellendi ("birleştirilemedi"), birleşti, kapandı. Zaman
   çizgisinde `DURUM` satırları: "ekran: açık → CI sürüyor (2 dk sonra)", geri dönüş "⟲ ekran: CI düştü → CI
   sürüyor, 2. kez"; ekran ile GitHub ~2 dk kesintisiz farklı kalırsa "ayrışma: …" (biri ötekinden önce görür; kısa
   fark yazılmaz). Depo klasörü yerine kartın PR adresi kullanılır (GitArc birden çok depo yönetir; Evidence izlerken
   projeyi bilmez); adres yoksa "GitHub durumu okunmuyor" notu. Mantık `internal/watch/state.go`, okuyucu
   `track_gh.go`, bağlantı `track_darwin.go`; uçtan uca test kart yazısını değiştirir, GitHub'ı sahte `gh` oynar.
4. **Uzun süre** (yapıldı): kimlik takip edilirken kayıt kontrol noktalarına geçer: her örnekte ekran görüntüsü
   alınmaz (saatler sürer); kare yalnız durum değişince (her DURUM satırı o anın görüntüsüne bağlanır) ve tıklamada.
   Takipte çerçeve ve görüntü kartı kapsar (durum yazısı seçilen düğmenin dışında olabilir), seçilen öğe içinde
   işaretli. En çok 6 saat; birleşti/kapandı görülünce takip kendiliğinden biter ("takip bitti: birleşti") ve son hal
   formda açılır; 1 saat durum değişmezse kayda not düşer (sormak yerine; Durdur her zaman panelde). Menü çubuğunda
   "PR #387 · CI sürüyor · 1:02:03", panelde "● Takip …". Saatler süren kayıtta uygulamanın düzenli işleri (git status,
   git fetch bağlantıları) tıklama olmasa da arka plan satırında özetlenir; arka plan bağlantıları tıklamaya bağlı
   bağlantıların sınırını doldurmaz.
5. **Uçtan uca test** (yapıldı; adımlarla birlikte geldi): hedef uygulama bir kartın yaşamını oynar (kart yer değiştirir, durum yazısı değişir, geri
   döner) ve sahte `gh` (PATH'te betik, sırayla yanıtlar) GitHub'ı oynar; test durum zincirini, geri dönüşü,
   ayrışmayı ve "birleşti"de bitişi denetler.

Gizlilik: Evidence ağa yalnız takip sırasında ve yalnız kullanıcının `gh` girişiyle, salt okuma komutlarla çıkar:
tek komut `gh pr view <adres> --json …`, adres tam bir GitHub PR adresi olarak doğrulanır, kabuk kullanılmaz; yazma
komutu (`gh pr merge`, `edit`…) hiç çalıştırılmaz (`TestGHArgsReadOnly`, sahte `gh`'nin günlüğü ve mutantla
denetlenir).

## Gerçek GitArc denemeleri (2026-12-29, GitArc.app 0.10.20)

Çalıştığı görülenler: ⌘ basılıyken vurgu, "⬆ Push main" düğmesinin seçilip kaydedilmesi (push'un `git`/`gh` komutları
zaman çizgisinde), Durdur'dan sonra Evidence penceresinin arkadaki yerine dönmesi, listedeki süreler.

Bulunup düzeltilenler: "✓ #216 feat/…" yazısında numaranın atlanması, erken Başla'da karesiz takip kaydı, gizli
pencerenin Dock'tan gelmemesi, kapsamın yazıda (68×6) kalması, başlığın seçilen öğeyi kaybetmesi (hepsinin mutantı var).

GitArc'ın tuvalinde kart erişilebilirlik ağacında yoktur: bütün kartların yazı ve düğmeleri tek grubun çocuklarıdır.
Kart bu yüzden numarayı taşıyan çocuktan başlayıp başka numaraya ya da boşluğa kadar süren dizidir
(`internal/watch/card.go`).

Açık kalanlar:

- **PR kartında takip kurulu GitArc'ta düzeltmelerden sonra denenmedi.** Panelde "#216" gibi bir numara görünmeli,
  Başla'dan sonra çerçeve kartın tamamını sarmalı. (GitArc'ın kart HTML'i ayrı bir pencerede denendi: her öğe kendi
  kartını buluyor.)
- **Birleşmiş kart ("✓ #216") durum yazısı taşımaz:** ekrandan durum okunmaz.
- **"⇄ Cross-PR #12" uyarısı olan açık kartta** uyarıdan sonraki düğmeler #12'ye ait sanılır; kesin çözüm GitArc'ın
  kartlara `role="group"` ve ad vermesi.
- **GitHub durumu okunmaz:** GitArc kartlarında PR adresi yok; adresin eklenmesi GitArc'ta ayrı iş.

Erişilebilirlik izni macOS 27'de hedef uygulama başına verilir; öğe seçilemiyorsa önce o uygulamanın iznine bakın.

## Açık sorular

1. İzleme kısayolu: ⌃⌥R uygun mu?
2. 10 kare sınırı izleme bulguları için yetiyor mu, yoksa izleme bulgularında 20'ye mi çıkalım?
3. Aynı anda tek izleme mi (öneri: evet), yoksa birden çok çerçeve mi?
