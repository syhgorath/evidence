// Zaman yazıları: "34 dk önce" ve açık duran sayfada eskimemesi. Saf: içe aktarma ve belge erişimi yok.

export function fmtTime(s) {
  const d = new Date(s);
  const pad = (n) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

export function ago(s, now = Date.now()) {
  const sec = Math.max(0, (now - new Date(s).getTime()) / 1000);
  if (sec < 60) return 'şimdi';
  if (sec < 3600) return Math.floor(sec / 60) + ' dk önce';
  if (sec < 86400) return Math.floor(sec / 3600) + ' sa önce';
  if (sec < 86400 * 30) return Math.floor(sec / 86400) + ' gün önce';
  return fmtTime(s).slice(0, 10);
}

// refreshAgo: data-ago taşıyan öğelerin yazısını şimdiye göre yeniler, değişmeyene dokunmaz. Son yazılan metin
// data-ago-text'tedir: ekrandaki yazı çevrilmiş olabilir (i18n.js), onunla karşılaştırılmaz.
export function refreshAgo(nodes, now = Date.now()) {
  for (const n of nodes) {
    const text = (n.dataset.agoPrefix || '') + ago(n.dataset.ago, now);
    if (text === n.dataset.agoText) continue;
    n.dataset.agoText = text;
    n.textContent = text;
  }
}
