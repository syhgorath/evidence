// Giriş noktası: olay bağlantıları ve açılış.

import { $, api, confirmDialog, loadPrefs, postJSON, savePref, state, toast } from './core.js';
import { renderDetail } from './detail.js';
import { wireEditor } from './editor.js';
import { emptyTrash, loadList, renderList, visibleList } from './list.js';
import { copyMarkdown } from './meta.js';
import { addShot, grab, onNewClosed, openNew, saveNew } from './newform.js';
import { refresh } from './refresh.js';
import { addImagesTo } from './shots.js';
import { openSettings } from './settings.js';
import { openProject } from './project.js';
import { wireAddProject } from './addproject.js';
import { slug } from './slug.js';
import { initI18n } from './i18n.js';
import { openTrash } from './sidebar.js';
import { loadInfo, loadPermission } from './system.js';

function wire() {
  $('#btn-new').addEventListener('click', () => openNew());
  $('#btn-settings').addEventListener('click', openSettings);
  $('#btn-project').addEventListener('click', openProject);
  wireAddProject();
  $('#mcp-warn').addEventListener('click', openSettings);
  $('#dlg-new').addEventListener('close', onNewClosed);
  $('#btn-trash').addEventListener('click', openTrash);
  $('#btn-empty-trash').addEventListener('click', emptyTrash);
  $('#form-new').addEventListener('submit', saveNew);
  $('#form-new').project.addEventListener('change', (e) => { e.target.value = slug(e.target.value); });
  document.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => b.closest('dialog').close()));
  $('#dlg-img').addEventListener('click', () => $('#dlg-img').close());
  $('#filters').addEventListener('click', (e) => {
    const f = e.target.dataset && e.target.dataset.f;
    if (!f || f === state.filter) return;
    state.filter = f;
    savePref('filter', f);
    loadList();
  });
  $('#source-filter').addEventListener('click', (e) => {
    if (e.target.dataset.s === undefined) return;
    state.source = e.target.dataset.s;
    savePref('source', state.source);
    renderList();
  });
  $('#img-filter').addEventListener('click', () => {
    state.imagesOnly = !state.imagesOnly;
    savePref('imagesOnly', state.imagesOnly ? '1' : '');
    renderList();
  });
  $('#btn-archive-closed').addEventListener('click', archiveClosed);
  $('#btn-export-list').addEventListener('click', () => {
    const ids = visibleList().map((f) => f.id).join(',');
    copyMarkdown({ project: state.project, status: state.filter, ids }, 'Liste');
  });
  const search = $('#search');
  search.addEventListener('input', () => { state.query = search.value; renderList(); });
  search.addEventListener('keydown', (e) => {
    if (e.key === 'Escape' && search.value) { e.preventDefault(); search.value = ''; state.query = ''; renderList(); }
  });
  $('#btn-perm').addEventListener('click', async () => {
    try { state.perm = await api('/api/permission/request', { method: 'POST' }); } catch (e) { toast(e.message, true); return; }
    if (state.perm.screen === 'granted') { $('#perm').hidden = true; toast('İzin var'); return; }
    toast('Ayarlar\'da Evidence\'ı açın, sonra "Yeniden başlat"');
  });
  $('#btn-relaunch').addEventListener('click', async () => {
    try { await api('/api/relaunch', { method: 'POST' }); toast('Yeniden başlatılıyor…'); } catch (e) { toast(e.message, true); }
  });
  $('#btn-snap').addEventListener('click', (e) => {
    if (state.perm.screen === 'denied') { window.evidenceNeedPermission(); return; }
    grab('/api/snap', e.currentTarget);
  });
  $('#btn-clip').addEventListener('click', (e) => grab('/api/clip', e.currentTarget));
  $('#file').addEventListener('change', (e) => { [...e.target.files].forEach(addShot); e.target.value = ''; });
  wireEditor();

  const drop = $('#drop');
  drop.addEventListener('dragover', (e) => { e.preventDefault(); drop.classList.add('over'); });
  drop.addEventListener('dragleave', () => drop.classList.remove('over'));
  drop.addEventListener('drop', (e) => {
    e.preventDefault();
    drop.classList.remove('over');
    [...e.dataTransfer.files].forEach(addShot);
  });
  // ⌘V: yeni bulgu formunda görsellere; düzenleme modunda bulgunun görsellerine eklenir
  document.addEventListener('paste', (e) => {
    const files = [...(e.clipboardData?.items || [])].filter((i) => i.kind === 'file').map((i) => i.getAsFile());
    if (!files.length) return;
    if ($('#dlg-new').open) { e.preventDefault(); files.forEach(addShot); return; }
    if (state.editing && state.detail) { e.preventDefault(); addImagesTo(state.detail, files); }
  });

  document.addEventListener('keydown', (e) => {
    const mod = e.metaKey || e.ctrlKey;
    const modal = document.querySelector('dialog[open]');
    if (mod && e.key.toLowerCase() === 'n' && !modal) { e.preventDefault(); openNew(); }
    if (mod && e.key.toLowerCase() === 'f' && !modal) { e.preventDefault(); search.focus(); search.select(); }
    if (mod && e.key === 'Enter') {
      if ($('#dlg-new').open) { e.preventDefault(); $('#form-new').requestSubmit(); }
      else if (state.editing && $('.edit-form')) { e.preventDefault(); $('.edit-form').requestSubmit(); }
    }
    if (e.key === 'Escape' && state.editing && !modal) { state.editing = false; renderDetail(); }
  });

  setInterval(() => { if (!document.hidden) refresh(false); }, 4000);
  document.addEventListener('visibilitychange', () => { if (!document.hidden) { refresh(false); loadPermission(); } });
  window.addEventListener('focus', loadPermission);
}

await initI18n(); // çeviri ilk çizimden önce kurulur
await loadPrefs();
wire();
loadInfo();
loadPermission();
refresh(true);

async function archiveClosed() {
  const ok = await confirmDialog({
    title: `${state.project}: kapanmış bulgular arşivlensin mi?`,
    text: 'Doğrulanan ve yapılmayacak bulgular "Tümü"nden kalkar, "Arşiv" sekmesinde durur. Yeniden açılan bulgu arşivden çıkar.',
    ok: 'Arşivle',
  });
  if (!ok) return;
  try {
    const r = await postJSON('/api/archive-closed', { project: state.project });
    toast(`${r.archived} bulgu arşivlendi`);
    await refresh(true);
  } catch (e) { toast(e.message, true); }
}
