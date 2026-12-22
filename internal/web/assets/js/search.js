// Arama kuralı (store.Match ile aynı): her sözcük başlık, metin, bağlam ya da notta geçmeli; #12 numarayla eşleşir.

/* ---------- arama (store.Match ile aynı kural) ---------- */

export const fold = (s) => (s || '').toLocaleLowerCase('tr').replace(/ı/g, 'i');

export function matches(f, query) {
  const words = fold(query).split(/\s+/).filter(Boolean);
  if (!words.length) return true;
  const parts = [f.title, f.description, f.expected, f.steps];
  for (const [k, v] of Object.entries(f.context || {})) parts.push(k + '=' + v);
  for (const e of f.history || []) parts.push(e.note || '');
  const hay = fold(parts.join('\n'));
  return words.every((w) => {
    const m = /^#(\d+)$/.exec(w);
    if (m) return Number(m[1]) === f.id;
    return hay.includes(w);
  });
}
