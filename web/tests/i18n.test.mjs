import assert from 'node:assert/strict';
import { globSync, readFileSync } from 'node:fs';
import { test } from 'node:test';
import { es } from '../src/locales/es.ts';

const root = new URL('../../', import.meta.url);
const literal = `('(?:\\\\.|[^'\\\\\\n])*'|"(?:\\\\.|[^"\\\\\\n])*")`;
const unquote = (quoted) => quoted.slice(1, -1).replace(/\\(['"\\])/g, '$1');
const sentence = (text) => `${text[0].toUpperCase()}${text.slice(1)}.`;

function texts(files, mark) {
  return globSync(files, { cwd: root, exclude: ['**/*_test.go'] }).flatMap((file) => {
    const code = readFileSync(new URL(file.replaceAll('\\', '/'), root), 'utf8');
    return [...code.matchAll(new RegExp(mark, 'g'))].map((match) => unquote(match[1]));
  });
}

/* The panel marks each text with t() or msg(). The server answers with fixed sentences: those the panel can receive are read from the Go code. */
const used = new Set([
  ...texts('web/src/**/*.{ts,tsx}', `\\b(?:t|msg)\\(\\s*${literal}`),
  ...texts('internal/**/*.go', `fault\\.Rule\\(${literal}`).map(sentence),
  ...texts('internal/{access,objects}/*.go', `errors\\.New\\(${literal}`).map(sentence),
  ...texts('internal/httpx/status.go', `http\\.Status\\w+, ${literal}`).map(sentence),
  ...texts('internal/panel/*.go', `(?:invalid\\(|httpError\\{http\\.Status\\w+, |return http\\.StatusForbidden, )${literal}`),
]);

const placeholders = (text) => (text.match(/\{\w+\}/g) ?? []).sort().join();

test('every text has a Spanish translation and none is left over', () => {
  assert.deepEqual([...used].filter((text) => !(text in es)), [], 'missing in locales/es.ts');
  assert.deepEqual(Object.keys(es).filter((key) => !used.has(key)), [], 'unused in locales/es.ts');
});

test('translations keep the placeholders of the English text', () => {
  for (const [english, spanish] of Object.entries(es)) assert.equal(placeholders(spanish), placeholders(english), english);
});
