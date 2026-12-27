/* Datos de ejemplo, creados por las mismas rutas que usa el panel. */
import type { createServer } from './server/index.ts';

type Server = ReturnType<typeof createServer>;

const picture = (from: string, to: string, label: string) =>
  `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 640 400"><defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop stop-color="${from}"/><stop offset="1" stop-color="${to}"/></linearGradient></defs><rect width="640" height="400" fill="url(#g)"/><path d="M220 400V230a100 100 0 0 1 200 0v170" fill="#fff" fill-opacity=".18"/><text x="320" y="70" font-family="sans-serif" font-size="34" font-weight="700" text-anchor="middle" fill="#fff">${label}</text></svg>`;

const files: [app: string, path: string, type: string, content: string][] = [
  ['online-store', 'products/chair.svg', 'image/svg+xml', picture('#0c7c6a', '#62d5bd', 'Chair')],
  ['online-store', 'products/lamp.svg', 'image/svg+xml', picture('#e9a21b', '#d9573f', 'Lamp')],
  ['online-store', 'banners/spring.svg', 'image/svg+xml', picture('#3c6fb0', '#84527f', 'Spring sale')],
  ['online-store', 'catalog.csv', 'text/csv', 'sku,name,price\nCH-1,Chair,89\nLA-2,Lamp,35\n'],
  ['online-store', 'notes.txt', 'text/plain', 'Everything here lives in your browser. Upload, delete and explore.\n'],
  ['blog', '2026/cover.svg', 'image/svg+xml', picture('#2b4a53', '#0c7c6a', 'Hello, world')],
  ['blog', 'post.md', 'text/markdown', '# A gate for your files\n\nEach app keeps to its own space.\n'],
];

export async function seed(server: Server) {
  const send = async (method: string, url: string, data?: unknown) => {
    const reply = await server(method, url, new Blob([data === undefined ? '' : JSON.stringify(data)]));
    if (reply.status >= 400) throw new Error(`demo seed: ${method} ${url} ${reply.body}`);
    return typeof reply.body === 'string' ? JSON.parse(reply.body) : undefined;
  };
  await send('POST', '/buckets', { name: 'Demo storage', endpoint: 'https://s3.example.com', region: 'gra', bucket: 'demo', accessKey: 'DEMO', secret: 'not-a-real-secret', pathStyle: false });
  const [bucket] = await send('GET', '/buckets');
  await send('POST', '/apps', { name: 'Online store', slug: 'online-store', bucketId: bucket.id });
  await send('POST', '/apps', { name: 'Blog', slug: 'blog', bucketId: bucket.id });
  for (const [app, path, type, content] of files) await server('PUT', `/apps/${app}/object?path=${encodeURIComponent(path)}`, new Blob([content], { type }), type);
  await send('POST', '/users', { username: 'ana', password: 'correct-horse-battery' });
  await send('POST', '/users', { username: 'svc-store' });
  await send('PUT', '/apps/online-store/access/ana', { read: true, write: true, delete: false, manage: true });
  await send('PUT', '/apps/online-store/access/svc-store', { read: true, write: true, delete: true, manage: false });
  await send('POST', '/account/tokens', { name: 'production server', days: 90 });
  await send('POST', '/cdns', { slug: 'assets', name: 'Public assets', domain: 'cdn.example.com', cache: 'ttl', maxAge: 3600, rateLimit: 600, burst: 100, cors: '*', mounts: [{ path: 'img', app: 'online-store', folder: 'products' }] });
}
