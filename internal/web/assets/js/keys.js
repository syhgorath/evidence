// Kısayol kaydı: tuş olayını Go'nun beklediği "ctrl+alt+e" biçimine çevirir. Tuş fiziksel konumdan (e.code)
// okunur; Go tarafındaki ANSI tuş kodları da fiziksel olduğundan Türkçe Q klavyede de aynı tuş eşleşir.
// Saf modül: DOM yok, Node ile test edilir.

const MODS = [['ctrlKey', 'ctrl', '⌃'], ['altKey', 'alt', '⌥'], ['shiftKey', 'shift', '⇧'], ['metaKey', 'cmd', '⌘']];

// keyName: KeyE → e, Digit2 → 2, F5 → f5, Space → space; desteklenmeyen tuş null.
export function keyName(code) {
  let m = /^Key([A-Z])$/.exec(code);
  if (m) return m[1].toLowerCase();
  m = /^Digit([0-9])$/.exec(code);
  if (m) return m[1];
  m = /^F([1-9]|1[0-2])$/.exec(code);
  if (m) return 'f' + m[1];
  return code === 'Space' ? 'space' : null;
}

// specFromEvent: en az bir değiştirici ve desteklenen bir tuş yoksa null (tek tuş her yazımı yakalardı).
export function specFromEvent(e) {
  const key = keyName(e.code);
  const mods = MODS.filter(([prop]) => e[prop]).map(([, name]) => name);
  if (!key || !mods.length) return null;
  return [...mods, key].join('+');
}

// labelFromSpec: "ctrl+alt+e" → "⌃⌥E" (macOS sırası: ⌃⌥⇧⌘).
export function labelFromSpec(spec) {
  if (!spec || spec === 'off') return '';
  const parts = spec.split('+');
  const key = parts.pop();
  const sym = MODS.filter(([, name]) => parts.includes(name)).map(([, , s]) => s).join('');
  return sym + key.toUpperCase();
}
