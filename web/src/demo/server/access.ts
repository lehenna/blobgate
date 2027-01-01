import { noPerm, type Perm } from '../../lib/types.ts';
import { done, Fault, forbidden, json, notFound, route, type Call } from './http.ts';
import type { AppRecord, State, UserRecord } from './state.ts';
import { appJSON, sortedApps } from './apps.ts';
import { byName, userJSON } from './users.ts';

export const all: Perm = { read: true, write: true, delete: true, manage: true };
const any = (p: Perm) => p.read || p.write || p.delete || p.manage;

export const permOf = (state: State, user: UserRecord, app: AppRecord): Perm => (user.admin ? all : (state.grants.get(`${user.id}:${app.id}`) ?? noPerm));

export const grantsMatrix = (state: State, userId: number) => sortedApps(state).map((app) => appJSON(state, app, state.grants.get(`${userId}:${app.id}`) ?? noPerm));

export function saveGrant(state: State, userId: number, appId: number, perm: Perm, keepManage: boolean) {
  const key = `${userId}:${appId}`;
  const next = { read: Boolean(perm.read), write: Boolean(perm.write), delete: Boolean(perm.delete), manage: keepManage ? Boolean(state.grants.get(key)?.manage) : Boolean(perm.manage) };
  if (any(next)) state.grants.set(key, next);
  else state.grants.delete(key);
}

/** The active app of the URL, if whoever asks has the permission. */
export function authorize({ state, user, params }: Call, needed: keyof Perm) {
  const app = state.apps.find((a) => a.slug === params.app);
  if (!app || !app.active) throw notFound();
  const perm = permOf(state, user, app);
  if (!any(perm)) throw notFound();
  if (!perm[needed]) throw forbidden();
  return app;
}

export const accessRoutes = [
  route('GET /apps/{app}/access', 'user', (call) => {
    const app = authorize(call, 'manage');
    const list = call.state.users
      .filter((u) => call.state.grants.has(`${u.id}:${app.id}`))
      .sort((a, b) => a.username.localeCompare(b.username));
    return json(list.map((u) => ({ user: userJSON(u), perm: call.state.grants.get(`${u.id}:${app.id}`) })));
  }),
  route('PUT /apps/{app}/access/{username}', 'user', async (call) => {
    const app = authorize(call, 'manage');
    const perm = await call.json<Perm>();
    const user = byName(call.state, call.params.username!);
    if (!user) throw new Fault('That user does not exist.');
    saveGrant(call.state, user.id, app.id, perm, !call.user.admin);
    return done();
  }),
];
