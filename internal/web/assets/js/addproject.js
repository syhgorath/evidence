// Proje ekle penceresi: klasör (yerel seçici ya da yazarak) → önerilen ad (.evidence.json ya da klasör adı) → oluştur.

import { $, api, postJSON, savePref, state, toast } from './core.js';
import { loadList } from './list.js';
import { loadProjects, selectProject } from './sidebar.js';
import { folderName, slug } from './slug.js';

let nameTouched = false; // kullanıcı adı elle değiştirdiyse klasör önerisi üzerine yazmaz

export function openAddProject() {
  const form = $('#form-add-project');
  form.reset();
  nameTouched = false;
  note('');
  showErr('');
  $('#dlg-add-project').showModal();
  form.repo.focus();
}

const note = (t) => { $('#add-project-note').textContent = t; };
function showErr(t) {
  const e = $('#add-project-err');
  e.textContent = t;
  e.hidden = !t;
}

async function pick() {
  let r;
  try { r = await api('/api/pick-folder', { method: 'POST' }); } catch (e) {
    if (e.status === 501) { $('#btn-pick-folder').hidden = true; toast('Klasör seçici yalnız Evidence.app içinde; yolu yazın', true); return; }
    toast(e.message, true);
    return;
  }
  if (!r || !r.path) return; // vazgeçildi (204)
  $('#form-add-project').repo.value = r.path;
  probe();
}

// probe: klasörden ad önerisi; klasör yoksa ya da okunamazsa klasör adından.
async function probe() {
  const form = $('#form-add-project');
  const repo = form.repo.value.trim();
  showErr('');
  if (!repo) { note(''); return; }
  try {
    const p = await api('/api/project/probe?repo=' + encodeURIComponent(repo));
    if (!nameTouched || !form.name.value) form.name.value = p.name;
    note(p.source === 'config' ? 'Ad klasördeki .evidence.json dosyasından alındı.' : 'Ad klasör adından önerildi; değiştirebilirsiniz.');
    if (p.exists) showErr(`"${p.name}" adlı proje zaten var; başka bir ad yazın ya da kenar çubuğundan seçin.`);
  } catch (e) {
    showErr(e.message);
    if (!nameTouched) form.name.value = slug(folderName(repo));
  }
}

async function submit(ev) {
  ev.preventDefault();
  const form = $('#form-add-project');
  const name = slug(form.name.value || folderName(form.repo.value));
  form.name.value = name;
  if (!name) { showErr('Proje adı gerekli'); form.name.focus(); return; }
  try {
    await postJSON('/api/project/create', { name, repo: form.repo.value.trim() });
  } catch (e) { showErr(e.message); return; }
  $('#dlg-add-project').close();
  await loadProjects(true);
  state.view = 'trash'; // selectProject aynı projeyse çizmez; görünümü zorla yenile
  selectProject(name);
  savePref('project', name);
  loadList();
  toast(`"${name}" projesi eklendi`);
}

export function wireAddProject() {
  $('#btn-add-project').addEventListener('click', openAddProject);
  $('#btn-pick-folder').addEventListener('click', pick);
  const form = $('#form-add-project');
  form.repo.addEventListener('change', probe);
  form.name.addEventListener('input', () => { nameTouched = true; });
  form.name.addEventListener('change', () => { form.name.value = slug(form.name.value); });
  form.addEventListener('submit', submit);
}
