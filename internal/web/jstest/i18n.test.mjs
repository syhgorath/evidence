import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import { isSystemNote, pickLang, translate } from '../assets/js/i18ndata.js';
import { EN } from '../assets/js/phrases-en.js';

// known: tabloda (aynen kalan "Normal" gibi ifadeler dahil) ya da bir kalıpla çevriliyor.
const known = (t) => Object.hasOwn(EN.exact, t.trim()) || translate(t, EN) !== t;

test('translate: tam eşleşme, boşluk korunur', () => {
  assert.equal(translate('Kaydet', EN), 'Save');
  assert.equal(translate('  Vazgeç\n', EN), '  Cancel\n');
  assert.equal(translate('', EN), '');
  assert.equal(translate('   ', EN), '   ');
});

test('translate: tabloda olmayan metin (kullanıcı verisi) değişmez', () => {
  for (const s of ['Başlık taşıyor', 'demo', 'keylab', '#ui', 'constructor', 'toString', '__proto__']) {
    assert.equal(translate(s, EN), s);
  }
});

test('translate: kalıplar sayıları ve adları korur', () => {
  assert.equal(translate('5 dk önce', EN), '5 min ago');
  assert.equal(translate('3 aktif, 1 onay bekliyor, toplam 9', EN), '3 active, 1 awaiting verification, 9 total');
  assert.equal(translate('keylab #12 kaydedildi', EN), 'keylab #12 saved');
  assert.equal(translate('#7 · keylab · AI kaydetti · 2026-12-23 10:00', EN), '#7 · keylab · recorded by AI · 2026-12-23 10:00');
  assert.equal(translate('"Kaydet bozuk"\nÇöpten geri alabilirsiniz. AI artık bu bulguyu görmez.', EN),
    '"Kaydet bozuk"\nYou can restore it from the trash. The AI will no longer see this finding.');
  assert.equal(translate('X-ray: Safari · 12 öğe · 3 satır yazı', EN), 'X-ray: Safari · 12 elements · 3 lines of text');
  assert.equal(translate('2 bulgu, 0 görsel, 807 B', EN), '2 findings, 0 images, 807 B');
  assert.equal(translate('2 bulgu, 1 görsel, 4.2 KB; çöpte 1 bulgu, 600 B', EN), '2 findings, 1 images, 4.2 KB; 1 in trash, 600 B');
  assert.equal(translate('geçersiz girdi: başlık gerekli', EN), 'invalid input: a title is required');
});

test('pickLang: yalnız en ya da tr', () => {
  assert.equal(pickLang('en'), 'en');
  assert.equal(pickLang(null), 'tr');
  assert.equal(pickLang('de'), 'tr');
});

