// La demo debe responder como Blobgate: el mismo recorrido contra el servidor
// real y contra el simulado, comparando códigos, mensajes y forma. Requiere Go.
import assert from 'node:assert/strict';
import { execFileSync, spawn } from 'node:child_process';
import { mkdtempSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import test, { after, before } from 'node:test';
import { createServer } from '../src/demo/server/index.ts';
import { emptyState } from '../src/demo/server/state.ts';

const root = join(import.meta.dirname, '../..');
const work = mkdtempSync(join(tmpdir(), 'blobgate-contract-'));
const admin = { username: 'admin', password: 'correct-horse-battery' };
const base = 'http://127.0.0.1:25620';
const processes = [];
let cookie = '';

const run = (name, args, env) => processes.push(spawn(join(work, name), args, { env: { ...process.env, ...env }, stdio: 'ignore' }));

before(async () => {
  for (const [name, pkg] of [['blobgate', './cmd/blobgate'], ['s3', './internal/s3test/cmd']]) execFileSync('go', ['build', '-o', join(work, name), pkg], { cwd: root });
  run('s3', []);
  run('blobgate', ['serve'], {
    BLOBGATE_MASTER_KEY: Buffer.alloc(32, 7).toString('base64'), BLOBGATE_ADMIN_PASSWORD: admin.password, BLOBGATE_DATA_DIR: join(work, 'data'),
    BLOBGATE_PANEL_ADDR: '127.0.0.1:25620', BLOBGATE_API_ADDR: '127.0.0.1:25630', BLOBGATE_CDN_ADDR: '127.0.0.1:25640',
  });
  for (let i = 0; i < 100; i++) {
    if (await fetch(`${base}/healthz`).then((r) => r.ok, () => false)) return;
    await new Promise((resolve) => setTimeout(resolve, 100));
  }
  throw new Error('Blobgate did not start');
}, { timeout: 180_000 });

after(() => {
  processes.forEach((p) => p.kill());
  rmSync(work, { recursive: true, force: true, maxRetries: 5 });
});

const real = async (method, path, body, type) => {
  const res = await fetch(`${base}/api${path}`, { method, body, headers: { cookie, ...(type && { 'Content-Type': type }) } });
  cookie = res.headers.getSetCookie().map((c) => c.split(';')[0]).join('; ') || cookie;
  return { status: res.status, text: await res.text() };
};

// La demo arranca con la sesión abierta; el servidor real, no.
const simulated = createServer({ ...emptyState(admin), session: null });
const demo = async (method, path, body, type) => {
  const reply = await simulated(method, path, new Blob([body ?? '']), type);
  return { status: reply.status, text: reply.body ? await new Response(reply.body).text() : '' };
};

/** Las claves y los tipos, no los valores: fechas, ids y versión difieren. */
const shape = (value) => {
  if (Array.isArray(value)) return value.map(shape);
  if (!value || typeof value !== 'object') return typeof value;
  return Object.fromEntries(Object.keys(value).sort().map((key) => [key, shape(value[key])]));
};
const parse = (text) => {
  try {
    return JSON.parse(text);
  } catch {
    return text;
  }
};

const bucket = { name: 'Local', endpoint: 'http://127.0.0.1:9100', region: 'gra', bucket: 'contract', accessKey: 'key', secret: 'secret', pathStyle: true };
const cdn = { slug: 'assets', name: 'Assets', domain: '', cache: 'ttl', maxAge: 60, rateLimit: 0, burst: 0, cors: '', mounts: [{ path: '', app: 'shop', folder: '' }] };
const perm = (change) => ({ read: false, write: false, delete: false, manage: false, ...change });
const file = (path) => `/apps/shop/object?path=${encodeURIComponent(path)}`;

// Los ids salen iguales porque ambos parten de vacío y crean en el mismo orden.
const scenario = (ids) => [
  ['GET', '/session'],
  ['POST', '/login', { username: 'admin', password: 'wrong-password-here' }],
  ['POST', '/login', admin],
  ['GET', '/session'],
  ['GET', '/buckets'],
  ['POST', '/buckets', { ...bucket, name: '' }],
  ['POST', '/buckets', { ...bucket, endpoint: 'ftp://nope' }],
  ['POST', '/buckets', bucket],
  ['POST', '/buckets', bucket],
  ['GET', '/buckets', undefined, 'keep-bucket'],
  ['POST', () => `/buckets/${ids.bucket}/test`],
  ['POST', '/apps', () => ({ name: 'Bad', slug: 'No Good', bucketId: ids.bucket })],
  ['POST', '/apps', () => ({ name: 'Shop', slug: 'shop', bucketId: ids.bucket })],
  ['POST', '/apps', () => ({ name: 'Inside', slug: 'inside', prefix: 'shop/sub', bucketId: ids.bucket })],
  ['POST', '/apps', { name: 'Lost', slug: 'lost', bucketId: 999 }],
  ['GET', '/apps'],
  ['DELETE', () => `/buckets/${ids.bucket}`],
  ['PUT', file('docs/a.txt'), 'raw:hello'],
  ['PUT', file('top.txt'), 'raw:hi'],
  ['PUT', file('../escape'), 'raw:x'],
  ['GET', '/apps/shop/files'],
  ['GET', '/apps/shop/files?path=docs/'],
  ['GET', file('top.txt')],
  ['GET', file('missing.txt')],
  ['DELETE', file('top.txt')],
  ['GET', '/apps/none/files'],
  ['POST', '/users', { username: 'x y', password: '' }],
  ['POST', '/users', { username: 'ana', password: 'short' }],
  ['POST', '/users', { username: 'root2', password: '', admin: true }],
  ['POST', '/users', { username: 'ana', password: 'correct-horse-battery' }, 'keep-ana'],
  ['POST', '/users', { username: 'ANA', password: '' }],
  ['GET', '/users'],
  ['PUT', '/apps/shop/access/ana', perm({ read: true })],
  ['PUT', '/apps/shop/access/nobody', perm({ read: true })],
  ['GET', '/apps/shop/access'],
  ['GET', () => `/users/${ids.ana}`],
  ['DELETE', '/users/1'],
  ['PATCH', '/users/1', { admin: false }],
  ['GET', '/users/999'],
  ['PATCH', '/apps/shop', {}],
  ['PATCH', '/apps/shop', { active: false }],
  ['GET', '/apps/shop/files'],
  ['PATCH', '/apps/shop', { active: true }],
  ['POST', '/account/tokens', { name: 'ci', days: 9999 }],
  ['POST', '/account/tokens', { name: 'ci', days: 30 }],
  ['POST', '/account/tokens', { name: 'panel', scope: 'manage' }],
  ['POST', '/account/tokens', { name: 'ci', scope: 'all' }],
  ['GET', '/account/tokens'],
  ['DELETE', '/account/tokens/999'],
  ['PUT', '/account/password', { current: 'nope-nope-nope', password: 'another-long-password' }],
  ['POST', '/cdns', { ...cdn, mounts: [] }],
  ['POST', '/cdns', { ...cdn, domain: 'bad domain' }],
  ['POST', '/cdns', { ...cdn, cors: 'nope' }],
  ['POST', '/cdns', cdn],
  ['POST', '/cdns', cdn],
  ['GET', '/cdns'],
  ['PUT', '/cdns/assets', { ...cdn, name: 'Renamed' }],
  ['DELETE', '/cdns/assets'],
  ['DELETE', '/cdns/assets'],
  ['GET', '/system'],
  ['PUT', '/system/settings', { cdn: true, maxUploads: 0, trustedProxies: '' }],
  ['PUT', '/system/settings', { cdn: false, maxUploads: 8, trustedProxies: 'nonsense' }],
  ['PUT', '/system/settings', { cdn: false, maxUploads: 8, trustedProxies: '10.0.0.0/8' }],
  ['GET', '/system'],
  ['DELETE', '/system/settings'],
  ['DELETE', '/apps/shop'],
  ['DELETE', () => `/buckets/${ids.bucket}`],
  ['POST', '/logout'],
  ['GET', '/apps'],
  ['POST', '/login', { username: 'ana', password: 'correct-horse-battery' }],
  ['GET', '/users'],
];

async function play(send) {
  const ids = {};
  const out = [];
  for (const [method, path, body, keep] of scenario(ids)) {
    const url = typeof path === 'function' ? path() : path;
    const data = typeof body === 'function' ? body() : body;
    const raw = typeof data === 'string' && data.startsWith('raw:');
    const { status, text } = await send(method, url, raw ? data.slice(4) : data && JSON.stringify(data), raw ? 'text/plain' : data && 'application/json');
    const reply = parse(text);
    if (keep === 'keep-bucket') ids.bucket = reply[0].id;
    if (keep === 'keep-ana') ids.ana = reply.id;
    out.push({ step: `${method} ${url}`, status, reply });
  }
  return out;
}

test('the demo answers like Blobgate', { timeout: 120_000 }, async () => {
  const expected = await play(real);
  const actual = await play(demo);
  for (const [i, want] of expected.entries()) {
    const got = actual[i];
    assert.equal(got.status, want.status, `${want.step}: ${JSON.stringify(want.reply)} / ${JSON.stringify(got.reply)}`);
    if (want.reply?.error) assert.equal(got.reply.error, want.reply.error, want.step);
    else assert.deepEqual(shape(got.reply), shape(want.reply), want.step);
  }
});
