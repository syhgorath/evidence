// Öncelik rozeti, etiket çipleri ve panoya kopyalama (Markdown dışa aktarma).

import { api, el, state, toast } from './core.js';

const PRIORITY = { high: 'Yüksek', low: 'Düşük' };

// priorityBadge: normal öncelikte hiçbir şey göstermez.
export function priorityBadge(p) {
  if (!PRIORITY[p]) return null;
  return el('span', { class: 'prio ' + p, title: 'Öncelik: ' + PRIORITY[p] }, p === 'high' ? '▲ Yüksek' : '▼ Düşük');
}

// tagChips: etikete tıklayınca o etiketle arama yapılır (onPick verilirse).
export function tagChips(tags, onPick) {
  return (tags || []).map((t) => el(onPick ? 'button' : 'span', {
    class: 'tag', type: onPick ? 'button' : null, title: onPick ? `"${t}" etiketiyle ara` : null,
    onclick: onPick ? (e) => { e.stopPropagation(); onPick(t); } : null,
  }, '#' + t));
}

// copyText: panoya yazar; Clipboard API olmazsa geçici metin alanıyla dener.
export async function copyText(text) {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    const ta = el('textarea', { class: 'offscreen', readonly: true, value: text });
    document.body.append(ta);
    ta.select();
    const ok = document.execCommand('copy');
    ta.remove();
    return ok;
  }
}

// copyMarkdown: sunucudan Markdown'ı alıp panoya kopyalar.
export async function copyMarkdown(query, what) {
  try {
    const r = await fetch('/api/export?' + new URLSearchParams(query), { credentials: 'same-origin' });
    if (!r.ok) throw new Error((await r.json().catch(() => ({}))).error || r.statusText);
    const md = await r.text();
    toast((await copyText(md)) ? `${what} Markdown olarak kopyalandı` : 'Kopyalanamadı', false);
  } catch (e) { toast(e.message, true); }
}

export async function setArchived(f, archived) {
  try {
    await api('/api/finding/archive', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ project: f.project, id: f.id, archived }),
    });
    toast(archived ? `#${f.id} arşivlendi` : `#${f.id} arşivden çıkarıldı`);
    return true;
  } catch (e) { toast(e.message, true); return false; }
}

// searchTag: etiketi arama kutusuna yazar.
export function searchTag(tag) {
  const box = document.getElementById('search');
  box.value = tag;
  state.query = tag;
  box.dispatchEvent(new Event('input'));
}
