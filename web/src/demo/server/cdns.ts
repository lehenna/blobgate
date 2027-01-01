import type { Cdn } from '../../lib/types.ts';
import { done, duplicate, Fault, json, notFound, route } from './http.ts';
import { clean, mountPath, named } from './rules.ts';
import type { State } from './state.ts';

const YEAR = 31_536_000;
const DOMAIN = /^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)*$/;
const ORIGIN = /^https?:\/\/[A-Za-z0-9.-]+(:[0-9]{1,5})?$/;

function normalize(state: State, input: Cdn): Cdn {
  const { slug, name } = named(input.slug, input.name);
  const domain = clean(input.domain).toLowerCase().replace(/^\.+|\.+$/g, '');
  if (domain && !DOMAIN.test(domain)) throw new Fault('Invalid domain (example: cdn.example.com).');
  const cache = input.cache || 'ttl';
  const maxAge = input.maxAge || 3600;
  if (!['revalidate', 'ttl', 'immutable'].includes(cache) || maxAge < 0 || maxAge > YEAR) throw new Fault('Invalid cache settings.');
  const rateLimit = input.rateLimit || 0;
  if (rateLimit < 0 || rateLimit > 1e6 || input.burst < 0 || input.burst > 1e6) throw new Fault('Invalid request limit.');
  const cors = clean(input.cors).replace(/\/$/, '');
  if (cors && cors !== '*' && !ORIGIN.test(cors)) throw new Fault("Invalid CORS origin: use '*' or something like https://example.com.");
  const count = new Fault('Add between 1 and 50 folders, each with a different public path.');
  if (!input.mounts?.length || input.mounts.length > 50) throw count;
  const mounts = input.mounts.map((m) => ({ path: mountPath(m.path), app: m.app, folder: mountPath(m.folder) }));
  if (new Set(mounts.map((m) => m.path)).size !== mounts.length) throw count;
  if (mounts.some((m) => !state.apps.some((a) => a.slug === m.app))) throw new Fault('That app no longer exists.');
  return { slug, name, domain, cache, maxAge, rateLimit, burst: input.burst || rateLimit, cors, mounts: mounts.sort((a, b) => a.path.localeCompare(b.path)) };
}

const taken = (state: State, cdn: Cdn, except?: Cdn) => state.cdns.some((c) => c !== except && (c.slug === cdn.slug || (cdn.domain !== '' && c.domain === cdn.domain)));

export const cdnRoutes = [
  route('GET /cdns', 'admin', ({ state }) =>
    json({ listening: true, enabled: state.options.cdn, cdns: [...state.cdns].sort((a, b) => a.name.localeCompare(b.name)) })),
  route('POST /cdns', 'admin', async ({ state, json: body }) => {
    const cdn = normalize(state, await body<Cdn>());
    if (taken(state, cdn)) throw duplicate();
    state.cdns.push(cdn);
    return done(201);
  }),
  route('PUT /cdns/{cdn}', 'admin', async ({ state, params, json: body }) => {
    const input = await body<Cdn>();
    const old = state.cdns.find((c) => c.slug === params.cdn);
    // The identifier does not change: it is part of the URLs.
    const cdn = normalize(state, { ...input, slug: params.cdn! });
    if (!old) throw notFound();
    if (taken(state, cdn, old)) throw duplicate();
    Object.assign(old, cdn);
    return done();
  }),
  route('DELETE /cdns/{cdn}', 'admin', ({ state, params }) => {
    const before = state.cdns.length;
    state.cdns = state.cdns.filter((c) => c.slug !== params.cdn);
    if (state.cdns.length === before) throw notFound();
    return done();
  }),
];
