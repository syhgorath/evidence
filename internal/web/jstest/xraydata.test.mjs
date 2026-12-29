import { test } from 'node:test';
import assert from 'node:assert/strict';
import { describeElem, metaLines, pickXRay, remapTimeline, suggestTitle, tlTime } from '../assets/js/xraydata.js';

test('describeElem: Go Describe ile aynı biçim', () => {
  assert.equal(describeElem({ role: 'AXButton', title: 'Kaydet', dom_id: 'save', dom_classes: ['btn', 'primary'],
    frame: { x: 812, y: 440, w: 240, h: 32 }, path: 'AXWindow › AXGroup' }),
  'AXButton "Kaydet" #save .btn.primary @ 812,440 240×32 [AXWindow › AXGroup]');
  assert.equal(describeElem({ role: 'AXTextField', subrole: 'AXSearchField', value: 'abc', identifier: 'q' }),
    'AXTextField/AXSearchField değer="abc" id=q');
});

test('pickXRay: seçilen parçalar; hepsi kapalıysa null', () => {
  const x = { source: 'macos', app: { name: 'Safari' }, window: 'W', region: { x: 1, y: 1, w: 2, h: 2 },
    elements: [{ role: 'AXButton' }], text: ['a'] };
  assert.deepEqual(pickXRay(x, { meta: false, text: false }), { source: 'macos', elements: [{ role: 'AXButton' }] });
  assert.deepEqual(Object.keys(pickXRay(x)), ['source', 'app', 'window', 'region', 'elements', 'text']);
  assert.equal(pickXRay(x, { meta: false, elements: false, text: false }), null);
  assert.equal(pickXRay(null), null);
});

test('metaLines', () => {
  assert.deepEqual(metaLines({ app: { name: 'KeyLab', version: '4.0' }, url: 'http://x' }),
    [['Uygulama', 'KeyLab 4.0'], ['Adres', 'http://x']]);
});

test('remapTimeline ve pickXRay: çıkarılan karenin satırı görselsiz, diğerleri yeni sırayla', () => {
  const tl = [{ t: 0, kind: 'click', text: 'Button "Merge"', shot: 1 }, { t: 20, kind: 'ui', text: 'x', shot: 2 },
    { t: 2100, kind: 'text', text: '+ "Kuyruk durdu"', shot: 3 }, { t: 2200, kind: 'note', text: 'n' }];
  // 2. kare çıkarıldı, sonra elle bir görsel eklendi (0)
  const out = remapTimeline(tl, [1, 3, 0]);
  assert.deepEqual(out.map((e) => e.shot), [1, undefined, 2, undefined]);
  assert.equal(tl[1].shot, 2, 'girdi değişmemeli');
  const x = pickXRay({ source: 'macos-izleme', timeline: tl }, {}, [3, 1]);
  assert.deepEqual(x.timeline.map((e) => e.shot), [2, undefined, 1, undefined]);
  assert.equal(pickXRay({ source: 's', timeline: tl }, { timeline: false }), null);
});

test('tlTime ve suggestTitle', () => {
  assert.equal(tlTime(0), '+0.00');
  assert.equal(tlTime(2104), '+2.10');
  assert.equal(tlTime(65432), '+65.43');
  assert.equal(suggestTitle([{ kind: 'text', text: '+ "Önce"' }, { kind: 'text', text: '+ "Kuyruk koşusu durdu"' }, { kind: 'text', text: '− "Merge"' }]), 'Kuyruk koşusu durdu');
  assert.equal(suggestTitle([{ kind: 'ui', text: 'yeni öğe: Group "HATA"' }]), 'Group "HATA"');
  assert.equal(suggestTitle([{ kind: 'text', text: '+ "Hata: bağlantı koptu"' }, { kind: 'text', text: '+ … ve 16 satır daha' }]), 'Hata: bağlantı koptu');
  const btn = { t: 0, kind: 'note', text: 'izlenen: Button "⬆ Push main"' };
  assert.equal(suggestTitle([btn, { kind: 'text', text: '− "Push main"' }, { kind: 'ui', text: 'yeni öğe: Group "Parabolik Git Dallanma Grafiği"' }]), '⬆ Push main');
  assert.equal(suggestTitle([btn, { kind: 'text', text: '+ "Kuyruk durdu"' }]), '⬆ Push main: Kuyruk durdu');
  assert.equal(suggestTitle([{ kind: 'note', text: 'izlenen: Button "\\"A\\" sil"' }]), '"A" sil');
  assert.equal(suggestTitle([{ kind: 'note', text: 'takip edilen: PR #387' }]), 'PR #387');
  assert.equal(suggestTitle([]), '');
  assert.equal(suggestTitle(undefined), '');
});

test('remapTimeline süreç ağacının girintisini korur', () => {
  const tl = [{ t: 0, kind: 'proc', text: 'git push', shot: 2 }, { t: 5, kind: 'net', text: 'bağlantı', depth: 1 }];
  const out = remapTimeline(tl, [2]);
  assert.equal(out[0].shot, 1);
  assert.equal(out[1].depth, 1);
});
