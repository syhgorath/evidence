// Kısayol, sürüm ve izin bilgisi; Go pencere katmanının çağırdığı window.evidence* kancaları.

import { $, api, el, state, toast } from './core.js';
import { addShot, clearShots, openNew, takePending } from './newform.js';
import { setXRay } from './xray.js';
import { suggestTitle } from './xraydata.js';

/* ---------- kısayol, sürüm, izin ---------- */

export async function loadInfo() {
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
export async function loadPermission() {
  try { state.perm = await api('/api/permission'); } catch { return; }
  const card = $('#perm');
  card.hidden = state.perm.screen !== 'denied';
  $('#btn-perm').hidden = !state.perm.canRequest;
  $('#btn-relaunch').hidden = !state.perm.canRelaunch;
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
// opts: { app: ön plandaki uygulama, returnAfter: pencere gizliydi → kayıttan sonra yeniden gizlen }
window.evidenceQuickCapture = async (id, opts = {}) => {
  try {
    const { blobs, xray } = await takePending(id);
    if (!$('#dlg-new').open) openNew({ quick: true, ...opts });
    else if (opts.watch) clearShots(); // Detay formu açıkken yeni hal (Detay ya da Durdur): eskisinin yerine
    state.liveWatch = !!opts.live; // Detay: izleme sürüyor; Kaydet izlemeyi bitirir, Vazgeç izlemeye döner
    if (opts.live) toast('İzleme sürüyor: Kaydet bulguyu kaydedip izlemeyi bitirir, Vazgeç izlemeye döner');
    // izleme: kareler numaralarıyla (zaman çizgisi onlara işaret eder); tek yakalama: tek görsel
    blobs.forEach((b, i) => addShot(b, opts.watch ? i + 1 : 0));
    setXRay(xray);
    const title = $('#form-new').title;
    if (opts.watch && !title.value) title.value = suggestTitle(xray && xray.timeline);
    title.focus();
  } catch (e) { toast(e.message, true); }
};
window.evidenceToast = (msg, bad) => toast(msg, bad);

// loadMCP: eski sürümle çalışan AI bağlantısı varsa kenar çubuğunda uyarı (tıklayınca Ayarlar).
export async function loadMCP() {
  const conns = await api('/api/mcp').catch(() => []);
  const old = conns.filter((c) => c.outdated).length;
  const w = $('#mcp-warn');
  w.hidden = !old;
  w.textContent = old ? `⚠ ${old} AI bağlantısı eski sürümde` : '';
}