// Kapsam: index.html'deki her metin ve öznitelik tabloda olmalı (yeni metin eklenince unutulmasın).
test('index.html metinlerinin hepsi çevrilir', () => {
  const html = readFileSync(new URL('../assets/index.html', import.meta.url), 'utf8')
    .replace(/<script[\s\S]*?<\/script>|<style[\s\S]*?<\/style>/g, '');
  const texts = [...html.matchAll(/>([^<]+)</g)].map((m) => m[1].trim())
    .concat([...html.matchAll(/(?:title|placeholder|aria-label)="([^"]+)"/g)].map((m) => m[1]));
  const missing = texts.filter((t) => /[A-Za-zÇĞİÖŞÜçğıöşü]{2}/.test(t) && !/^(Evidence|AI|X-ray|keylab|gitarc)$/.test(t))
    .filter((t) => !known(t));
  assert.deepEqual([...new Set(missing)], []);
});

// Kapsam: JS'teki düz Türkçe dizgeler ('…' içinde Türkçe harf) tabloda olmalı. Şablon dizgeleri kalıplarla çevrilir.
test('JS modüllerindeki Türkçe dizgeler tabloda', () => {
  const dir = new URL('../assets/js/', import.meta.url);
  const skip = new Set(['phrases-en.js', 'i18ndata.js', 'i18n.js', 'xraydata.js', 'search.js', 'editor.js']);
  const missing = [];
  for (const f of readdirSync(dir).filter((n) => n.endsWith('.js') && !skip.has(n))) {
    const src = readFileSync(new URL(f, dir), 'utf8').split('\n').filter((l) => !l.trim().startsWith('//')).map((l) => l.replace(/ \/\/ .*$/, '')).join('\n');
    for (const [, s] of src.matchAll(/'((?:[^'\\\n]|\\.)*[çğıöşüÇĞİÖŞÜ](?:[^'\\\n]|\\.)*)'/g)) {
      const str = s.replace(/\\'/g, "'");
      const fragment = str !== str.trim() || str.includes('${'); // ' dk önce', 'Öncelik: ' gibi parçalar kalıpla çevrilir
      if (!known(str) && !fragment) missing.push(`${f}: ${str}`);
    }
  }
  assert.deepEqual(missing, []);
});

test('sistem notları tanınır ve çevrilir; kullanıcı notları sistem notu sayılmaz', () => {
  const cases = {
    'oluşturuldu': 'created',
    'düzenlendi: başlık, öncelik, etiketler': 'edited: title, priority, tags',
    'görsel eklendi: shot-2.png': 'image added: shot-2.png',
    'görsel düzenlendi: shot-1.png → shot-3.png (gizleme, işaretleme)': 'image edited: shot-1.png → shot-3.png (redaction, annotation)',
    'çöpten geri alındı': 'restored from the trash',
  };
  for (const [tr, en] of Object.entries(cases)) {
    assert.ok(isSystemNote(tr), tr);
    assert.equal(translate(tr, EN), en);
  }
  for (const n of ['AI deneme notu: Kaydet bozuk', 'düzenlendi ama hâlâ bozuk', 'Oluşturuldu sanıyordum', '']) {
    assert.ok(!isSystemNote(n), n);
  }
});

test('sürüm satırı', () => {
  assert.equal(translate("v0.2.0 (f5386f4, commit'lenmemiş değişiklikli)", EN), 'v0.2.0 (f5386f4, uncommitted changes)');
});

test('kısayol satırı: Go hata metniyle birlikte', () => {
  assert.equal(translate('Kısayol çalışmıyor: global kısayol yalnız pencereli uygulamada (Evidence.app)', EN),
    'Shortcut not working: the global shortcut only works in the windowed app (Evidence.app)');
});

// Şablon dizgeler (`…${x}…`) tam eşleşmeyle değil kalıpla çevrilir: her şablonun örnek çıktısı burada.
// Yeni bir Türkçe şablon eklenince buraya da bir örnek ekleyin.
test('şablon metinlerin örnek çıktıları çevrilir', () => {
  const samples = [
    'Bağlam satırı anahtar=değer olmalı: "x"', '#3 çöpe taşınsın mı?', '#3 çöpe taşındı', '#3 düzenleniyor', '#3 kaydedildi',
    '#3 → Doğrulandı', 'keylab #3 kaydedildi', 'keylab #3 geri alındı', 'keylab #3 kalıcı silinsin mi?',
    '"Başlık" ve 2 görseli diskten silinir. Bu geri alınamaz.', 'Çöpteki 4 bulgu kalıcı silinsin mi?', '4 bulgu kalıcı silindi',
    'keylab: kapanmış bulgular arşivlensin mi?', '5 bulgu arşivlendi', '#3 Markdown olarak kopyalandı', '#3 arşivlendi',
    '#3 arşivden çıkarıldı', 'Yeniden adlandırıldı. bağlı klasörde .evidence.json yok; AI bu klasörde projeyi klasör adından bulur', 'Yeniden adlandırıldı. /a/.evidence.json başka bir projeyi gösteriyor (x); değiştirilmedi', 'Yeniden adlandırıldı; /a/.evidence.json güncellendi',
    'Kısayol: ⌃⌥E', '⚠ 2 AI bağlantısı eski sürümde', 'Arayüz öğeleri (4)', 'Görüntüdeki yazılar (9)',
    'Safari · 4 öğe · 9 satır', '3 bulgu, 1 görsel, 2.0 KB', '"gitarc" projesi eklendi',
    '"gitarc" adlı proje zaten var; başka bir ad yazın ya da kenar çubuğundan seçin.',
  ];
  for (const s of samples) {
    const out = translate(s, EN);
    assert.ok(!/[çğıöşüÇĞİÖŞÜ]|\b(bulgu|görsel|kaydedildi|silindi|öğe|satır)\b/.test(out.replace(/"Başlık"|Safari/g, '')), `${s} → ${out}`);
  }
  assert.equal(translate('#3 → Doğrulandı', EN), '#3 → Verified');
});

test('izleme metinleri', () => {
  assert.equal(translate('Zaman çizgisi (7)', EN), 'Timeline (7)');
  assert.equal(translate('X-ray: Safari · 7 olay · 4 öğe', EN), 'X-ray: Safari · 7 events · 4 elements');
  assert.equal(translate('ARAYÜZ', EN), 'UI');
});
