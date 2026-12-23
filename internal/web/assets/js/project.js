// Proje ayarları penceresi: yeniden adlandırma, bağlı klasör (ve AI'a bağlama komutu), diskteki özet.

import { $, api, confirmDialog, el, postJSON, savePref, state, toast } from './core.js';
import { loadList } from './list.js';
import { loadProjects, loadTrash } from './sidebar.js';
import { slug } from './slug.js';

export function fmtBytes(n) {
  if (n < 1024) return n + ' B';
  const u = ['KB', 'MB', 'GB'];
  let i = -1;
  do { n /= 1024; i++; } while (n >= 1024 && i < u.length - 1);
  return (n >= 10 ? Math.round(n) : n.toFixed(1)) + ' ' + u[i];
}

export async function openProject() {
  if (!state.project) return;
  let info;
  try { info = await api('/api/project?project=' + encodeURIComponent(state.project)); } catch (e) { toast(e.message, true); return; }
  render(info);
  $('#dlg-project').showModal();
}

function render(info) {
  $('#project-dlg-title').textContent = info.name;
  $('#project-body').replaceChildren(nameSection(info), repoSection(info), diskSection(info.stats));
}

function nameSection(info) {
  const input = el('input', { id: 'proj-name', value: info.name, maxlength: 40, autocomplete: 'off', spellcheck: 'false' });
  const go = () => { input.value = slug(input.value); rename(info.name, input.value); };
  input.addEventListener('keydown', (e) => { if (e.key === 'Enter') { e.preventDefault(); go(); } });
  return el('section', { class: 'set-row' },
    el('h3', {}, 'Ad'),
    el('div', { class: 'set-field' }, input, el('button', { type: 'button', class: 'btn', onclick: go }, 'Yeniden adlandır')),
    el('p', { class: 'muted' }, 'Küçük harf, rakam, . _ - (en çok 40). Bulgular, çöpteki bulgular ve bağlı klasördeki .evidence.json yeni ada geçer.'));
}

function repoSection(info) {
  const input = el('input', { id: 'proj-repo', value: info.repo, placeholder: '/Users/…/proje ya da ~/Developer/proje', autocomplete: 'off', spellcheck: 'false' });
  const save = (repo) => saveRepo(info.name, repo);
  input.addEventListener('keydown', (e) => { if (e.key === 'Enter') { e.preventDefault(); save(input.value); } });
  const link = info.link ? el('div', { class: 'set-field' },
    el('code', { class: 'cmd' }, info.link),
    el('button', { type: 'button', class: 'btn small', onclick: () => copy(info.link) }, 'Kopyala')) : null;
  return el('section', { class: 'set-row' },
    el('h3', {}, 'Proje klasörü'),
    el('div', { class: 'set-field' }, input,
      el('button', { type: 'button', class: 'btn', onclick: () => save(input.value) }, 'Kaydet'),
      info.repo ? el('button', { type: 'button', class: 'btn', onclick: () => save('') }, 'Kaldır') : null),
    el('p', { class: 'muted' }, info.repo
      ? 'AI\'a bağlamak için bu komutu terminalde çalıştırın (önce yazılacak dosyaları gösterir, onay ister):'
      : 'Projenin kod klasörü. evidence link bunu kendisi kaydeder; yeniden adlandırmada oradaki .evidence.json da güncellenir.'),
    link);
}

function diskSection(st) {
  const trash = st.trash_items ? `; çöpte ${st.trash_items} bulgu, ${fmtBytes(st.trash_bytes)}` : '';
  return el('section', { class: 'set-row' },
    el('h3', {}, 'Disk'),
    el('p', {}, `${st.findings} bulgu, ${st.images} görsel, ${fmtBytes(st.bytes)}${trash}`));
}

async function copy(text) {
  try { await navigator.clipboard.writeText(text); toast('Komut kopyalandı'); } catch (e) { toast(e.message, true); }
}

async function saveRepo(project, repo) {
  try {
    render(await postJSON('/api/project/repo', { project, repo: repo.trim() }));
    toast(repo.trim() ? 'Proje klasörü kaydedildi' : 'Klasör bağı kaldırıldı');
  } catch (e) { toast(e.message, true); }
}

async function rename(old, name) {
  if (!name || name === old) return;
  const ok = await confirmDialog({
    title: `"${old}" → "${name}"`,
    text: 'Açık AI oturumları eski adla çalışmaya devam eder: Claude Code\'da /mcp ile yeniden bağlanın. Proje adını kendisi gönderen adaptörler (ör. KeyLab "keylab") eski adla yeni bir proje açar.',
    ok: 'Yeniden adlandır',
  });
  if (!ok) return;
  let res;
  try { res = await postJSON('/api/project/rename', { project: old, name }); } catch (e) { toast(e.message, true); return; }
  state.project = res.project;
  savePref('project', res.project);
  state.selected = null;
  state.detail = null;
  await loadProjects(true);
  loadList();
  loadTrash(true);
  $('#dlg-project').close();
  toast(res.warning ? `Yeniden adlandırıldı. ${res.warning}` : res.config ? `Yeniden adlandırıldı; ${res.config} güncellendi` : 'Yeniden adlandırıldı', !!res.warning);
}
