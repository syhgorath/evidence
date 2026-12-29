import { test } from 'node:test';
import assert from 'node:assert/strict';
import { ago, refreshAgo } from '../assets/js/ago.js';

const at = (min) => Date.parse('2026-12-26T08:00:00Z') + min * 60000;
const born = '2026-12-26T08:00:00Z';

test('ago: dakika, saat, gün', () => {
  assert.equal(ago(born, at(0)), 'şimdi');
  assert.equal(ago(born, at(34)), '34 dk önce');
  assert.equal(ago(born, at(60 * 20)), '20 sa önce');
  assert.equal(ago(born, at(60 * 24 * 3)), '3 gün önce');
});

test('refreshAgo: açık duran listede süre ilerler; değişmeyen yazıya dokunulmaz', () => {
  let writes = 0;
  const node = { dataset: { ago: born, agoPrefix: 'silindi ' }, set textContent(v) { writes++; this.shown = v; } };
  refreshAgo([node], at(34));
  assert.equal(node.shown, 'silindi 34 dk önce');
  node.shown = 'deleted 34 min ago'; // çeviri araya girdi
  refreshAgo([node], at(34));
  assert.equal(writes, 1);
  refreshAgo([node], at(60 * 24 * 3));
  assert.equal(node.shown, 'silindi 3 gün önce');
});
