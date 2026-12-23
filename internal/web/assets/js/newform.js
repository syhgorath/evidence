// Yeni bulgu formu: görsel toplama (yapıştır, sürükle, pano, ekrandan), kaydetme.

import { $, api, el, parseContext, postJSON, savePref, state, toast } from './core.js';
import { openImageEditor } from './editor.js';
import { refresh } from './refresh.js';
import { renderPreview, setXRay } from './xray.js';
import { pickXRay } from './xraydata.js';
import { slug } from './slug.js';

/* ---------- yeni bulgu ---------- */

// openNew: opts.quick (kısayolla): son kullanılan proje seçilir, opts.app bağlama yazılır, opts.returnAfter ise
// form kapanınca (kayıt ya da vazgeç) pencere yeniden gizlenir ve odak önceki uygulamaya döner.
export function openNew(opts = {}) {
  const form = $('#form-new');
  form.reset();
  clearShots();
  $('#new-err').hidden = true;
  state.quick = opts.quick ? { returnAfter: !!opts.returnAfter } : null;
  form.project.value = opts.project || (opts.quick && state.lastProject) || state.project || '';
  if (opts.title) form.title.value = opts.title;
  // bağlam: ön plandaki uygulama ve adaptörün gönderdikleri (anahtar=değer satırları)
  const ctx = { ...(opts.app ? { app: opts.app } : {}), ...(opts.context || {}) };
  form.context.value = Object.entries(ctx).map(([k, v]) => `${k}=${v}`).join('\n');
  if (form.context.value) form.querySelector('details.more').open = true;
  setXRay(null);
  $('#dlg-new').showModal();
  (form.project.value ? form.title : form.project).focus();
}

// onNewClosed: hızlı kayıt penceresi kapanınca gerekiyorsa Evidence'ı yeniden gizler.
export function onNewClosed() {
  const q = state.quick;
  state.quick = null;
  state.liveWatch = false;
  if (q && q.returnAfter) api('/api/window/hide', { method: 'POST' }).catch(() => {});
}

export function clearShots() {
  state.shots.forEach((s) => URL.revokeObjectURL(s.url));
  state.shots = [];
  renderShots();
}

// addShot: frame, izleme kaydındaki kare numarası (zaman çizgisi ona işaret eder); elle eklenende yok.
export function addShot(blob, frame = 0) {
  if (!blob || !/^image\/(png|jpeg)$/.test(blob.type)) {
    toast('Yalnız PNG ve JPEG görseller eklenebilir', true);
    return;
  }
  if (state.shots.length >= 10) { toast('En çok 10 görsel', true); return; }
  state.shots.push({ blob, url: URL.createObjectURL(blob), frame });
  renderShots();
}

export function renderShots() {
  $('#thumbs').replaceChildren(...state.shots.map((s, i) => el('div', { class: 'thumb' },
    el('img', { src: s.url, alt: '' }),
    el('button', { type: 'button', title: 'Kaldır', onclick: () => {
      URL.revokeObjectURL(s.url); state.shots.splice(i, 1); renderShots(); renderPreview();
    } }, '✕'),
    el('button', { type: 'button', class: 'edit', title: 'Gizle / pikselleştir / işaretle', onclick: async () => {
      const res = await openImageEditor(s.blob);
      if (!res) return;
      URL.revokeObjectURL(s.url);
      state.shots[i] = { blob: res.blob, url: URL.createObjectURL(res.blob), frame: s.frame };
      renderShots();
    } }, '✎'),
  )));
}

// grabBlob: pano ya da ekrandan görsel. Pencereli uygulamada "Ekrandan seç" bekleyen yakalama döner
// ({pending}); o zaman görselle birlikte x-ray de alınır. Dönüş: { blob, xray } ya da hata/iptalde null.
export async function grabBlob(path, btn) {
  const label = btn.textContent;
  btn.disabled = true;
  btn.textContent = path === '/api/snap' ? 'Bölge seçin…' : 'Okunuyor…';
  try {
    const r = await api(path, { method: 'POST' });
    if (r && r.pending) return await takePending(r.pending);
    return { blob: r, xray: null };
  } catch (e) {
    toast(e.message, true);
    return null;
  } finally {
    btn.disabled = false;
    btn.textContent = label;
  }
}

function toBlob(b64, mime) {
  const bin = atob(b64);
  const bytes = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i);
  return new Blob([bytes], { type: mime });
}

// takePending: bekleyen yakalamayı (base64 görseller + x-ray) bir kez alır. blob: ilk görsel (yoksa null:
// adaptör görselsiz gönderebilir); blobs: hepsi (izleme modunda kareler, zaman sırasıyla).
export async function takePending(id) {
  const p = await api('/api/pending?id=' + encodeURIComponent(id), { method: 'POST' });
  const imgs = p.images || (p.image ? [{ data: p.image, mime: p.mime }] : []);
  const blobs = imgs.map((i) => toBlob(i.data, i.mime));
  return { blob: blobs[0] || null, blobs, xray: p.xray || null };
}

export async function grab(path, btn) {
  const got = await grabBlob(path, btn);
  if (!got) return;
  addShot(got.blob);
  if (got.xray) setXRay(got.xray);
}

export async function saveNew(ev) {
  ev.preventDefault();
  const form = $('#form-new');
  const err = $('#new-err');
  err.hidden = true;
  form.project.value = slug(form.project.value); // "Keylab" → "keylab": biçim uyarısıyla durdurma
  if (!form.reportValidity()) return;
  const fd = new FormData();
  for (const k of ['project', 'title', 'description', 'expected', 'steps', 'priority', 'tags']) fd.append(k, form[k].value);
  try {
    const ctx = parseContext(form.context.value);
    if (Object.keys(ctx).length) fd.append('context', JSON.stringify(ctx));
  } catch (e) { err.textContent = e.message; err.hidden = false; return; }
  state.shots.forEach((s, i) => fd.append('images', s.blob, `shot-${i + 1}.${s.blob.type === 'image/png' ? 'png' : 'jpg'}`));
  const xr = pickXRay(state.xray, state.xrayPick, state.shots.map((s) => s.frame || 0));
  if (xr) fd.append('xray', JSON.stringify(xr));
  const btn = $('#btn-save');
  btn.disabled = true;
  const live = state.liveWatch; // kapatma bayrağı sıfırlar; önce oku
  try {
    const f = await api('/api/findings', { method: 'POST', body: fd });
    if (live) postJSON('/api/watch/finish', {}).catch(() => {}); // Detay'dan kaydedildi: izlemeyi bitir
    $('#dlg-new').close();
    clearShots();
    toast(`${f.project} #${f.id} kaydedildi`);
    state.lastProject = f.project;
    savePref('lastProject', f.project);
    state.view = 'project';
    state.project = f.project;
    savePref('project', f.project);
    if (state.filter === 'fixed') { state.filter = 'active'; savePref('filter', 'active'); }
    state.selected = f.id;
    state.editing = false;
    await refresh(true);
  } catch (e) {
    err.textContent = e.message;
    err.hidden = false;
  } finally {
    btn.disabled = false;
  }
}
