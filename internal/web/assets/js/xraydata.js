// X-ray verisi: öğe tanımı (Go store.XRayElem.Describe ile aynı biçim) ve kaydedilecek parçaların seçimi.
// Saf modül: DOM yok, Node ile test edilir.

// describeElem: AXButton "Kaydet" değer="…" id=… #save .btn.primary @ 812,440 240×32 [AXWindow › AXGroup]
export function describeElem(e) {
  const parts = [e.subrole ? `${e.role}/${e.subrole}` : (e.role || '')];
  for (const v of [e.title, e.label]) if (v) parts.push(JSON.stringify(v));
  if (e.value) parts.push(`değer=${JSON.stringify(e.value)}`);
  if (e.identifier) parts.push('id=' + e.identifier);
  if (e.dom_id) parts.push('#' + e.dom_id);
  if (e.dom_classes && e.dom_classes.length) parts.push('.' + e.dom_classes.join('.'));
  if (e.frame) parts.push(`@ ${e.frame.x},${e.frame.y} ${e.frame.w}×${e.frame.h}`);
  if (e.path) parts.push(`[${e.path}]`);
  return parts.join(' ');
}

// pickXRay: kullanıcının önizlemede seçtiği parçalar. meta: uygulama/pencere/adres/bölge; hepsi kapalıysa null.
// frames: formdaki görsellerin yakalamadaki numaraları (izleme kareleri; elle eklenen 0); zaman çizgisinin görsel
// numaraları bunlara göre yeniden sıralanır.
export function pickXRay(x, { meta = true, elements = true, text = true, timeline = true } = {}, frames = null) {
  if (!x) return null;
  const out = { source: x.source };
  if (meta) {
    for (const k of ['app', 'window', 'url', 'document', 'region']) if (x[k]) out[k] = x[k];
  }
  if (elements && x.elements && x.elements.length) out.elements = x.elements;
  if (text && x.text && x.text.length) out.text = x.text;
  if (x.extra && x.extra.length && meta) out.extra = x.extra;
  if (timeline && x.timeline && x.timeline.length) out.timeline = frames ? remapTimeline(x.timeline, frames) : x.timeline;
  return Object.keys(out).length > 1 ? out : null;
}

// remapTimeline: görsel çıkarılınca/yer değişince olayların görsel numaraları (kaldırılan görsele işaret eden: 0).
export function remapTimeline(timeline, frames) {
  return timeline.map((e) => {
    const pos = e.shot ? frames.indexOf(e.shot) : -1;
    const out = { ...e };
    if (pos >= 0) out.shot = pos + 1; else delete out.shot;
    return out;
  });
}

// TL_KINDS: Go store.timelineKinds ile aynı (store/timeline_kinds_test.go denetler).
export const TL_KINDS = { click: 'TIK', ui: 'ARAYÜZ', text: 'YAZI', frame: 'KARE', note: 'NOT', proc: 'SÜREÇ', net: 'AĞ', log: 'GÜNLÜK', state: 'DURUM' };

// tlTime: kaydın başından saniye, Go TimelineEvent.Line ile aynı biçim (+2.10).
export const tlTime = (ms) => `+${Math.floor(ms / 1000)}.${String(Math.floor((ms % 1000) / 10)).padStart(2, '0')}`;

// watchedName: kaydın başındaki nottan izlenenin adı: seçilen öğe ('izlenen: Button "Merge"') ya da takip edilen iş.
function watchedName(timeline) {
  for (const e of timeline) {
    if (e.kind !== 'note') continue;
    const m = /^takip edilen: (.+)$/s.exec(e.text) || /^izlenen: \S+ "(.*)"$/s.exec(e.text);
    if (m) return m[1].replace(/\\n/g, ' ').replace(/\\(["\\])/g, '$1').slice(0, 60);
  }
  return '';
}

// suggestTitle: izleme kaydından başlık önerisi: izlenenin adı ve son yeni çıkan yazı ("Merge: Kuyruk koşusu durdu");
// ikisi de yoksa son yeni öğe. Kaydın kendi özet satırları ("+ … ve 16 satır daha") yazı sayılmaz.
export function suggestTitle(timeline) {
  const rev = [...(timeline || [])].reverse();
  const name = watchedName(timeline || []);
  const text = rev.find((e) => e.kind === 'text' && e.text.startsWith('+ ') && !e.text.startsWith('+ …'));
  if (text) return [name, text.text.slice(2).replace(/^"|"$/g, '')].filter(Boolean).join(': ').slice(0, 120);
  if (name) return name;
  const ui = rev.find((e) => e.kind === 'ui' && e.text.startsWith('yeni öğe: '));
  return ui ? ui.text.slice('yeni öğe: '.length).slice(0, 120) : '';
}

// metaLines: uygulama, pencere, adres, belge satırları.
export function metaLines(x) {
  const lines = [];
  if (x.app && x.app.name) lines.push(['Uygulama', [x.app.name, x.app.version].filter(Boolean).join(' ')]);
  if (x.window) lines.push(['Pencere', x.window]);
  if (x.url) lines.push(['Adres', x.url]);
  if (x.document) lines.push(['Belge', x.document]);
  return lines;
}
