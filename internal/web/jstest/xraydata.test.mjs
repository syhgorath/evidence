import { test } from 'node:test';
import assert from 'node:assert/strict';
import { describeElem, metaLines, pickXRay } from '../assets/js/xraydata.js';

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
