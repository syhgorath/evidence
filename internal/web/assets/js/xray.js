// X-ray görünümü: yeni bulgu formunda önizleme (parça seçimiyle) ve ayrıntıda kart.

import { $, el, state } from './core.js';
import { TL_KINDS, describeElem, metaLines, tlTime } from './xraydata.js';

function metaTable(x) {
  const rows = metaLines(x);
  return rows.length ? el('table', { class: 'ctx' }, ...rows.map(([k, v]) => el('tr', {}, el('td', {}, k), el('td', { translate: 'no' }, v)))) : null;
}

function elemList(x) {
  return el('ul', { class: 'xr-elems', translate: 'no' }, ...(x.elements || []).map((e) => el('li', {}, el('code', {}, describeElem(e)))));
}

function textBlock(x) {
  return el('pre', { class: 'xr-text', translate: 'no' }, (x.text || []).join('\n'));
}

// timelineList: izleme kaydının satırları. shotNo(e): satırın gösterdiği görsel numarası (yoksa 0);
// onRemove verilirse her satırda ✕ (kaydetmeden önce çıkarmak için).
function timelineList(x, shotNo, onRemove) {
  return el('ol', { class: 'xr-timeline' }, ...x.timeline.map((e, i) => {
    const n = shotNo(e);
    return el('li', {},
      el('span', { class: 'tl-t' }, tlTime(e.t)),
      el('span', { class: 'tl-k tl-' + e.kind }, TL_KINDS[e.kind] || e.kind),
      el('span', { class: 'tl-x' + (e.depth ? ' tl-d' + e.depth : ''), translate: 'no' },
        e.depth ? el('span', { class: 'tl-tree' }, '└ ') : null, e.text || ''),
      n ? el('span', { class: 'tl-shot', title: 'Görsel' }, '🖼 ' + n) : null,
      onRemove ? el('button', { type: 'button', class: 'icon tl-rm', title: 'Satırı çıkar', onclick: () => onRemove(i) }, '✕') : null);
  }));
}

// formShotNo: formdaki görsellerin güncel sırasına göre (çıkarılan karenin satırı görselsiz görünür).
const formShotNo = (e) => (e.shot ? state.shots.findIndex((s) => s.frame === e.shot) + 1 : 0);

// setXRay: yeni bulgu formuna yakalamanın x-ray'ini koyar (null: kaldırır).
export function setXRay(x) {
  state.xray = x || null;
  state.xrayPick = { meta: true, elements: true, text: true, timeline: true };
  renderPreview();
}

function pickBox(key, label) {
  return el('label', { class: 'check' },
    el('input', { type: 'checkbox', checked: state.xrayPick[key], onchange: (e) => { state.xrayPick[key] = e.target.checked; } }),
    ' ' + label);
}

// renderPreview: kaydetmeden önce neyin ekleneceği; işareti kaldırılan parça kaydedilmez.
export function renderPreview() {
  const box = $('#xray-box');
  const x = state.xray;
  box.hidden = !x;
  if (!x) return;
  const nEl = (x.elements || []).length, nTx = (x.text || []).length, nTl = (x.timeline || []).length;
  $('#xray-summary').textContent = `X-ray: ${[x.app && x.app.name, nTl && `${nTl} olay`, nEl && `${nEl} öğe`, nTx && `${nTx} satır yazı`].filter(Boolean).join(' · ') || 'bilgi'}`;
  if (nTl) $('#xray-box').open = true; // izleme: özet hemen görünsün
  // replaceChildren null'u "null" metni olarak yazar (el() gibi atlamaz): boş parçalar süzülür
  $('#xray-view').replaceChildren(...[
    el('p', { class: 'muted' }, 'Ekran görüntüsünün altındaki yapı; AI hatanın yerini bununla bulur. Gizli görünen değerler maskelendi. İstemediğinizin işaretini kaldırın.'),
    el('div', { class: 'xr-picks' },
      nTl ? pickBox('timeline', `Zaman çizgisi (${nTl})`) : null,
      metaLines(x).length ? pickBox('meta', 'Uygulama, pencere, adres') : null,
      nEl ? pickBox('elements', `Arayüz öğeleri (${nEl})`) : null,
      nTx ? pickBox('text', `Görüntüdeki yazılar (${nTx})`) : null),
    nTl ? timelineList(x, formShotNo, (i) => { x.timeline.splice(i, 1); renderPreview(); }) : null,
    metaTable(x), nEl ? elemList(x) : null, nTx ? textBlock(x) : null,
    nEl ? null : el('p', { class: 'muted' }, 'Arayüz öğeleri için Erişilebilirlik izni gerekir (Ayarlar).'),
  ].filter(Boolean));
}

// xrayCard: bulgu ayrıntısındaki açılır kart.
export function xrayCard(f) {
  const x = f.xray;
  if (!x) return null;
  return el('details', { class: 'card xr-card' },
    el('summary', {}, el('h3', {}, 'X-ray'), ' ', el('span', { class: 'muted' },
      [x.app && x.app.name, x.timeline && `${x.timeline.length} olay`, x.elements && `${x.elements.length} öğe`, x.text && `${x.text.length} satır`].filter(Boolean).join(' · '))),
    x.timeline && x.timeline.length ? timelineList(x, (e) => e.shot || 0) : null,
    metaTable(x),
    x.elements && x.elements.length ? elemList(x) : null,
    x.text && x.text.length ? textBlock(x) : null,
    ...(x.extra || []).map((ex) => el('div', { translate: 'no' }, el('h3', {}, ex.title), el('pre', { class: 'xr-text' }, ex.lines.join('\n')))),
  );
}
