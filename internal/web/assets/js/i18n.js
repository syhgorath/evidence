// Arayüz dili (TR/EN). Arayüz Türkçe yazılır; İngilizce seçiliyse metin düğümleri ve title/placeholder/aria-label
// öznitelikleri ifade tablosuyla (phrases-en.js) çevrilir. Sonradan eklenen öğeler MutationObserver ile yakalanır,
// böylece modüller metinlerini değiştirmeden İngilizce görünür. translate="no" taşıyan öğelerin içi (kullanıcı
// verisi) ve textarea içeriği hiç çevrilmez. Tercih depodaki config.json'da (/api/lang): localStorage her açılışta
// değişen porta bağlı olduğundan kalıcı değildir. Dil değişince sayfa yeniden yüklenir.

import { api, postJSON, toast } from './core.js';
import { pickLang, translate } from './i18ndata.js';
import { EN } from './phrases-en.js';

const ATTRS = ['title', 'placeholder', 'aria-label'];

let current = 'tr';
export const lang = () => current;

export async function setLang(l) {
  try { await postJSON('/api/lang', { lang: pickLang(l) }); } catch (e) { toast(e.message, true); return; }
  location.reload();
}

export async function initI18n() {
  try { current = pickLang((await api('/api/lang')).lang); } catch { current = 'tr'; }
  document.documentElement.lang = lang();
  if (lang() !== 'en') return;
  apply(document.body);
  new MutationObserver(onMutations).observe(document.body, {
    subtree: true, childList: true, characterData: true, attributes: true, attributeFilter: ATTRS,
  });
}

function onMutations(muts) {
  for (const m of muts) {
    if (m.type === 'characterData') text(m.target);
    else if (m.type === 'attributes') attr(m.target, m.attributeName);
    else m.addedNodes.forEach(apply);
  }
}

// noText: kullanıcı verisi ya da düzenlenen metin.
const noText = (e) => !e || e.closest('[translate="no"], textarea, script, style');

function text(n) {
  if (noText(n.parentElement)) return;
  const t = translate(n.data, EN);
  if (t !== n.data) n.data = t;
}

function attr(e, a) {
  if (e.closest('[translate="no"]')) return;
  const v = e.getAttribute(a);
  if (v == null) return;
  const t = translate(v, EN);
  if (t !== v) e.setAttribute(a, t);
}

function apply(root) {
  if (root.nodeType === Node.TEXT_NODE) { text(root); return; }
  if (root.nodeType !== Node.ELEMENT_NODE) return;
  for (const e of [root, ...root.querySelectorAll('[title], [placeholder], [aria-label]')]) {
    for (const a of ATTRS) if (e.hasAttribute(a)) attr(e, a);
  }
  const w = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
  for (let n = w.nextNode(); n; n = w.nextNode()) text(n);
}
