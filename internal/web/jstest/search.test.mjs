// Arama kuralı Go tarafındaki store.Match ile aynı olmalı (internal/store/edit_test.go TestMatch ile aynı örnekler).
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { fold, matches } from '../assets/js/search.js';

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
