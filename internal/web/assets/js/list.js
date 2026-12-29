// Orta sütun: bulgu listesi ve çöp listesi (geri alma, kalıcı silme).

import { $, api, confirmDialog, el, pill, postJSON, state, toast } from './core.js';
import { selectFinding } from './detail.js';
import { refreshAgo } from './ago.js';
import { priorityBadge, tagChips, searchTag } from './meta.js';
import { matches, passesFilters, sortForList } from './search.js';
import { loadProjects, loadTrash } from './sidebar.js';

/* ---------- liste ---------- */

export async function loadList(force = true) {
  if (state.view === 'trash') return loadTrash(force);
  const next = state.project
    ? await api(`/api/findings?project=${encodeURIComponent(state.project)}&status=${state.filter}`)
    : [];
  const changed = JSON.stringify(next) !== JSON.stringify(state.list);
  state.list = next;
  if (changed || force) renderList();
}

export function renderList() {
  const box = $('#list');
  box.replaceChildren();
  if (state.view === 'trash') return renderTrashList(box);
  document.querySelectorAll('#filters button').forEach((b) => b.classList.toggle('on', b.dataset.f === state.filter));
  const shown = visibleList();
  syncListTools(shown);
  if (!shown.length) {
    const filtered = state.query || state.source || state.imagesOnly;
    const msg = filtered
      ? 'Süzgeçlere uyan bulgu yok.'
      : { active: 'Aktif bulgu yok.', fixed: 'Onay bekleyen bulgu yok.', all: 'Bu projede bulgu yok.', archived: 'Arşiv boş.' }[state.filter];
    box.append(el('div', { class: 'list-empty' }, msg));
    return;
  }
  for (const f of shown) {
    box.append(el('button', { class: 'item' + (f.id === state.selected ? ' on' : ''), onclick: () => selectFinding(f.id) },
      el('div', { class: 'top' },
        el('span', { class: 'id' }, '#' + f.id),
        el('span', { class: 'title', translate: 'no' }, f.title),
      ),
      el('div', { class: 'meta' },
        priorityBadge(f.priority),
        pill(f.status),
        f.source === 'ai' ? el('span', { class: 'ai' }, 'AI') : null,
        f.images && f.images.length ? el('span', {}, '🖼 ' + f.images.length) : null,
        f.xray && f.xray.timeline && f.xray.timeline.length ? el('span', { title: 'İzleme kaydı (zaman çizgisi)' }, '⏺') : null,
        agoSpan(f.updated_at),
        ...tagChips(f.tags, searchTag),
      ),
    ));
  }
}

// agoSpan: "34 dk önce"; açık duran listede refresh.js günceller.
function agoSpan(time, prefix = '') {
  const n = el('span', { 'data-ago': time, 'data-ago-prefix': prefix });
  refreshAgo([n]);
  return n;
}

// visibleList: arama, kaynak ve görsel süzgecinden geçen bulgular, öncelik sırasıyla.
export function visibleList() {
  const opts = { source: state.source, imagesOnly: state.imagesOnly };
  return sortForList(state.list.filter((f) => matches(f, state.query) && passesFilters(f, opts)));
}

// syncListTools: süzgeç düğmelerinin durumu ve "Kapananları arşivle" görünürlüğü.
function syncListTools(shown) {
  document.querySelectorAll('#source-filter button').forEach((b) => b.classList.toggle('on', b.dataset.s === state.source));
  $('#img-filter').classList.toggle('on', state.imagesOnly);
  const closed = state.list.some((f) => f.status === 'verified' || f.status === 'wontfix');
  $('#btn-archive-closed').hidden = state.filter === 'archived' || !closed;
  $('#btn-export-list').disabled = !shown.length;
}

export function renderTrashList(box) {
  const shown = state.trash.filter((t) => matches({ id: t.id, title: t.title }, state.query));
  if (!shown.length) {
    box.append(el('div', { class: 'list-empty' }, state.trash.length ? 'Sonuç yok.' : 'Çöp boş.'));
    return;
  }
  for (const t of shown) {
    box.append(el('div', { class: 'trash-item' },
      el('div', { class: 'top' }, el('span', { class: 'id' }, `${t.project} #${t.id}`), ' ', el('b', {}, t.title)),
      el('div', { class: 'meta' }, pill(t.status), t.images ? el('span', {}, '🖼 ' + t.images) : null,
        agoSpan(t.deleted_at, 'silindi ')),
      el('div', { class: 'acts' },
        el('button', { class: 'btn small', onclick: () => restoreItem(t) }, 'Geri al'),
        el('button', { class: 'btn small danger', onclick: () => purgeItem(t) }, 'Kalıcı sil'),
      ),
    ));
  }
}

export async function restoreItem(t) {
  try {
    await postJSON('/api/trash/restore', { project: t.project, id: t.id });
    toast(`${t.project} #${t.id} geri alındı`);
    await loadTrash(true);
    await loadProjects(true);
  } catch (e) { toast(e.message, true); }
}

export async function purgeItem(t) {
  const ok = await confirmDialog({
    title: `${t.project} #${t.id} kalıcı silinsin mi?`,
    text: `"${t.title}" ve ${t.images || 0} görseli diskten silinir. Bu geri alınamaz.`,
    ok: 'Kalıcı sil', danger: true,
  });
  if (!ok) return;
  try {
    await postJSON('/api/trash/purge', { project: t.project, id: t.id });
    toast('Kalıcı silindi');
    await loadTrash(true);
  } catch (e) { toast(e.message, true); }
}

export async function emptyTrash() {
  const n = state.trash.length;
  const ok = await confirmDialog({
    title: `Çöpteki ${n} bulgu kalıcı silinsin mi?`,
    text: 'Bulgular ve görselleri diskten silinir. Bu geri alınamaz.',
    ok: 'Çöpü boşalt', danger: true,
  });
  if (!ok) return;
  try {
    const r = await postJSON('/api/trash/purge', { all: true });
    toast(`${r.purged} bulgu kalıcı silindi`);
    await loadTrash(true);
  } catch (e) { toast(e.message, true); }
}
