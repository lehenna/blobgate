import type { Perm } from '../../lib/types.ts';
import { duplicate, Fault, done, json, notFound, route, type Call } from './http.ts';
import { password, username } from './rules.ts';
import type { State, UserRecord } from './state.ts';
import { grantsMatrix, saveGrant } from './access.ts';
import { createToken, deleteToken, tokensOf } from './tokens.ts';

export const userJSON = ({ password: _, ...user }: UserRecord) => ({ ...user, apiOnly: _ === '' });
export const byName = (state: State, name: string) => state.users.find((u) => u.username.toLowerCase() === name.trim().toLowerCase());
const adminPassword = () => new Fault('An admin needs a password.');

const target = ({ state, params }: Call) => {
  const user = state.users.find((u) => u.id === Number(params.id));
  if (!user) throw notFound();
  return user;
};

/** Siempre tiene que quedar alguien que pueda administrar. */
function keepAnAdmin(users: UserRecord[]) {
  if (!users.some((u) => u.admin && u.active && u.password)) throw new Fault('At least one active admin with a password must remain.');
}

export const userRoutes = [
  route('GET /users', 'admin', ({ state }) => json([...state.users].sort((a, b) => a.username.localeCompare(b.username)).map(userJSON))),
  route('POST /users', 'admin', async ({ state, json: body }) => {
    const input = await body<{ username: string; password: string; admin: boolean }>();
    if (input.admin && !input.password) throw adminPassword();
    const name = username(input.username);
    const secret = input.password ? password(input.password) : '';
    if (byName(state, name)) throw duplicate();
    const user = { id: state.nextId++, username: name, password: secret, admin: Boolean(input.admin), active: true, apiOnly: !secret };
    state.users.push(user);
    return json({ id: user.id }, 201);
  }),
  route('GET /users/{id}', 'admin', (call) => {
    const user = target(call);
    return json({ user: userJSON(user), grants: grantsMatrix(call.state, user.id), tokens: tokensOf(call.state, user.id) });
  }),
  route('PATCH /users/{id}', 'admin', async (call) => {
    const user = target(call);
    const input = await call.json<{ admin?: boolean; active?: boolean }>();
    const next = { ...user, admin: input.admin ?? user.admin, active: input.active ?? user.active };
    if (next.admin && !next.password) throw adminPassword();
    keepAnAdmin(call.state.users.map((u) => (u === user ? next : u)));
    Object.assign(user, next);
    return done();
  }),
  route('DELETE /users/{id}', 'admin', (call) => {
    const user = target(call);
    if (user.id === call.user.id) throw new Fault('You cannot delete your own user.');
    keepAnAdmin(call.state.users.filter((u) => u !== user));
    call.state.users = call.state.users.filter((u) => u !== user);
    call.state.tokens = call.state.tokens.filter((t) => t.userId !== user.id);
    for (const key of call.state.grants.keys()) if (key.startsWith(`${user.id}:`)) call.state.grants.delete(key);
    return done();
  }),
  route('PUT /users/{id}/password', 'admin', async (call) => {
    const input = await call.json<{ password: string }>();
    const secret = password(input.password);
    target(call).password = secret;
    return done();
  }),
  route('PUT /users/{id}/grants/{app}', 'admin', async (call) => {
    const user = target(call);
    const perm = await call.json<Perm>();
    const app = call.state.apps.find((a) => a.slug === call.params.app);
    if (!app) throw notFound();
    saveGrant(call.state, user.id, app.id, perm, false);
    return done();
  }),
  route('POST /users/{id}/tokens', 'admin', (call) => createToken(call, target(call).id)),
  route('DELETE /users/{id}/tokens/{tid}', 'admin', (call) => deleteToken(call, target(call).id)),
];
