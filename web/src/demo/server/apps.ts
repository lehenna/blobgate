import type { Perm } from '../../lib/types.ts';
import { done, duplicate, Fault, json, notFound, route } from './http.ts';
import { clean, named, overlap, prefix } from './rules.ts';
import type { AppRecord, State } from './state.ts';
import { all, permOf } from './access.ts';

export const sortedApps = (state: State) => [...state.apps].sort((a, b) => a.name.localeCompare(b.name) || a.slug.localeCompare(b.slug));

/** Incluye dónde está la app: solo para respuestas a un admin. */
export const appJSON = (state: State, app: AppRecord, perm: Perm) => ({
  slug: app.slug,
  name: app.name,
  active: app.active,
  bucket: state.buckets.find((b) => b.id === app.bucketId)!.name,
  prefix: app.prefix,
  perm,
});

export const appRoutes = [
  route('GET /apps', 'user', ({ state, user }) => {
    if (user.admin) return json(sortedApps(state).map((a) => appJSON(state, a, all)));
    const mine = sortedApps(state).filter((a) => a.active && state.grants.has(`${user.id}:${a.id}`));
    return json(mine.map((a) => ({ slug: a.slug, name: a.name, active: true, perm: permOf(state, user, a) })));
  }),
  route('POST /apps', 'admin', async ({ state, json: body }) => {
    const input = await body<{ slug: string; name: string; prefix: string; bucketId: number }>();
    const { slug, name } = named(input.slug, input.name);
    const where = prefix(clean(input.prefix) || input.slug);
    const bucketId = Number(input.bucketId);
    if (state.apps.some((a) => a.bucketId === bucketId && overlap(where, a.prefix))) throw new Fault('The prefix matches or overlaps that of another app in the same bucket.');
    if (!state.buckets.some((b) => b.id === bucketId)) throw new Fault('That bucket no longer exists.');
    if (state.apps.some((a) => a.slug === slug)) throw duplicate();
    state.apps.push({ id: state.nextId++, slug, name, bucketId, prefix: where, active: true });
    return done(201);
  }),
  route('PATCH /apps/{app}', 'admin', async ({ state, params, json: body }) => {
    const { active } = await body<{ active?: boolean }>();
    if (active === undefined) throw new Fault('The active field is missing.');
    const app = state.apps.find((a) => a.slug === params.app);
    if (!app) throw notFound();
    app.active = active;
    return done();
  }),
  route('DELETE /apps/{app}', 'admin', ({ state, params }) => {
    const app = state.apps.find((a) => a.slug === params.app);
    if (!app) throw notFound();
    state.apps = state.apps.filter((a) => a !== app);
    for (const key of state.grants.keys()) if (key.endsWith(`:${app.id}`)) state.grants.delete(key);
    for (const cdn of state.cdns) cdn.mounts = cdn.mounts.filter((m) => m.app !== app.slug);
    return done();
  }),
];
