// Arama kuralı (store.Match ile aynı): her sözcük başlık, metin, bağlam, etiket ya da notta geçmeli; #12 numarayla
// eşleşir. Ayrıca liste süzgeçleri ve sıralama. Saf modül: DOM yok, Node ile test edilir.

/* ---------- arama (store.Match ile aynı kural) ---------- */

export const fold = (s) => (s || '').toLocaleLowerCase('tr').replace(/ı/g, 'i');

export function matches(f, query) {
  const words = fold(query).split(/\s+/).filter(Boolean);
  if (!words.length) return true;
  const parts = [f.title, f.description, f.expected, f.steps];
  for (const [k, v] of Object.entries(f.context || {})) parts.push(k + '=' + v);
  for (const e of f.history || []) parts.push(e.note || '');
  parts.push((f.tags || []).join(' '));
  const hay = fold(parts.join('\n'));
  return words.every((w) => {
    const m = /^#(\d+)$/.exec(w);
    if (m) return Number(m[1]) === f.id;
    return hay.includes(w);
  });
}

// passesFilters: kaynak ("", "user", "ai") ve yalnız görselli süzgeci.
export function passesFilters(f, { source = '', imagesOnly = false } = {}) {
  if (source && (f.source || 'user') !== source) return false;
  if (imagesOnly && !(f.images && f.images.length)) return false;
  return true;
}

const RANK = { high: 0, low: 2 };

// sortForList: yüksek öncelik önce, aynı öncelikte en yeni (büyük numara) önce. Yeni dizi döner.
export function sortForList(list) {
  return [...list].sort((a, b) => ((RANK[a.priority] ?? 1) - (RANK[b.priority] ?? 1)) || (b.id - a.id));
}
