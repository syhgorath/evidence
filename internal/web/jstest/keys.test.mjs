import { test } from 'node:test';
import assert from 'node:assert/strict';
import { keyName, labelFromSpec, specFromEvent } from '../assets/js/keys.js';

test('keyName: fiziksel tuş adları', () => {
  assert.equal(keyName('KeyE'), 'e');
  assert.equal(keyName('Digit2'), '2');
  assert.equal(keyName('F12'), 'f12');
  assert.equal(keyName('F13'), null);
  assert.equal(keyName('Space'), 'space');
  assert.equal(keyName('BracketLeft'), null);
});

test('specFromEvent: Go parseHotkey ile aynı biçim, en az bir değiştirici', () => {
  assert.equal(specFromEvent({ code: 'KeyE', ctrlKey: true, altKey: true }), 'ctrl+alt+e');
  assert.equal(specFromEvent({ code: 'Digit2', metaKey: true, shiftKey: true }), 'shift+cmd+2');
  assert.equal(specFromEvent({ code: 'KeyE' }), null);
  assert.equal(specFromEvent({ code: 'ShiftLeft', shiftKey: true }), null);
});

test('labelFromSpec: macOS sembolleri ve sırası (Go hotkeySpec.Label ile aynı)', () => {
  assert.equal(labelFromSpec('ctrl+alt+e'), '⌃⌥E');
  assert.equal(labelFromSpec('cmd+shift+2'), '⇧⌘2');
  assert.equal(labelFromSpec('alt+space'), '⌥SPACE');
  assert.equal(labelFromSpec('off'), '');
});
