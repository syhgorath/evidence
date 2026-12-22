// Ayarlar penceresi: kısayolu tuşlara basarak kaydetme / kapatma, oturum açılışında başlatma.

import { $, api, el, postJSON, toast } from './core.js';
import { labelFromSpec, specFromEvent } from './keys.js';
import { loadInfo } from './system.js';

const LOGIN = {
  enabled: 'Açık',
  disabled: 'Kapalı',
  requires_approval: 'Onay bekliyor: Sistem Ayarları › Genel › Giriş Öğeleri\'nde Evidence\'ı açın',
  unsupported: 'Yalnız Evidence.app içinde (macOS 13+)',
};

let recording = null; // kaydedilen yeni kısayol ("ctrl+alt+e")

export async function openSettings() {
  let s;
  try { s = await api('/api/settings'); } catch (e) { toast(e.message, true); return; }
  recording = null;
  render(s);
  $('#dlg-settings').showModal();
}

// mcpSection: çalışan AI bağlantıları; eski sürümle çalışanlar işaretlenir.
function mcpSection(conns) {
  const rows = conns.map((c) => el('li', { class: c.outdated ? 'old' : '' },
    el('b', {}, c.project), ` · ${c.build} · ${new Date(c.started).toLocaleTimeString('tr-TR', { hour: '2-digit', minute: '2-digit' })}'den beri`,
    c.outdated ? el('div', { class: 'err' }, 'Eski sürüm: Claude Code\'da /mcp ile yeniden bağlanın ya da yeni oturum açın.') : null));
  return el('section', { class: 'set-row' },
    el('h3', {}, 'AI bağlantıları'),
    conns.length ? el('ul', { class: 'mcp-list' }, ...rows)
      : el('p', { class: 'muted' }, 'Şu an bağlı AI oturumu yok. Bağlamak için: evidence link -repo <proje klasörü>'));
}

async function render(s) {
  const conns = await api('/api/mcp').catch(() => []);
  const body = $('#settings-body');
  const hkText = el('b', { id: 'hk-current' }, s.hotkey_label || (s.hotkey === 'off' ? 'kapalı' : '—'));
  const rec = el('button', { type: 'button', class: 'btn', id: 'hk-record', disabled: !s.supported,
    onclick: () => startRecording(rec) }, 'Yeni kısayol kaydet');
  const off = el('button', { type: 'button', class: 'btn', disabled: !s.supported || s.hotkey === 'off',
    onclick: () => saveHotkey('off') }, 'Kapat');
  const login = el('input', { type: 'checkbox', id: 'login-item', checked: s.login_item === 'enabled',
    disabled: s.login_item === 'unsupported', onchange: (e) => saveLogin(e.target.checked) });
  body.replaceChildren(
    el('section', { class: 'set-row' },
      el('h3', {}, 'Hızlı kayıt kısayolu'),
      el('p', {}, 'Şu an: ', hkText, s.hotkey_error ? el('span', { class: 'err' }, ' — ' + s.hotkey_error) : null),
      el('div', { class: 'set-actions' }, rec, off),
      s.hotkey_from_env ? el('p', { class: 'muted' }, 'EVIDENCE_HOTKEY tanımlı: buradaki değişiklik bir sonraki açılışta onun yerine geçmez.') : null,
      s.supported ? null : el('p', { class: 'muted' }, 'Kısayol yalnız Evidence.app içinde çalışır.'),
    ),
    el('section', { class: 'set-row' },
      el('h3', {}, 'Oturum açılışında başlat'),
      el('label', { class: 'check' }, login, ' Mac açılınca Evidence menü çubuğunda başlasın'),
      el('p', { class: 'muted', id: 'login-state' }, LOGIN[s.login_item] || s.login_item),
    ),
    mcpSection(conns),
  );
}

function startRecording(btn) {
  btn.textContent = 'Tuşlara basın… (Esc vazgeçer)';
  btn.classList.add('primary');
  const onKey = (e) => {
    e.preventDefault();
    e.stopPropagation();
    if (e.key === 'Escape') return stop('Yeni kısayol kaydet');
    const spec = specFromEvent(e);
    if (!spec) { btn.textContent = 'En az bir değiştirici (⌃ ⌥ ⇧ ⌘) ve harf/rakam/F tuşu'; return; }
    stop('Yeni kısayol kaydet');
    saveHotkey(spec);
  };
  const stop = (label) => {
    window.removeEventListener('keydown', onKey, true);
    btn.textContent = label;
    btn.classList.remove('primary');
  };
  window.addEventListener('keydown', onKey, true);
}

async function saveHotkey(spec) {
  try {
    const r = await postJSON('/api/settings/hotkey', { hotkey: spec });
    toast(spec === 'off' ? 'Kısayol kapatıldı' : `Kısayol: ${r.hotkey_label || labelFromSpec(spec)}`);
    await loadInfo();
    render(await api('/api/settings'));
  } catch (e) { toast(e.message, true); }
}

async function saveLogin(on) {
  try {
    const s = await postJSON('/api/settings/login-item', { enabled: on });
    render(s);
  } catch (e) {
    toast(e.message, true);
    render(await api('/api/settings'));
  }
}
