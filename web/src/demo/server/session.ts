import { done, Fault, json, route } from './http.ts';
import { clean, password } from './rules.ts';
import { byName, userJSON } from './users.ts';

export const sessionRoutes = [
  route('POST /login', 'public', async ({ state, json: body }) => {
    const input = await body<{ username: string; password: string }>();
    const user = byName(state, clean(input.username));
    if (!user || !user.active || !user.password || user.password !== input.password) throw new Fault('Incorrect username or password.', 401);
    state.session = user.id;
    return json(userJSON(user));
  }),
  route('POST /logout', 'public', ({ state }) => {
    state.session = null;
    return done();
  }),
  route('GET /session', 'user', ({ user }) => json(userJSON(user))),
  route('PUT /account/password', 'user', async ({ user, json: body }) => {
    const input = await body<{ current: string; password: string }>();
    if (user.password !== input.current) throw new Fault('The current password is not correct.');
    user.password = password(input.password);
    return done();
  }),
];
