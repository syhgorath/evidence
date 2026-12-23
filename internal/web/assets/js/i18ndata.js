// Saf çeviri: arayüz metnini ifade tablosuyla çevirir (DOM yok; Node ile test edilir).
// Tablo: { exact: { "Türkçe": "English" }, patterns: [[RegExp, "değiştirme"], ...] }.
// Önce tam eşleşme (baştaki/sondaki boşluk korunur); yoksa kalıplar sırayla uygulanır. Hiçbiri tutmazsa metin olduğu
// gibi kalır: tabloda olmayan metin Türkçe görünür, kullanıcı verisi (tabloda yoksa) değişmez.

export function translate(text, dict) {
  if (!dict || typeof text !== 'string') return text;
  const m = /^(\s*)([\s\S]*?)(\s*)$/.exec(text);
  const core = m[2];
  if (!core) return text;
  const hit = Object.prototype.hasOwnProperty.call(dict.exact, core) ? dict.exact[core] : applyPatterns(core, dict.patterns);
  return hit === null ? text : m[1] + hit + m[3];
}

// applyPatterns: eşleşen her kalıbı uygular; hiçbiri eşleşmezse null.
function applyPatterns(s, patterns) {
  let out = s;
  let hit = false;
  for (const [re, rep] of patterns || []) {
    re.lastIndex = 0;
    if (!re.test(out)) continue;
    re.lastIndex = 0;
    out = out.replace(re, rep);
    hit = true;
  }
  return hit ? out : null;
}

// pickLang: kayıtlı tercih, yoksa Türkçe (arayüzün kaynak dili).
export function pickLang(saved) {
  return saved === 'en' ? 'en' : 'tr';
}

// isSystemNote: Evidence'ın geçmişe kendi yazdığı notlar (store paketi). Bunlar çevrilir; kullanıcının ve AI'ın
// notları çevrilmez.
const SYSTEM_NOTE = /^(oluşturuldu|arşivlendi|arşivden çıkarıldı|çöpten geri alındı|düzenlendi: [a-zçğıöşü]+(, [a-zçğıöşü]+)*|görsel (eklendi|kaldırıldı): \S+|görsel düzenlendi: \S+ → \S+( \([a-zçğıöşü, ]+\))?)$/;
export const isSystemNote = (note) => SYSTEM_NOTE.test(note || '');
