import { test } from 'node:test';
import assert from 'node:assert/strict';
import { blockSize, clampRect, pixelateData, rectFrom } from '../assets/js/pixel.js';

test('rectFrom: ters yönde sürüklemede de pozitif boyut', () => {
  assert.deepEqual(rectFrom({ x: 10, y: 20 }, { x: 4, y: 5 }), { x: 4, y: 5, w: 6, h: 15 });
});

test('clampRect: görsel sınırına kırpar, boşsa null', () => {
  assert.deepEqual(clampRect({ x: -5.5, y: 2.2, w: 20, h: 3 }, 10, 10), { x: 0, y: 2, w: 10, h: 4 });
  assert.equal(clampRect({ x: 20, y: 0, w: 5, h: 5 }, 10, 10), null);
});

test('blockSize: sınırlar içinde', () => {
  assert.equal(blockSize(100, 100), 12);
  assert.equal(blockSize(1024, 768), 20);
  assert.equal(blockSize(6000, 4000), 48);
});

test('pixelateData: her blok tek renk, ortalama doğru, ayrıntı kalmaz', () => {
  const w = 4, h = 2, block = 2;
  const d = new Uint8ClampedArray(w * h * 4);
  // sol blok: siyah ve beyaz piksellerden oluşan desen; sağ blok: düz kırmızı
  const px = (x, y, r, g, b) => { const i = (y * w + x) * 4; d[i] = r; d[i + 1] = g; d[i + 2] = b; d[i + 3] = 100; };
  px(0, 0, 0, 0, 0); px(1, 0, 255, 255, 255); px(0, 1, 255, 255, 255); px(1, 1, 0, 0, 0);
  for (const [x, y] of [[2, 0], [3, 0], [2, 1], [3, 1]]) px(x, y, 200, 10, 10);
  pixelateData(d, w, h, block);
  const at = (x, y) => Array.from(d.slice((y * w + x) * 4, (y * w + x) * 4 + 4));
  for (const [x, y] of [[0, 0], [1, 0], [0, 1], [1, 1]]) assert.deepEqual(at(x, y), [128, 128, 128, 255]);
  for (const [x, y] of [[2, 0], [3, 1]]) assert.deepEqual(at(x, y), [200, 10, 10, 255]);
});

test('arrowHead: uç noktada, ok yönünün iki yanında, simetrik', async () => {
  const { arrowHead } = await import('../assets/js/pixel.js');
  const [a, b] = arrowHead(0, 0, 100, 0, 10); // sağa doğru ok
  assert.ok(a.x < 100 && b.x < 100, 'kanatlar ucun gerisinde');
  assert.ok(Math.abs(a.x - b.x) < 1e-9 && Math.abs(a.y + b.y) < 1e-9, 'x eksenine göre simetrik');
  assert.ok(Math.abs(Math.hypot(100 - a.x, a.y) - 10) < 1e-9, 'uç uzunluğu size');
});
