'use strict';

const STATUS = {
  open: 'Açık',
  in_progress: 'Çalışılıyor',
  fixed: 'Düzeltildi',
  verified: 'Doğrulandı',
  wontfix: 'Yapılmayacak',
};

const state = {
  projects: [],
  project: localStorage.getItem('project') || '',
  filter: localStorage.getItem('filter') || 'active',
  view: 'project', // project | trash
  query: '',
  list: [],
  trash: [],
  selected: null, // bulgu no
  detail: null,
  editing: false, // ayrıntıda düzenleme formu açık
  shots: [], // yeni bulgu formundaki görseller: {blob, url}
};

const $ = (sel, root = document) => root.querySelector(sel);

// el: güvenli DOM kurucu (metin her zaman textContent ile girer).
function el(tag, attrs = {}, ...kids) {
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

async function api(path, opts = {}) {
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

const postJSON = (path, body) => api(path, {
  method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body),
});

let toastTimer;
function toast(msg, bad = false) {
  const t = $('#toast');
  t.textContent = msg;
  t.className = 'toast' + (bad ? ' bad' : '');
  t.hidden = false;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { t.hidden = true; }, bad ? 6000 : 2500);
}

// confirmDialog: WKWebView'de window.confirm çalışmadığı için kendi onay penceremiz.
function confirmDialog({ title, text = '', ok = 'Tamam', danger = false }) {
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

function fmtTime(s) {
  const d = new Date(s);
  const pad = (n) => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function ago(s) {
  const sec = Math.max(0, (Date.now() - new Date(s).getTime()) / 1000);
  if (sec < 60) return 'şimdi';
  if (sec < 3600) return Math.floor(sec / 60) + ' dk önce';
  if (sec < 86400) return Math.floor(sec / 3600) + ' sa önce';
  if (sec < 86400 * 30) return Math.floor(sec / 86400) + ' gün önce';
  return fmtTime(s).slice(0, 10);
}

const pill = (st) => el('span', { class: 'pill ' + st }, STATUS[st] || st);
const imgURL = (f, name) =>
  `/api/image?project=${encodeURIComponent(f.project)}&id=${f.id}&name=${encodeURIComponent(name)}`;

/* ---------- arama (store.Match ile aynı kural) ---------- */

const fold = (s) => (s || '').toLocaleLowerCase('tr').replace(/ı/g, 'i');

function matches(f, query) {
  const words = fold(query).split(/\s+/).filter(Boolean);
  if (!words.length) return true;
  const parts = [f.title, f.description, f.expected, f.steps];
  for (const [k, v] of Object.entries(f.context || {})) parts.push(k + '=' + v);
  for (const e of f.history || []) parts.push(e.note || '');
  const hay = fold(parts.join('\n'));
  return words.every((w) => {
    const m = /^#(\d+)$/.exec(w);
    if (m) return Number(m[1]) === f.id;
    return hay.includes(w);
  });
}

/* ---------- projeler ve çöp bağlantısı ---------- */

// load*: veri değişmediyse yeniden çizmez (tıklama sırasında öğeler değişmesin, kaydırma korunur).
async function loadProjects(force = false) {
  const next = await api('/api/projects');
  const changed = JSON.stringify(next) !== JSON.stringify(state.projects);
  state.projects = next;
  if (!state.project && state.projects.length) state.project = state.projects[0].name;
  if (changed || force) renderProjects();
}

function renderProjects() {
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
      el('span', { class: 'name' }, p.name),
      p.fixed ? el('span', { class: 'badge fixed' }, p.fixed) : null,
      p.active ? el('span', { class: 'badge' }, p.active) : null,
    ));
  }
  $('#btn-trash').classList.toggle('on', state.view === 'trash');
  const dl = $('#project-names');
  dl.replaceChildren(...state.projects.map((p) => el('option', { value: p.name })));
  renderToolbar();
}

