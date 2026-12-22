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
  list: [],
  selected: null, // bulgu no
  detail: null,
  shots: [], // yeni bulgu formundaki görseller: {blob, url}
};

const $ = (sel, root = document) => root.querySelector(sel);

// el: güvenli DOM kurucu (metin her zaman textContent ile girer).
function el(tag, attrs = {}, ...kids) {
  const n = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (v == null || v === false) continue;
    if (k === 'class') n.className = v;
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

let toastTimer;
function toast(msg, bad = false) {
  const t = $('#toast');
  t.textContent = msg;
  t.className = 'toast' + (bad ? ' bad' : '');
  t.hidden = false;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { t.hidden = true; }, bad ? 6000 : 2500);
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

/* ---------- projeler ---------- */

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
      class: 'proj' + (p.name === state.project ? ' on' : ''),
      onclick: () => selectProject(p.name),
      title: `${p.active} aktif, ${p.fixed} onay bekliyor, toplam ${p.total}`,
    },
      el('span', { class: 'name' }, p.name),
      p.fixed ? el('span', { class: 'badge fixed' }, p.fixed) : null,
      p.active ? el('span', { class: 'badge' }, p.active) : null,
    ));
  }
  const dl = $('#project-names');
  dl.replaceChildren(...state.projects.map((p) => el('option', { value: p.name })));
  $('#project-title').textContent = state.project || '—';
}

function selectProject(name) {
  if (name === state.project) return;
  state.project = name;
  localStorage.setItem('project', name);
  state.selected = null;
  state.detail = null;
  renderProjects();
  renderDetail();
  loadList();
}

/* ---------- liste ---------- */

async function loadList(force = true) {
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
  document.querySelectorAll('#filters button').forEach((b) => b.classList.toggle('on', b.dataset.f === state.filter));
  if (!state.list.length) {
    const msg = { active: 'Aktif bulgu yok.', fixed: 'Onay bekleyen bulgu yok.', all: 'Bu projede bulgu yok.' }[state.filter];
    box.append(el('div', { class: 'list-empty' }, msg));
    return;
  }
  // en yeni üstte
  for (const f of [...state.list].reverse()) {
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

/* ---------- ayrıntı ---------- */

async function selectFinding(id) {
  state.selected = id;
  renderList();
  await loadDetail();
}

// loadDetail: onlyIfChanged ise bulgu değişmediğinde yeniden çizmez (not alanı ve görseller korunur).
async function loadDetail(onlyIfChanged = false) {
  const before = JSON.stringify(state.detail);
  if (!state.selected) {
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
    await api('/api/status', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ project: f.project, id: f.id, status, note }),
    });
    toast(status ? `#${f.id} → ${STATUS[status]}` : 'Not eklendi');
    await refresh(true);
  } catch (e) { toast(e.message, true); }
}

function section(title, body) {
  if (!body) return null;
  return el('div', { class: 'card' }, el('h3', {}, title), el('p', {}, body));
}

function renderDetail() {
  const pane = $('#detail');
  const f = state.detail;
  if (!f) {
    pane.replaceChildren(el('div', { class: 'empty' }, 'Soldan bir bulgu seçin ya da ', el('kbd', {}, '⌘N'), ' ile yeni bulgu ekleyin.'));
    return;
  }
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

  const ctx = f.context && Object.keys(f.context).length
    ? el('div', { class: 'card' }, el('h3', {}, 'Bağlam'),
        el('table', { class: 'ctx' }, ...Object.entries(f.context).sort().map(([k, v]) =>
          el('tr', {}, el('td', {}, k), el('td', {}, v)))))
    : null;

  const shots = f.images && f.images.length
    ? el('div', { class: 'card' }, el('h3', {}, 'Ekran görüntüleri'),
        el('div', { class: 'shots' }, ...f.images.map((n) =>
          el('img', { src: imgURL(f, n), alt: n, loading: 'lazy', onclick: () => openImage(imgURL(f, n)) }))))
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
    shots,
    section('Açıklama', f.description),
    section('Beklenen', f.expected),
    section('Tekrarlama adımları', f.steps),
    ctx,
    hist,
  ));
}

function openImage(src) {
  $('#img-full').src = src;
  $('#dlg-img').showModal();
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
  )));
}

async function grab(path, btn) {
  const label = btn.textContent;
  btn.disabled = true;
  btn.textContent = path === '/api/snap' ? 'Bölge seçin…' : 'Okunuyor…';
  try {
    addShot(await api(path, { method: 'POST' }));
  } catch (e) {
    toast(e.message, true);
  } finally {
    btn.disabled = false;
    btn.textContent = label;
  }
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
    state.project = f.project;
    localStorage.setItem('project', f.project);
    if (state.filter === 'fixed') state.filter = 'active';
    state.selected = f.id;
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
    // AI arka planda durumu değiştirebilir: ayrıntı yalnız değiştiyse yeniden çizilir
    if (state.selected) await loadDetail(!withDetail);
  } catch (e) {
    if (e.status === 401) toast('Oturum düştü; uygulamayı yeniden başlatın', true);
  } finally {
    busy = false;
  }
}

/* ---------- kısayol ve sürüm ---------- */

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

  const drop = $('#drop');
  drop.addEventListener('dragover', (e) => { e.preventDefault(); drop.classList.add('over'); });
  drop.addEventListener('dragleave', () => drop.classList.remove('over'));
  drop.addEventListener('drop', (e) => {
    e.preventDefault();
    drop.classList.remove('over');
    [...e.dataTransfer.files].forEach(addShot);
  });
  // ⌘V: form açıkken panodaki görsel nereye yapıştırılırsa yapıştırılsın görsellere eklenir
  document.addEventListener('paste', (e) => {
    if (!$('#dlg-new').open) return;
    const files = [...(e.clipboardData?.items || [])].filter((i) => i.kind === 'file').map((i) => i.getAsFile());
    if (files.length) { e.preventDefault(); files.forEach(addShot); }
  });

  document.addEventListener('keydown', (e) => {
    const mod = e.metaKey || e.ctrlKey;
    if (mod && e.key.toLowerCase() === 'n') { e.preventDefault(); openNew(); }
    if (mod && e.key === 'Enter' && $('#dlg-new').open) { e.preventDefault(); $('#form-new').requestSubmit(); }
  });

  setInterval(() => { if (!document.hidden) refresh(false); }, 4000);
  document.addEventListener('visibilitychange', () => { if (!document.hidden) { refresh(false); loadPermission(); } });
  window.addEventListener('focus', loadPermission);
}

wire();
loadInfo();
loadPermission();
refresh(true);
