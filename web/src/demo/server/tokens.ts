import { done, Fault, json, notFound, route, type Call } from './http.ts';
import type { State } from './state.ts';

const DAY = 86_400;
const now = () => Math.floor(Date.now() / 1000);

export const tokensOf = (state: State, userId: number) =>
  state.tokens
    .filter((t) => t.userId === userId)
    .sort((a, b) => b.id - a.id)
    .map(({ userId: _, ...t }) => ({ ...t, expired: t.expiresAt !== 0 && t.expiresAt <= now() }));

export async function createToken({ state, json: body }: Call, userId: number) {
  const input = await body<{ name: string; days: number }>();
  const days = Number(input.days ?? 0);
  if (days < 0 || days > 3650) throw new Fault('Expiration must be between 0 and 3650 days.');
  const name = String(input.name ?? '').trim();
  state.tokens.push({ id: state.nextId++, userId, name, createdAt: now(), expiresAt: days ? now() + days * DAY : 0, lastUsed: 0 });
  // No abre nada: la demo no tiene API que usarlo.
  const random = btoa(String.fromCharCode(...crypto.getRandomValues(new Uint8Array(32)))).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
  return json({ token: `bg_${random}` }, 201);
}

export function deleteToken({ state, params }: Call, userId: number) {
  const before = state.tokens.length;
  state.tokens = state.tokens.filter((t) => !(t.userId === userId && t.id === Number(params.tid)));
  if (state.tokens.length === before) throw notFound();
  return done();
}

export const tokenRoutes = [
  route('GET /account/tokens', 'user', ({ state, user }) => json(tokensOf(state, user.id))),
  route('POST /account/tokens', 'user', (call) => createToken(call, call.user.id)),
  route('DELETE /account/tokens/{tid}', 'user', (call) => deleteToken(call, call.user.id)),
];
