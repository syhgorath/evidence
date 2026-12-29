// Periyodik yenileme: veri değişmediyse yeniden çizmez.

import { refreshAgo } from './ago.js';
import { state, toast } from './core.js';
import { loadDetail } from './detail.js';
import { loadList } from './list.js';
import { loadProjects, loadTrash } from './sidebar.js';
import { loadMCP } from './system.js';

/* ---------- yenileme ---------- */

let busy = false;
export async function refresh(withDetail) {
  refreshAgo(document.querySelectorAll('[data-ago]')); // veri aynıysa liste yeniden çizilmez, süreler yine ilerler
  if (busy) return;
  busy = true;
  try {
    await loadProjects(withDetail);
    await loadList(withDetail);
    if (state.view === 'project') await loadTrash();
    loadMCP();
    // AI arka planda durumu değiştirebilir: ayrıntı yalnız değiştiyse yeniden çizilir
    if (state.selected) await loadDetail(!withDetail);
  } catch (e) {
    if (e.status === 401) toast('Oturum düştü; uygulamayı yeniden başlatın', true);
  } finally {
    busy = false;
  }
}
