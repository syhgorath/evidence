// Ayrıntı paneli: durum düğmeleri, düzenleme formu, silme, geçmiş.

import { isSystemNote } from './i18ndata.js';
import { $, api, confirmDialog, contextText, el, fmtTime, parseContext, pill, postJSON, state, toast } from './core.js';
import { renderList } from './list.js';
import { refresh } from './refresh.js';
import { copyMarkdown, priorityBadge, searchTag, setArchived, tagChips } from './meta.js';
import { shotsCard } from './shots.js';
import { xrayCard } from './xray.js';
import { loadTrash } from './sidebar.js';

/* ---------- ayrıntı ---------- */

export async function selectFinding(id) {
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
export async function loadDetail(onlyIfChanged = false) {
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

export async function setStatus(status, note, needNote) {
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

export async function deleteFinding() {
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

export function section(title, body) {
  if (!body) return null;
  return el('div', { class: 'card' }, el('h3', {}, title), el('p', { translate: 'no' }, body));
}



export function renderDetail() {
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
    acts.push(el('button', { class: 'btn', onclick: () => toggleArchive(f) }, f.archived ? 'Arşivden çıkar' : 'Arşivle'));
  }
  acts.push(el('span', { class: 'spacer' }));
  acts.push(el('button', { class: 'btn', title: 'Markdown olarak panoya kopyala (issue için)',
    onclick: () => copyMarkdown({ project: f.project, id: f.id }, `#${f.id}`) }, '⧉ Markdown'));
  acts.push(el('button', { class: 'btn', onclick: () => { state.editing = true; renderDetail(); } }, 'Düzenle'));
  acts.push(el('button', { class: 'btn danger', onclick: deleteFinding }, 'Sil'));

  const ctx = f.context && Object.keys(f.context).length
    ? el('div', { class: 'card' }, el('h3', {}, 'Bağlam'),
        el('table', { class: 'ctx' }, ...Object.entries(f.context).sort().map(([k, v]) =>
          el('tr', { translate: 'no' }, el('td', {}, k), el('td', {}, v)))))
    : null;

  const hist = el('div', { class: 'card' }, el('h3', {}, 'Geçmiş'),
    el('ul', { class: 'hist' }, ...f.history.map((e) => el('li', {},
      el('span', { class: 'when' }, fmtTime(e.at)),
      el('span', { class: 'by' + (e.by === 'ai' ? ' ai' : '') }, e.by === 'ai' ? 'AI' : 'Sen'),
      el('span', { class: 'what' }, e.status ? pill(e.status) : null, e.status && e.note ? '  ' : '', e.note ? el('span', { translate: isSystemNote(e.note) ? null : 'no' }, e.note) : '',
        e.commit ? el('code', { class: 'commit', title: 'Commit' }, e.commit.slice(0, 7)) : null,
        e.files && e.files.length ? el('div', { class: 'files' }, ...e.files.map((f) => el('code', {}, f))) : null),
    ))),
    el('div', { class: 'note-row' },
      el('textarea', { id: 'note', rows: 2, placeholder: 'Not (yeniden açarken ne eksik kaldığını yazın; AI bunu okur)' }),
      el('button', { class: 'btn', onclick: () => setStatus('', noteVal(), true) }, 'Not ekle'),
    ),
  );

  pane.replaceChildren(el('div', { class: 'd-wrap' },
    el('div', { class: 'd-head' }, el('h2', { translate: 'no' }, f.title), pill(f.status)),
    el('div', { class: 'd-sub' },
      `#${f.id} · ${f.project} · ${f.source === 'ai' ? 'AI kaydetti' : 'sen kaydettin'} · ${fmtTime(f.created_at)}`,
      f.archived ? ' · arşivde' : ''),
    (f.priority || (f.tags && f.tags.length))
      ? el('div', { class: 'd-meta' }, priorityBadge(f.priority), ...tagChips(f.tags, searchTag)) : null,
    el('div', { class: 'actions' }, ...acts),
    shotsCard(f),
    xrayCard(f),
    section('Açıklama', f.description),
    section('Beklenen', f.expected),
    section('Tekrarlama adımları', f.steps),
    ctx,
    hist,
  ));
}

export function renderEditForm(pane, f) {
  const field = (label, name, value, rows) => el('label', {}, label,
    rows ? el('textarea', { name, rows, value }) : el('input', { name, value, maxlength: 200, required: true }));
  const err = el('div', { class: 'err', hidden: true });
  const form = el('form', { class: 'edit-form card', onsubmit: (e) => { e.preventDefault(); saveEdit(form, err); } },
    field('Başlık', 'title', f.title),
    field('Açıklama', 'description', f.description || '', 4),
    field('Beklenen', 'expected', f.expected || '', 2),
    field('Tekrarlama adımları', 'steps', f.steps || '', 3),
    el('div', { class: 'row2' },
      el('label', {}, 'Öncelik', prioritySelect(f.priority)),
      el('label', { class: 'grow' }, 'Etiketler ', el('span', { class: 'muted' }, '(virgülle)'),
        el('input', { name: 'tags', value: (f.tags || []).join(', '), autocomplete: 'off' }))),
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

export async function saveEdit(form, err) {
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
      priority: form.priority.value, tags: form.tags.value.split(',').map((t) => t.trim()).filter(Boolean),
    });
    state.editing = false;
    toast(`#${f.id} kaydedildi`);
    await refresh(true);
  } catch (e) { err.textContent = e.message; err.hidden = false; }
}

// prioritySelect: düzenleme formundaki öncelik seçimi (yeni bulgu formundakiyle aynı değerler).
function prioritySelect(current) {
  const opt = (v, label) => el('option', { value: v, selected: (current || '') === v }, label);
  return el('select', { name: 'priority' }, opt('', 'Normal'), opt('high', 'Yüksek'), opt('low', 'Düşük'));
}

async function toggleArchive(f) {
  if (await setArchived(f, !f.archived)) await refresh(true);
}