function renderToolbar() {
  const trash = state.view === 'trash';
  $('#project-title').textContent = trash ? 'Çöp' : (state.project || '—');
  $('#filters').hidden = trash;
  $('#btn-empty-trash').hidden = !trash || !state.trash.length;
}

function selectProject(name) {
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

async function loadTrash(force = false) {
  const next = await api('/api/trash');
  const changed = JSON.stringify(next) !== JSON.stringify(state.trash);
  state.trash = next;
  const c = $('#trash-count');
  c.textContent = next.length;
  c.hidden = !next.length;
  if (state.view === 'trash' && (changed || force)) { renderToolbar(); renderList(); }
}

function openTrash() {
  state.view = 'trash';
  state.selected = null;
  state.detail = null;
  state.editing = false;
  renderProjects();
  renderDetail();
  loadTrash(true);
}

/* ---------- liste ---------- */

async function loadList(force = true) {
  if (state.view === 'trash') return loadTrash(force);
  const next = state.project
    ? await api(`/api/findings?project=${encodeURIComponent(state.project)}&status=${state.filter}`)
    : [];
  const changed = JSON.stringify(next) !== JSON.stringify(state.list);
  state.list = next;
  if (changed || force) renderList();
}

function renderList() {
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

function renderTrashList(box) {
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

async function restoreItem(t) {
  try {
    await postJSON('/api/trash/restore', { project: t.project, id: t.id });
    toast(`${t.project} #${t.id} geri alındı`);
    await loadTrash(true);
    await loadProjects(true);
  } catch (e) { toast(e.message, true); }
}

async function purgeItem(t) {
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

async function emptyTrash() {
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

/* ---------- ayrıntı ---------- */

async function selectFinding(id) {
  if (state.editing && id !== state.selected) {
    const ok = await confirmDialog({ title: 'Düzenleme kaydedilmedi', text: 'Değişiklikler kaybolacak.', ok: 'Devam et' });
    if (!ok) return;
  }
  state.selected = id;
  state.editing = false;
  renderList();
  await loadDetail();
}

// loadDetail: onlyIfChanged ise bulgu değişmediğinde yeniden çizmez (not alanı ve görseller korunur).
// Düzenleme açıkken arka plan tazelemesi formu ezmez.
async function loadDetail(onlyIfChanged = false) {
  if (onlyIfChanged && state.editing) return;
  const before = JSON.stringify(state.detail);
  if (!state.selected || state.view !== 'project') {
    state.detail = null;
  } else {
    try {
      state.detail = await api(`/api/finding?project=${encodeURIComponent(state.project)}&id=${state.selected}`);
    } catch (e) {
      state.detail = null;
      if (e.status !== 404) toast(e.message, true);
    }
  }
  if (onlyIfChanged && before === JSON.stringify(state.detail)) return;
  const note = $('#note')?.value || '';
  renderDetail();
  if (onlyIfChanged && note && $('#note')) $('#note').value = note;
}

async function setStatus(status, note, needNote) {
  const f = state.detail;
  if (needNote && !note.trim()) {
    toast('Bu işlem için not yazın (ne eksik kaldı?)', true);
    $('#note')?.focus();
    return;
  }
  try {
    await postJSON('/api/status', { project: f.project, id: f.id, status, note });
    toast(status ? `#${f.id} → ${STATUS[status]}` : 'Not eklendi');
    await refresh(true);
  } catch (e) { toast(e.message, true); }
}

async function deleteFinding() {
  const f = state.detail;
  const ok = await confirmDialog({
    title: `#${f.id} çöpe taşınsın mı?`,
    text: `"${f.title}"\nÇöpten geri alabilirsiniz. AI artık bu bulguyu görmez.`,
    ok: 'Çöpe taşı', danger: true,
  });
  if (!ok) return;
  try {
    await postJSON('/api/finding/delete', { project: f.project, id: f.id });
    toast(`#${f.id} çöpe taşındı`);
    state.selected = null;
    state.editing = false;
    await refresh(true);
    await loadTrash();
  } catch (e) { toast(e.message, true); }
}

function section(title, body) {
  if (!body) return null;
  return el('div', { class: 'card' }, el('h3', {}, title), el('p', {}, body));
}

function contextText(ctx) {
  return Object.entries(ctx || {}).sort().map(([k, v]) => `${k}=${v}`).join('\n');
}

function renderDetail() {
  const pane = $('#detail');
  const f = state.detail;
  if (!f) {
    const msg = state.view === 'trash'
      ? 'Çöpteki bulgular geri alınabilir ya da kalıcı silinebilir.'
      : ['Soldan bir bulgu seçin ya da ', el('kbd', {}, '⌘N'), ' ile yeni bulgu ekleyin.'];
    pane.replaceChildren(el('div', { class: 'empty' }, msg));
    return;
  }
  if (state.editing) return renderEditForm(pane, f);

  const noteVal = () => $('#note').value;
  const acts = [];
  if (f.status === 'fixed') {
    acts.push(el('button', { class: 'btn good', onclick: () => setStatus('verified', noteVal(), false) }, '✓ Doğrula ve kapat'));
    acts.push(el('button', { class: 'btn', onclick: () => setStatus('open', noteVal(), true) }, 'Düzelmemiş, yeniden aç'));
  } else if (f.status === 'open' || f.status === 'in_progress') {
    acts.push(el('button', { class: 'btn', onclick: () => setStatus('verified', noteVal(), false) }, 'Kendim düzelttim, kapat'));
    acts.push(el('button', { class: 'btn', onclick: () => setStatus('wontfix', noteVal(), true) }, 'Yapılmayacak'));
  } else {
    acts.push(el('button', { class: 'btn', onclick: () => setStatus('open', noteVal(), true) }, 'Yeniden aç'));
  }
  acts.push(el('span', { class: 'spacer' }));
  acts.push(el('button', { class: 'btn', onclick: () => { state.editing = true; renderDetail(); } }, 'Düzenle'));
  acts.push(el('button', { class: 'btn danger', onclick: deleteFinding }, 'Sil'));

  const ctx = f.context && Object.keys(f.context).length
    ? el('div', { class: 'card' }, el('h3', {}, 'Bağlam'),
        el('table', { class: 'ctx' }, ...Object.entries(f.context).sort().map(([k, v]) =>
          el('tr', {}, el('td', {}, k), el('td', {}, v)))))
    : null;

  const hist = el('div', { class: 'card' }, el('h3', {}, 'Geçmiş'),
    el('ul', { class: 'hist' }, ...f.history.map((e) => el('li', {},
      el('span', { class: 'when' }, fmtTime(e.at)),
      el('span', { class: 'by' + (e.by === 'ai' ? ' ai' : '') }, e.by === 'ai' ? 'AI' : 'Sen'),
      el('span', { class: 'what' }, e.status ? pill(e.status) : null, e.status && e.note ? '  ' : '', e.note || ''),
    ))),
    el('div', { class: 'note-row' },
      el('textarea', { id: 'note', rows: 2, placeholder: 'Not (yeniden açarken ne eksik kaldığını yazın; AI bunu okur)' }),
      el('button', { class: 'btn', onclick: () => setStatus('', noteVal(), true) }, 'Not ekle'),
    ),
  );

  pane.replaceChildren(el('div', { class: 'd-wrap' },
    el('div', { class: 'd-head' }, el('h2', {}, f.title), pill(f.status)),
    el('div', { class: 'd-sub' },
      `#${f.id} · ${f.project} · ${f.source === 'ai' ? 'AI kaydetti' : 'sen kaydettin'} · ${fmtTime(f.created_at)}`),
    el('div', { class: 'actions' }, ...acts),
    shotsCard(f),
    section('Açıklama', f.description),
    section('Beklenen', f.expected),
    section('Tekrarlama adımları', f.steps),
    ctx,
    hist,
  ));
}

function renderEditForm(pane, f) {
  const field = (label, name, value, rows) => el('label', {}, label,
    rows ? el('textarea', { name, rows, value }) : el('input', { name, value, maxlength: 200, required: true }));
  const err = el('div', { class: 'err', hidden: true });
  const form = el('form', { class: 'edit-form card', onsubmit: (e) => { e.preventDefault(); saveEdit(form, err); } },
    field('Başlık', 'title', f.title),
    field('Açıklama', 'description', f.description || '', 4),
    field('Beklenen', 'expected', f.expected || '', 2),
    field('Tekrarlama adımları', 'steps', f.steps || '', 3),
    el('label', {}, 'Bağlam ', el('span', { class: 'muted' }, '(her satır: anahtar=değer)'),
      el('textarea', { name: 'context', rows: 3, value: contextText(f.context) })),
    err,
    el('div', { class: 'row-actions' },
      el('button', { type: 'button', class: 'btn', onclick: () => { state.editing = false; renderDetail(); } }, 'Vazgeç'),
      el('button', { type: 'submit', class: 'btn primary' }, 'Kaydet'),
    ),
  );
  pane.replaceChildren(el('div', { class: 'd-wrap' },
    el('div', { class: 'd-head' }, el('h2', {}, `#${f.id} düzenleniyor`), pill(f.status)),
    el('div', { class: 'd-sub' }, 'Görseller aşağıdan eklenir, düzenlenir ya da kaldırılır. ⌘↵ kaydeder, Esc vazgeçer.'),
    form,
    shotsCard(f),
  ));
  form.title.focus();
}

async function saveEdit(form, err) {
  const f = state.detail;
  err.hidden = true;
  let ctx;
  try { ctx = parseContext(form.context.value); } catch (e) { err.textContent = e.message; err.hidden = false; return; }
  try {
    await postJSON('/api/finding/edit', {
      project: f.project, id: f.id,
      title: form.title.value, description: form.description.value,
      expected: form.expected.value, steps: form.steps.value,
      context: ctx, set_context: true,
    });
    state.editing = false;
    toast(`#${f.id} kaydedildi`);
    await refresh(true);
  } catch (e) { err.textContent = e.message; err.hidden = false; }
}

/* ---------- ayrıntıdaki görseller ---------- */

function shotsCard(f) {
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

function pickFiles(cb) {
  const input = el('input', { type: 'file', accept: 'image/png,image/jpeg', multiple: true });
  input.addEventListener('change', () => cb([...input.files]));
  input.click();
}

async function addImagesTo(f, blobs) {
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

async function grabInto(f, path, btn) {
  if (path === '/api/snap' && perm.screen === 'denied') { window.evidenceNeedPermission(); return; }
  const blob = await grabBlob(path, btn);
  if (blob) await addImagesTo(f, [blob]);
}

async function removeImage(f, name) {
  const ok = await confirmDialog({ title: 'Görsel kaldırılsın mı?', text: `${name} diskten silinir.`, ok: 'Kaldır', danger: true });
  if (!ok) return;
  try {
    await postJSON('/api/finding/image/remove', { project: f.project, id: f.id, name });
    toast('Görsel kaldırıldı');
    await reloadDetailKeepingEdit();
  } catch (e) { toast(e.message, true); }
}

async function editStoredImage(f, name) {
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
async function reloadDetailKeepingEdit() {
  const form = $('.edit-form');
  const saved = form ? Object.fromEntries(new FormData(form)) : null;
  state.detail = await api(`/api/finding?project=${encodeURIComponent(state.project)}&id=${state.selected}`);
  renderDetail();
  const nf = $('.edit-form');
  if (saved && nf) for (const [k, v] of Object.entries(saved)) if (nf[k]) nf[k].value = v;
  loadList(false);
}

function openImage(src) {
  $('#img-full').src = src;
  $('#dlg-img').showModal();
}

/* ---------- görsel düzenleyici (pikselleştirme, kutu) ---------- */

const editor = { img: null, ops: [], tool: 'redact', drag: null, resolve: null };

function openImageEditor(blob) {
  return new Promise((resolve) => {
    const url = URL.createObjectURL(blob);
    const img = new Image();
    img.onload = () => {
      URL.revokeObjectURL(url);
      Object.assign(editor, { img, ops: [], drag: null, resolve });
      const c = $('#editor-canvas');
      c.width = img.naturalWidth;
      c.height = img.naturalHeight;
      drawEditor();
      setTool('redact');
      $('#dlg-editor').showModal();
    };
    img.onerror = () => { URL.revokeObjectURL(url); toast('Görsel açılamadı', true); resolve(null); };
    img.src = url;
  });
}

function setTool(t) {
  editor.tool = t;
  document.querySelectorAll('#editor-tools button').forEach((b) => b.classList.toggle('on', b.dataset.tool === t));
}

// pixelate: bölgeyi blok ortalamalarıyla doldurur. Görünümü korur; gizli metin için güvenli DEĞİLDİR
// (bilinen yazı tipindeki pikselleştirilmiş metin bazen geri çözülebilir) — onun için redact kullanılır.
function pixelate(ctx, r, W, H) {
  const block = Math.max(12, Math.min(48, Math.round(Math.max(W, H) / 50)));
  const x0 = Math.max(0, Math.floor(r.x)), y0 = Math.max(0, Math.floor(r.y));
  const x1 = Math.min(W, Math.ceil(r.x + r.w)), y1 = Math.min(H, Math.ceil(r.y + r.h));
  if (x1 <= x0 || y1 <= y0) return;
  const data = ctx.getImageData(x0, y0, x1 - x0, y1 - y0);
  const d = data.data, w = data.width, h = data.height;
  for (let by = 0; by < h; by += block) {
    for (let bx = 0; bx < w; bx += block) {
      const ex = Math.min(bx + block, w), ey = Math.min(by + block, h);
      let r0 = 0, g0 = 0, b0 = 0, n = 0;
      for (let y = by; y < ey; y++) for (let x = bx; x < ex; x++) {
        const i = (y * w + x) * 4; r0 += d[i]; g0 += d[i + 1]; b0 += d[i + 2]; n++;
      }
      r0 = Math.round(r0 / n); g0 = Math.round(g0 / n); b0 = Math.round(b0 / n);
      for (let y = by; y < ey; y++) for (let x = bx; x < ex; x++) {
        const i = (y * w + x) * 4; d[i] = r0; d[i + 1] = g0; d[i + 2] = b0; d[i + 3] = 255;
      }
    }
  }
  ctx.putImageData(data, x0, y0);
}

function drawEditor(preview) {
  const c = $('#editor-canvas');
  const ctx = c.getContext('2d', { willReadFrequently: true });
  const W = c.width, H = c.height;
  ctx.clearRect(0, 0, W, H);
  ctx.drawImage(editor.img, 0, 0);
  const lw = Math.max(3, Math.round(Math.max(W, H) / 300));
  for (const op of editor.ops) {
    if (op.tool === 'pixel') pixelate(ctx, op, W, H);
    else if (op.tool === 'redact') { ctx.fillStyle = '#1d1d1b'; ctx.fillRect(op.x, op.y, op.w, op.h); }
    else { ctx.strokeStyle = '#ff3b30'; ctx.lineWidth = lw; ctx.strokeRect(op.x, op.y, op.w, op.h); }
  }
  if (preview) {
    ctx.save();
    ctx.setLineDash([lw * 2, lw * 2]);
    ctx.lineWidth = Math.max(2, lw - 1);
    ctx.strokeStyle = preview.tool === 'box' ? '#ff3b30' : '#2f6fdb';
    ctx.strokeRect(preview.x, preview.y, preview.w, preview.h);
    ctx.restore();
  }
}

function canvasPoint(e) {
  const c = $('#editor-canvas');
  const r = c.getBoundingClientRect();
  return { x: (e.clientX - r.left) * (c.width / r.width), y: (e.clientY - r.top) * (c.height / r.height) };
}

function rectFrom(a, b) {
  return { x: Math.min(a.x, b.x), y: Math.min(a.y, b.y), w: Math.abs(a.x - b.x), h: Math.abs(a.y - b.y) };
}

function finishEditor(result) {
  const r = editor.resolve;
  editor.resolve = null;
  $('#dlg-editor').close();
  if (r) r(result);
}

function wireEditor() {
  const c = $('#editor-canvas');
  c.addEventListener('pointerdown', (e) => {
    c.setPointerCapture(e.pointerId);
    editor.drag = canvasPoint(e);
  });
  c.addEventListener('pointermove', (e) => {
    if (!editor.drag) return;
    drawEditor({ tool: editor.tool, ...rectFrom(editor.drag, canvasPoint(e)) });
  });
  c.addEventListener('pointerup', (e) => {
    if (!editor.drag) return;
    const r = rectFrom(editor.drag, canvasPoint(e));
    editor.drag = null;
    if (r.w >= 4 && r.h >= 4) editor.ops.push({ tool: editor.tool, ...r });
    drawEditor();
  });
  $('#editor-tools').addEventListener('click', (e) => { if (e.target.dataset.tool) setTool(e.target.dataset.tool); });
  $('#editor-undo').addEventListener('click', () => { editor.ops.pop(); drawEditor(); });
  $('#editor-cancel').addEventListener('click', () => finishEditor(null));
  $('#dlg-editor').addEventListener('cancel', (e) => { e.preventDefault(); finishEditor(null); });
  $('#editor-save').addEventListener('click', () => {
    if (!editor.ops.length) { finishEditor(null); return; }
    drawEditor();
    const used = new Set(editor.ops.map((o) => o.tool));
    const reason = [used.has('redact') && 'gizleme', used.has('pixel') && 'pikselleştirme', used.has('box') && 'işaretleme']
      .filter(Boolean).join(', ');
    c.toBlob((blob) => finishEditor(blob ? { blob, reason } : null), 'image/png');
  });
}

/* ---------- yeni bulgu ---------- */

function openNew() {
  const form = $('#form-new');
  form.reset();
  clearShots();
  $('#new-err').hidden = true;
  form.project.value = state.project || '';
  $('#dlg-new').showModal();
  (form.project.value ? form.title : form.project).focus();
}

function clearShots() {
  state.shots.forEach((s) => URL.revokeObjectURL(s.url));
  state.shots = [];
  renderShots();
}

function addShot(blob) {
  if (!blob || !/^image\/(png|jpeg)$/.test(blob.type)) {
    toast('Yalnız PNG ve JPEG görseller eklenebilir', true);
    return;
  }
  if (state.shots.length >= 10) { toast('En çok 10 görsel', true); return; }
  state.shots.push({ blob, url: URL.createObjectURL(blob) });
  renderShots();
}

function renderShots() {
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

async function grabBlob(path, btn) {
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

async function grab(path, btn) {
  const blob = await grabBlob(path, btn);
  if (blob) addShot(blob);
}

function parseContext(text) {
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

async function saveNew(ev) {
  ev.preventDefault();
  const form = $('#form-new');
  const err = $('#new-err');
  err.hidden = true;
  if (!form.reportValidity()) return;
  const fd = new FormData();
  for (const k of ['project', 'title', 'description', 'expected', 'steps']) fd.append(k, form[k].value);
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

/* ---------- yenileme ---------- */

let busy = false;
async function refresh(withDetail) {
  if (busy) return;
  busy = true;
  try {
    await loadProjects(withDetail);
    await loadList(withDetail);
    if (state.view === 'project') await loadTrash();
    // AI arka planda durumu değiştirebilir: ayrıntı yalnız değiştiyse yeniden çizilir
    if (state.selected) await loadDetail(!withDetail);
  } catch (e) {
    if (e.status === 401) toast('Oturum düştü; uygulamayı yeniden başlatın', true);
  } finally {
    busy = false;
  }
}

/* ---------- kısayol, sürüm, izin ---------- */

async function loadInfo() {
  try {
    const info = await api('/api/info');
    $('#version').textContent = info.version ? 'v' + info.version : '';
    const hk = $('#hotkey-info');
    hk.replaceChildren();
    hk.classList.toggle('bad', !!info.hotkeyError);
    if (info.hotkey) hk.append('Hızlı kayıt: ', el('b', {}, info.hotkey));
    else if (info.hotkeyError) hk.append('Kısayol çalışmıyor: ' + info.hotkeyError);
  } catch {}
}

// İzin kartı: yalnız pencereli uygulamada (durum "unknown" ise gizli).
let perm = { screen: 'unknown' };
async function loadPermission() {
  try { perm = await api('/api/permission'); } catch { return; }
  const card = $('#perm');
  card.hidden = perm.screen !== 'denied';
  $('#btn-perm').hidden = !perm.canRequest;
  $('#btn-relaunch').hidden = !perm.canRelaunch;
}

window.evidenceNeedPermission = async () => {
  await loadPermission();
  const card = $('#perm');
  card.hidden = false;
  card.classList.remove('flash');
  void card.offsetWidth; // animasyonu yeniden başlat
  card.classList.add('flash');
  toast('Ekrandan seçmek için ekran kaydı izni gerekli', true);
};

// Pencere katmanı (Go) kısayolla yakalanan görseli bu fonksiyonla verir.
window.evidenceQuickCapture = async (id) => {
  try {
    const blob = await api('/api/pending?id=' + encodeURIComponent(id), { method: 'POST' });
    if (!$('#dlg-new').open) openNew();
    addShot(blob);
    $('#form-new').title.focus();
  } catch (e) { toast(e.message, true); }
};
window.evidenceToast = (msg, bad) => toast(msg, bad);

function wire() {
  $('#btn-new').addEventListener('click', openNew);
  $('#btn-trash').addEventListener('click', openTrash);
  $('#btn-empty-trash').addEventListener('click', emptyTrash);
  $('#form-new').addEventListener('submit', saveNew);
  document.querySelectorAll('[data-close]').forEach((b) => b.addEventListener('click', () => b.closest('dialog').close()));
  $('#dlg-img').addEventListener('click', () => $('#dlg-img').close());
  $('#filters').addEventListener('click', (e) => {
    const f = e.target.dataset && e.target.dataset.f;
    if (!f || f === state.filter) return;
    state.filter = f;
    localStorage.setItem('filter', f);
    loadList();
  });
  const search = $('#search');
  search.addEventListener('input', () => { state.query = search.value; renderList(); });
  search.addEventListener('keydown', (e) => {
    if (e.key === 'Escape' && search.value) { e.preventDefault(); search.value = ''; state.query = ''; renderList(); }
  });
  $('#btn-perm').addEventListener('click', async () => {
    try { perm = await api('/api/permission/request', { method: 'POST' }); } catch (e) { toast(e.message, true); return; }
    if (perm.screen === 'granted') { $('#perm').hidden = true; toast('İzin var'); return; }
    toast('Ayarlar\'da Evidence\'ı açın, sonra "Yeniden başlat"');
  });
  $('#btn-relaunch').addEventListener('click', async () => {
    try { await api('/api/relaunch', { method: 'POST' }); toast('Yeniden başlatılıyor…'); } catch (e) { toast(e.message, true); }
  });
  $('#btn-snap').addEventListener('click', (e) => {
    if (perm.screen === 'denied') { window.evidenceNeedPermission(); return; }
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

wire();
loadInfo();
loadPermission();
refresh(true);
