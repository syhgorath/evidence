// Ortak durum, DOM ve API yardımcıları, bildirim ve onay penceresi, biçimlendirme.

export const STATUS = {
  open: 'Açık',
  in_progress: 'Çalışılıyor',
  fixed: 'Düzeltildi',
  verified: 'Doğrulandı',
  wontfix: 'Yapılmayacak',
};

export const state = {
  projects: [],
  // project, filter, source, imagesOnly, lastProject: açılışta loadPrefs() depodan (config.json) doldurur
  project: '',
  filter: 'active',
  lastProject: '', // hızlı kayıt formunun önerdiği son proje
  view: 'project', // project | trash
  query: '',
  list: [],
  trash: [],
  selected: null, // bulgu no
  detail: null,
  editing: false, // ayrıntıda düzenleme formu açık
  shots: [], // yeni bulgu formundaki görseller: {blob, url}
  perm: { screen: 'unknown' }, // ekran kaydı izni (/api/permission)
  source: '', // kaynak süzgeci: '' | user | ai
  imagesOnly: false,
  quick: null, // kısayolla açılan hızlı kayıt: { returnAfter }
  liveWatch: false, // form izlemenin Detay'ından açıldı (izleme sürüyor)
  xray: null, // yeni bulgu formundaki yakalamanın x-ray'i
  xrayPick: { meta: true, elements: true, text: true, timeline: true },
};

export const $ = (sel, root = document) => root.querySelector(sel);

// el: güvenli DOM kurucu (metin her zaman textContent ile girer).
export function el(tag, attrs = {}, ...kids) {
  const n = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (v == null || v === false) continue;
    if (k === 'class') n.className = v;
    else if (k === 'value') n.value = v;
    else if (k.startsWith('on')) n.addEventListener(k.slice(2), v);
    else n.setAttribute(k, v === true ? '' : v);
  }
  for (const k of kids.flat()) {
    if (k == null || k === false) continue;
    n.append(k instanceof Node ? k : document.createTextNode(String(k)));
  }
  return n;
}

export async function api(path, opts = {}) {
  const r = await fetch(path, { credentials: 'same-origin', ...opts });
  const ct = r.headers.get('content-type') || '';
  if (!r.ok) {
    let msg = r.status + ' ' + r.statusText;
    if (ct.includes('json')) { try { msg = (await r.json()).error || msg; } catch {} }
    else { try { msg = (await r.text()).trim() || msg; } catch {} }
    const e = new Error(msg); e.status = r.status; throw e;
  }
  if (ct.includes('json')) return r.json();
  return r.blob();
}

export const postJSON = (path, body) => api(path, {
  method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body),
});

let toastTimer;
export function toast(msg, bad = false) {
  const t = $('#toast');
  t.textContent = msg;
  t.className = 'toast' + (bad ? ' bad' : '');
  t.hidden = false;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { t.hidden = true; }, bad ? 6000 : 2500);
}

// confirmDialog: WKWebView'de window.confirm çalışmadığı için kendi onay penceremiz.
export function confirmDialog({ title, text = '', ok = 'Tamam', danger = false }) {
  const dlg = $('#dlg-confirm');
  $('#confirm-title').textContent = title;
  $('#confirm-text').textContent = text;
  const yes = $('#confirm-yes');
  yes.textContent = ok;
  yes.className = 'btn primary' + (danger ? ' danger' : '');
  dlg.returnValue = '';
  dlg.showModal();
  (danger ? $('#confirm-no') : yes).focus();
  return new Promise((resolve) => {
    dlg.addEventListener('close', () => resolve(dlg.returnValue === 'yes'), { once: true });
  });
}

export function fmtTime(s) {
  const d = new Date(s);
  const pad = (n) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

export function ago(s) {
  const sec = Math.max(0, (Date.now() - new Date(s).getTime()) / 1000);
  if (sec < 60) return 'şimdi';
  if (sec < 3600) return Math.floor(sec / 60) + ' dk önce';
  if (sec < 86400) return Math.floor(sec / 3600) + ' sa önce';
  if (sec < 86400 * 30) return Math.floor(sec / 86400) + ' gün önce';
  return fmtTime(s).slice(0, 10);
}

export const pill = (st) => el('span', { class: 'pill ' + st }, STATUS[st] || st);
export const imgURL = (f, name) =>
  `/api/image?project=${encodeURIComponent(f.project)}&id=${f.id}&name=${encodeURIComponent(name)}`;


export function parseContext(text) {
  const out = {};
  for (const line of text.split('\n')) {
    const t = line.trim();
    if (!t) continue;
    const i = t.indexOf('=');
    if (i <= 0) throw new Error(`Bağlam satırı anahtar=değer olmalı: "${t}"`);
    out[t.slice(0, i).trim()] = t.slice(i + 1).trim();
  }
  return out;
}

export function contextText(ctx) {
  return Object.entries(ctx || {}).sort().map(([k, v]) => `${k}=${v}`).join('\n');
}

// promptDialog: WKWebView'de window.prompt çalışmadığı için tek satırlık giriş penceresi. Vazgeçilirse null.
export function promptDialog({ title, placeholder = '', ok = 'Tamam' }) {
  const dlg = $('#dlg-prompt');
  $('#prompt-title').textContent = title;
  const input = $('#prompt-input');
  input.value = '';
  input.placeholder = placeholder;
  $('#prompt-yes').textContent = ok;
  dlg.returnValue = '';
  // Enter "Tamam" demek: aksi halde form, sıradaki ilk düğmeyle (Vazgeç) gönderilir.
  input.onkeydown = (e) => { if (e.key === 'Enter') { e.preventDefault(); dlg.close('yes'); } };
  dlg.showModal();
  input.focus();
  return new Promise((resolve) => {
    dlg.addEventListener('close', () => resolve(dlg.returnValue === 'yes' && input.value.trim() ? input.value.trim() : null), { once: true });
  });
}

// loadPrefs / savePref: hatırlanan seçimler depodaki config.json'da (/api/prefs). localStorage kullanılmaz: pencerenin
// adresi her açılışta başka porttadır, localStorage da porta bağlıdır; seçimler her açılışta sıfırlanıyordu.
export async function loadPrefs() {
  let p = {};
  try { p = await api('/api/prefs'); } catch { /* varsayılanlarla aç */ }
  state.project = p.project || '';
  state.filter = p.filter || 'active';
  state.source = p.source || '';
  state.imagesOnly = p.imagesOnly === '1';
  state.lastProject = p.lastProject || '';
}

export function savePref(key, value) {
  postJSON('/api/prefs', { key, value: String(value) }).catch((e) => toast(e.message, true));
}
