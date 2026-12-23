import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { folderName, slug } from '../assets/js/slug.js';

// Go store.SlugFromName ile aynı örnekler (internal/store/testdata/slug_cases.json).
test('slug: Go ile aynı sonuç', () => {
  const cases = JSON.parse(readFileSync(new URL('../../store/testdata/slug_cases.json', import.meta.url), 'utf8'));
  for (const [input, want] of cases) assert.equal(slug(input), want, input);
});

test('folderName', () => {
  assert.equal(folderName('/Users/z/Developer/GitArc/'), 'GitArc');
  assert.equal(folderName('~/Developer/sshpocket'), 'sshpocket');
  assert.equal(folderName(''), '');
});
