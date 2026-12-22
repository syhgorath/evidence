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
export function pickXRay(x, { meta = true, elements = true, text = true } = {}) {
  if (!x) return null;
  const out = { source: x.source };
  if (meta) {
    for (const k of ['app', 'window', 'url', 'document', 'region']) if (x[k]) out[k] = x[k];
  }
  if (elements && x.elements && x.elements.length) out.elements = x.elements;
  if (text && x.text && x.text.length) out.text = x.text;
  if (x.extra && x.extra.length && meta) out.extra = x.extra;
  return Object.keys(out).length > 1 ? out : null;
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
