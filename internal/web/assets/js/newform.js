// Yeni bulgu formu: görsel toplama (yapıştır, sürükle, pano, ekrandan), kaydetme.

import { $, api, el, parseContext, state, toast } from './core.js';
import { openImageEditor } from './editor.js';
import { refresh } from './refresh.js';

/* ---------- yeni bulgu ---------- */

// openNew: opts.quick (kısayolla): son kullanılan proje seçilir, opts.app bağlama yazılır, opts.returnAfter ise
// form kapanınca (kayıt ya da vazgeç) pencere yeniden gizlenir ve odak önceki uygulamaya döner.
export function openNew(opts = {}) {
  const form = $('#form-new');
  form.reset();
  clearShots();
  $('#new-err').hidden = true;
  state.quick = opts.quick ? { returnAfter: !!opts.returnAfter } : null;
  form.project.value = (opts.quick && localStorage.getItem('lastProject')) || state.project || '';
  if (opts.app) form.context.value = 'app=' + opts.app;
  $('#dlg-new').showModal();
  (form.project.value ? form.title : form.project).focus();
}

// onNewClosed: hızlı kayıt penceresi kapanınca gerekiyorsa Evidence'ı yeniden gizler.
export function onNewClosed() {
  const q = state.quick;
  state.quick = null;
  if (q && q.returnAfter) api('/api/window/hide', { method: 'POST' }).catch(() => {});
}

export function clearShots() {
  state.shots.forEach((s) => URL.revokeObjectURL(s.url));
  state.shots = [];
  renderShots();
}

export function addShot(blob) {
  if (!blob || !/^image\/(png|jpeg)$/.test(blob.type)) {
    toast('Yalnız PNG ve JPEG görseller eklenebilir', true);
    return;
  }
  if (state.shots.length >= 10) { toast('En çok 10 görsel', true); return; }
  state.shots.push({ blob, url: URL.createObjectURL(blob) });
  renderShots();
}

export function renderShots() {
  $('#thumbs').replaceChildren(...state.shots.map((s, i) => el('div', { class: 'thumb' },
    el('img', { src: s.url, alt: '' }),
    el('button', { type: 'button', title: 'Kaldır', onclick: () => {
      URL.revokeObjectURL(s.url); state.shots.splice(i, 1); renderShots();
    } }, '✕'),
    el('button', { type: 'button', class: 'edit', title: 'Gizle / pikselleştir / işaretle', onclick: async () => {
      const res = await openImageEditor(s.blob);
      if (!res) return;
      URL.revokeObjectURL(s.url);
      state.shots[i] = { blob: res.blob, url: URL.createObjectURL(res.blob) };
      renderShots();
    } }, '✎'),
  )));
}

export async function grabBlob(path, btn) {
  const label = btn.textContent;
  btn.disabled = true;
  btn.textContent = path === '/api/snap' ? 'Bölge seçin…' : 'Okunuyor…';
  try {
    return await api(path, { method: 'POST' });
  } catch (e) {
    toast(e.message, true);
    return null;
  } finally {
    btn.disabled = false;
    btn.textContent = label;
  }
}

export async function grab(path, btn) {
  const blob = await grabBlob(path, btn);
  if (blob) addShot(blob);
}



export async function saveNew(ev) {
  ev.preventDefault();
  const form = $('#form-new');
  const err = $('#new-err');
  err.hidden = true;
  if (!form.reportValidity()) return;
  const fd = new FormData();
  for (const k of ['project', 'title', 'description', 'expected', 'steps', 'priority', 'tags']) fd.append(k, form[k].value);
  try {
    const ctx = parseContext(form.context.value);
    if (Object.keys(ctx).length) fd.append('context', JSON.stringify(ctx));
  } catch (e) { err.textContent = e.message; err.hidden = false; return; }
  state.shots.forEach((s, i) => fd.append('images', s.blob, `shot-${i + 1}.${s.blob.type === 'image/png' ? 'png' : 'jpg'}`));
  const btn = $('#btn-save');
  btn.disabled = true;
  try {
    const f = await api('/api/findings', { method: 'POST', body: fd });
    $('#dlg-new').close();
    clearShots();
    toast(`${f.project} #${f.id} kaydedildi`);
    localStorage.setItem('lastProject', f.project);
    state.view = 'project';
    state.project = f.project;
    localStorage.setItem('project', f.project);
    if (state.filter === 'fixed') state.filter = 'active';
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
