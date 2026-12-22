// Ayrıntıdaki görseller: ekleme, kaldırma, düzenleyiciyle değiştirme.

import { $, api, confirmDialog, el, imgURL, postJSON, state, toast } from './core.js';
import { renderDetail } from './detail.js';
import { openImageEditor } from './editor.js';
import { loadList } from './list.js';
import { grabBlob } from './newform.js';

/* ---------- ayrıntıdaki görseller ---------- */

export function shotsCard(f) {
  const tools = el('span', {},
    el('button', { class: 'btn small', onclick: () => pickFiles((blobs) => addImagesTo(f, blobs)) }, 'Dosya'),
    ' ',
    el('button', { class: 'btn small', onclick: (e) => grabInto(f, '/api/clip', e.currentTarget) }, 'Panodan'),
    ' ',
    el('button', { class: 'btn small', onclick: (e) => grabInto(f, '/api/snap', e.currentTarget) }, 'Ekrandan'),
  );
  const list = f.images || [];
  return el('div', { class: 'card' },
    el('div', { class: 'card-head' }, el('h3', {}, 'Ekran görüntüleri'), tools),
    list.length
      ? el('div', { class: 'shots' }, ...list.map((n) => el('div', { class: 'shot' },
          el('img', { src: imgURL(f, n), alt: n, loading: 'lazy', onclick: () => openImage(imgURL(f, n)) }),
          el('div', { class: 'shot-tools' },
            el('button', { title: 'Gizle / pikselleştir / işaretle', onclick: () => editStoredImage(f, n) }, '✎ Düzenle'),
            el('button', { title: 'Kaldır', onclick: () => removeImage(f, n) }, '✕'),
          ))))
      : el('div', { class: 'no-shots' }, 'Görsel yok. Dosya, pano ya da ekrandan ekleyin; düzenlerken ⌘V de olur.'),
  );
}

export function pickFiles(cb) {
  const input = el('input', { type: 'file', accept: 'image/png,image/jpeg', multiple: true });
  input.addEventListener('change', () => cb([...input.files]));
  input.click();
}

export async function addImagesTo(f, blobs) {
  blobs = blobs.filter((b) => /^image\/(png|jpeg)$/.test(b.type));
  if (!blobs.length) { toast('Yalnız PNG ve JPEG görseller eklenebilir', true); return; }
  const fd = new FormData();
  fd.append('project', f.project);
  fd.append('id', f.id);
  blobs.forEach((b, i) => fd.append('images', b, `img-${i}.${b.type === 'image/png' ? 'png' : 'jpg'}`));
  try {
    await api('/api/finding/images', { method: 'POST', body: fd });
    toast('Görsel eklendi');
    await reloadDetailKeepingEdit();
  } catch (e) { toast(e.message, true); }
}

export async function grabInto(f, path, btn) {
  if (path === '/api/snap' && state.perm.screen === 'denied') { window.evidenceNeedPermission(); return; }
  const got = await grabBlob(path, btn);
  if (got) await addImagesTo(f, [got.blob]); // var olan bulguya yalnız görsel eklenir (x-ray oluştururken alınır)
}

export async function removeImage(f, name) {
  const ok = await confirmDialog({ title: 'Görsel kaldırılsın mı?', text: `${name} diskten silinir.`, ok: 'Kaldır', danger: true });
  if (!ok) return;
  try {
    await postJSON('/api/finding/image/remove', { project: f.project, id: f.id, name });
    toast('Görsel kaldırıldı');
    await reloadDetailKeepingEdit();
  } catch (e) { toast(e.message, true); }
}

export async function editStoredImage(f, name) {
  let blob;
  try { blob = await api(imgURL(f, name)); } catch (e) { toast(e.message, true); return; }
  const res = await openImageEditor(blob);
  if (!res) return;
  const fd = new FormData();
  fd.append('project', f.project);
  fd.append('id', f.id);
  fd.append('name', name);
  fd.append('reason', res.reason);
  fd.append('image', res.blob, 'edited.png');
  try {
    await api('/api/finding/image/replace', { method: 'POST', body: fd });
    toast('Görsel güncellendi; orijinal silindi');
    await reloadDetailKeepingEdit();
  } catch (e) { toast(e.message, true); }
}

// reloadDetailKeepingEdit: düzenleme formundaki yazılmamış metni koruyarak görsel kartını tazeler.
export async function reloadDetailKeepingEdit() {
  const form = $('.edit-form');
  const saved = form ? Object.fromEntries(new FormData(form)) : null;
  state.detail = await api(`/api/finding?project=${encodeURIComponent(state.project)}&id=${state.selected}`);
  renderDetail();
  const nf = $('.edit-form');
  if (saved && nf) for (const [k, v] of Object.entries(saved)) if (nf[k]) nf[k].value = v;
  loadList(false);
}

export function openImage(src) {
  $('#img-full').src = src;
  $('#dlg-img').showModal();
}
