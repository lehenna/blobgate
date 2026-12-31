import assert from 'node:assert/strict';
import { globSync, readFileSync } from 'node:fs';
import { test } from 'node:test';

const src = new URL('../src/', import.meta.url);

test('only src/ui imports the UI library', () => {
  const outside = globSync('**/*.{ts,tsx}', { cwd: src })
    .map((file) => file.replaceAll('\\', '/'))
    .filter((file) => !file.startsWith('ui/') && /from '@sillarui\/(core|react)/.test(readFileSync(new URL(file, src), 'utf8')));
  assert.deepEqual(outside, []);
});
