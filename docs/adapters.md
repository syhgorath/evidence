# Adaptörler: bir uygulamanın içinden Evidence'a kayıt

Dışarıdan x-ray (erişilebilirlik + OCR) her uygulamada çalışır; ama konsol hataları, başarısız istekler, açık ekran
ya da uygulama sürümü gibi **içeriden** bilgileri ancak uygulamanın kendisi verebilir. Adaptör, bu bilgileri
toplayıp Evidence'a yerel HTTP ile gönderen küçük bir parçadır. Evidence'ın koduna bağımlılık gerekmez.

## Bağlanma

Evidence.app açıkken `<depo kökü>/api.json` dosyası vardır (`~/Library/Application Support/evidence/api.json`,
`EVIDENCE_HOME` verilmişse onun altı; izin 0600):

```json
{ "url": "http://127.0.0.1:54123", "token": "…64 hane…", "pid": 1234, "version": "0.2.0 (c680e0e)" }
```

Dosya yoksa ya da bağlantı reddedilirse Evidence açık değildir. Adres ve anahtar her açılışta değişir; her istekte
dosyayı yeniden okuyun. Anahtarı günlüğe yazmayın, tarayıcıya vermeyin: istek uygulamanın **arka ucundan** gitmeli
(tarayıcıdan başka kökene istek CORS ile engellenir, ve anahtar sayfaya sızmamalı).

## İstek

```
POST {url}/api/ingest
Authorization: Bearer {token}
Content-Type: application/json
```

```json
{
  "project": "keylab",
  "source": "keylab",
  "capture": "region",
  "title": "",
  "context": { "app": "KeyLab", "surum": "4.0.16", "ekran": "sunucu: web1 › hardening" },
  "xray": {
    "url": "http://127.0.0.1:8080/#/server/web1",
    "extra": [
      { "title": "Konsol hataları", "lines": ["TypeError: x is undefined (server.js:120)"] },
      { "title": "Başarısız istekler", "lines": ["POST /api/run → 500 (812 ms)"] }
    ]
  }
}
```

| Alan | Anlam |
|---|---|
| `project` | Evidence proje adı (küçük harf, rakam, `.` `_` `-`) |
| `source` | Adaptör adı; x-ray kaynağına eklenir (`macos+keylab`) |
| `capture` | `region` (varsayılan): Evidence bölge seçiciyi açar, görüntü + dışarıdan x-ray alınır. `none`: görüntü alınmaz (`image` ile kendiniz verebilirsiniz) |
| `title`, `context` | Formda önceden dolu gelir (bağlam `anahtar=değer` satırları) |
| `xray` | İçeriden bağlam: `url`, `elements`, `extra` bölümleri (başlık + satırlar). Dışarıdan x-ray ile birleşir; uygulama bilgisi dışarıdan, adres ve bölümler adaptörden önceliklidir |
| `image` | base64 PNG/JPEG (`capture: none` iken) |
| `direct` | `true`: form açılmadan doğrudan kaydedilir (otomasyon). Varsayılan: kullanıcı formda görür, düzenler, kaydeder |

Yanıt: `202` (form akışı başladı; Evidence'ta bölge seçilip form tamamlanır — istek beklemez), `201 {"id"}`
(`direct`), `401` (anahtar), `400` (geçersiz girdi), `503` (Evidence penceresi yok; `direct` kullanın).

## Sınırlar ve gizlilik

Evidence her x-ray'i temizler: en çok 60 öğe, 200 OCR satırı, 10 bölüm × 200 satır; satır 500 karakter.
Token/anahtar/JWT ve `password=`, `Authorization:` gibi değerler maskelenir. Yine de adaptör **göndermeden önce**
gizli bilgiyi çıkarmalıdır: istek gövdeleri, çerezler, başlıklar, form değerleri gönderilmez; adreslerden sorgu
dizesi atılır; sunucu adresi/kullanıcı adı yerine ad kullanılır.
