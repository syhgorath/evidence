// Orta sütun: bulgu listesi ve çöp listesi (geri alma, kalıcı silme).

import { $, ago, api, confirmDialog, el, pill, postJSON, state, toast } from './core.js';
import { selectFinding } from './detail.js';
import { matches } from './search.js';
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
  const shown = state.list.filter((f) => matches(f, state.query));
  if (!shown.length) {
    const msg = state.query
      ? `"${state.query}" için sonuç yok.`
      : { active: 'Aktif bulgu yok.', fixed: 'Onay bekleyen bulgu yok.', all: 'Bu projede bulgu yok.' }[state.filter];
    box.append(el('div', { class: 'list-empty' }, msg));
    return;
  }
  // en yeni üstte
  for (const f of [...shown].reverse()) {
    box.append(el('button', { class: 'item' + (f.id === state.selected ? ' on' : ''), onclick: () => selectFinding(f.id) },
      el('div', { class: 'top' },
        el('span', { class: 'id' }, '#' + f.id),
        el('span', { class: 'title' }, f.title),
      ),
      el('div', { class: 'meta' },
        pill(f.status),
        f.source === 'ai' ? el('span', { class: 'ai' }, 'AI') : null,
        f.images && f.images.length ? el('span', {}, '🖼 ' + f.images.length) : null,
        el('span', {}, ago(f.updated_at)),
      ),
    ));
  }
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
        el('span', {}, 'silindi ' + ago(t.deleted_at))),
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
