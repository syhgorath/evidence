// Proje adı: yazılan ya da klasör adından geçerli ad (Go store.SlugFromName ile aynı kural; aynı örneklerle test).
// Saf modül: DOM yok, Node ile test edilir.

const TR = { ç: 'c', Ç: 'c', ğ: 'g', Ğ: 'g', ı: 'i', I: 'i', İ: 'i', ö: 'o', Ö: 'o', ş: 's', Ş: 's', ü: 'u', Ü: 'u' };

// slug: "KeyLab" → "keylab", "Şifre Yöneticisi" → "sifre-yoneticisi", "My App!" → "my-app"; en çok 40 karakter.
export function slug(name) {
  let s = String(name || '').trim().replace(/[çÇğĞıIİöÖşŞüÜ]/g, (c) => TR[c]).toLowerCase();
  s = s.replace(/[^a-z0-9._-]+/g, '-').replace(/^[-._]+|[-._]+$/g, '');
  if (s.length > 40) s = s.slice(0, 40).replace(/[-._]+$/, '');
  return s;
}

// folderName: yolun son parçası ("/Users/z/Developer/GitArc/" → "GitArc").
export function folderName(path) {
  const parts = String(path || '').replace(/[\\/]+$/, '').split(/[\\/]/);
  return parts[parts.length - 1] || '';
}
