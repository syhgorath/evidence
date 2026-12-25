# Evidence — yapay zekâ ajanları için çalışma kuralları

Bu repoda değişiklik yapan her ajan (Claude Code, Codex, Cursor…) bu kurallara uyar.

1. **Her değişiklikten sonra `scripts/check.sh` çalıştırın ve geçirin.** Kalite kapısı (`quality_test.go`) dosya ve
   fonksiyon boyutu, karmaşıklık, paket katmanları, dış bağımlılık, arayüz güvenliği ve API oturumu kurallarını
   denetler. Kurallar ve gerekçeleri: [docs/standards.md](docs/standards.md).
2. **Sınır aşılırsa sınırı yükseltmeyin, kodu bölün.** `quality_test.go`'daki bir değeri değiştirmek ancak kullanıcı
   onayıyla ve gerekçesi yazılarak olur.
3. Yeni Go paketi → `allowedImports`'a katmanını yazın. Yeni dış bağımlılık → kullanıcıya sorun.
4. Yeni `/api/` ucu → `s.auth(...)` arkasında, durum değiştiriyorsa `POST`; `routes_test.go` bunu denetler.
5. Arayüz metni `el()`/`textContent` ile; `innerHTML` yok. Saf hesap gerekiyorsa DOM'suz bir modüle koyup
   `internal/web/jstest/` altında `node --test` ile test edin.
6. Davranış değişikliği testle gelir; düzeltmeyi, düzeltme kapalıyken düşen bir testle kanıtlayın. Her hata
   düzeltmesi `testdata/mutants.txt`'e bir **gerileme mutantı** ekler (hatayı geri getiren değişiklik + onu yakalayan
   test); `check.sh` mutantın yakalandığını denetler. Biçim ve gerekçe: [docs/standards.md](docs/standards.md).
7. Kullanıcıya görünen değişiklik `CHANGELOG.md` `[Unreleased]` altına yazılır.
8. Mimari: [docs/architecture.md](docs/architecture.md). Yol haritası: [ROADMAP.md](ROADMAP.md).
