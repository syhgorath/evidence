// Kenar çubuğu: projeler, çöp bağlantısı, araç çubuğu başlığı.

import { $, api, el, state } from './core.js';
import { renderDetail } from './detail.js';
import { loadList, renderList } from './list.js';

/* ---------- projeler ve çöp bağlantısı ---------- */

// load*: veri değişmediyse yeniden çizmez (tıklama sırasında öğeler değişmesin, kaydırma korunur).
export async function loadProjects(force = false) {
  const next = await api('/api/projects');
  const changed = JSON.stringify(next) !== JSON.stringify(state.projects);
  state.projects = next;
  if (!state.project && state.projects.length) state.project = state.projects[0].name;
  if (changed || force) renderProjects();
}

export function renderProjects() {
  const nav = $('#projects');
  nav.replaceChildren();
  if (!state.projects.length) {
    nav.append(el('div', { class: 'side-empty' }, 'Henüz proje yok. İlk bulguyu eklerken proje adını yazın.'));
  }
  for (const p of state.projects) {
    nav.append(el('button', {
      class: 'proj' + (state.view === 'project' && p.name === state.project ? ' on' : ''),
      onclick: () => selectProject(p.name),
      title: `${p.active} aktif, ${p.fixed} onay bekliyor, toplam ${p.total}`,
    },
      el('span', { class: 'name', translate: 'no' }, p.name),
      p.fixed ? el('span', { class: 'badge fixed' }, p.fixed) : null,
      p.active ? el('span', { class: 'badge' }, p.active) : null,
    ));
  }
  $('#btn-trash').classList.toggle('on', state.view === 'trash');
  const dl = $('#project-names');
  dl.replaceChildren(...state.projects.map((p) => el('option', { value: p.name })));
  renderToolbar();
}

export function renderToolbar() {
  const trash = state.view === 'trash';
  $('#project-title').textContent = trash ? 'Çöp' : (state.project || '—');
  $('#filters').hidden = trash;
  $('#btn-project').hidden = trash || !state.project;
  $('#btn-empty-trash').hidden = !trash || !state.trash.length;
}

export function selectProject(name) {
  if (state.view === 'project' && name === state.project) return;
  state.view = 'project';
  state.project = name;
  localStorage.setItem('project', name);
  state.selected = null;
  state.detail = null;
  state.editing = false;
  renderProjects();
  renderDetail();
  loadList();
}

export async function loadTrash(force = false) {
  const next = await api('/api/trash');
  const changed = JSON.stringify(next) !== JSON.stringify(state.trash);
  state.trash = next;
  const c = $('#trash-count');
  c.textContent = next.length;
  c.hidden = !next.length;
  if (state.view === 'trash' && (changed || force)) { renderToolbar(); renderList(); }
}

export function openTrash() {
  state.view = 'trash';
  state.selected = null;
  state.detail = null;
  state.editing = false;
  renderProjects();
  renderDetail();
  loadTrash(true);
}
