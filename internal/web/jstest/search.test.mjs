// Arama kuralı Go tarafındaki store.Match ile aynı olmalı (internal/store/edit_test.go TestMatch ile aynı örnekler).
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fold, matches, passesFilters, sortForList } from '../assets/js/search.js';

const f = {
  id: 7, title: 'Sunucu KARTINDA ad taşıyor', description: 'İstanbul sunucusu',
  context: { ekran: 'Sunucular' }, history: [{ note: 'css düzeltildi' }],
};

test('fold: Türkçe büyük/küçük harf ve ı/i', () => {
  assert.equal(fold('İSTANBUL Iğdır'), 'istanbul iğdir');
  assert.equal(fold(undefined), '');
});

test('matches: store.Match ile aynı sonuçlar', () => {
  const cases = {
    '': true, 'kartında': true, 'KARTINDA TAŞIYOR': true, 'istanbul': true, 'tasiyor': false,
    'ekran=sunucular': true, 'css': true, '#7': true, '#8': false, 'kart #7 sunucular': true, 'yok': false,
  };
  for (const [q, want] of Object.entries(cases)) assert.equal(matches(f, q), want, q);
});

test('matches: eksik alanlar hata vermez', () => {
  assert.equal(matches({ id: 1, title: 'x' }, 'x'), true);
});

test('matches: etiketler (store.Match TestMatchTags ile aynı)', () => {
  const t = { id: 1, title: 'x', tags: ['arayüz', 'css'] };
  assert.equal(matches(t, 'ARAYÜZ'), true);
  assert.equal(matches(t, 'css x'), true);
  assert.equal(matches(t, 'js'), false);
});

test('passesFilters: kaynak ve görsel', () => {
  const ai = { source: 'ai', images: [] }, user = { source: 'user', images: ['shot-1.png'] }, old = {};
  assert.equal(passesFilters(ai, { source: 'ai' }), true);
  assert.equal(passesFilters(user, { source: 'ai' }), false);
  assert.equal(passesFilters(old, { source: 'user' }), true); // kaynaksız eski kayıt "sen" sayılır
  assert.equal(passesFilters(ai, { imagesOnly: true }), false);
  assert.equal(passesFilters(user, { imagesOnly: true, source: 'user' }), true);
  assert.equal(passesFilters(ai), true);
});

test('sortForList: yüksek önce, aynı öncelikte yeni önce; girdi değişmez', () => {
  const list = [{ id: 1 }, { id: 2, priority: 'low' }, { id: 3, priority: 'high' }, { id: 4 }, { id: 5, priority: 'high' }];
  assert.deepEqual(sortForList(list).map((f) => f.id), [5, 3, 4, 1, 2]);
  assert.deepEqual(list.map((f) => f.id), [1, 2, 3, 4, 5]);
});
