import { Fault, json, match, notFound, type Reply, type Route } from './http.ts';
import type { State } from './state.ts';
import { accessRoutes } from './access.ts';
import { appRoutes } from './apps.ts';
import { bucketRoutes } from './buckets.ts';
import { cdnRoutes } from './cdns.ts';
import { fileRoutes } from './files.ts';
import { sessionRoutes } from './session.ts';
import { systemRoutes } from './system.ts';
import { tokenRoutes } from './tokens.ts';
import { userRoutes } from './users.ts';

/** Atiende una petición del panel como lo haría Blobgate. "url" empieza tras /api. */
export function createServer(state: State) {
  // Cada recurso trae sus rutas; uno nuevo se añade aquí.
  const routes: Route[] = [sessionRoutes, appRoutes, fileRoutes, accessRoutes, userRoutes, tokenRoutes, bucketRoutes, cdnRoutes, systemRoutes].flat();

  return async (method: string, url: string, body: Blob = new Blob(), type = ''): Promise<Reply> => {
    const { pathname, searchParams } = new URL(url, 'http://demo');
    try {
      for (const route of routes) {
        const params = route.method === method ? match(route.path, pathname) : undefined;
        if (!params) continue;
        const user = state.users.find((u) => u.id === state.session && u.active);
        if (route.guard !== 'public' && !user) throw new Fault('Your session has expired. Sign in again.', 401);
        if (route.guard === 'admin' && !user!.admin) throw new Fault('Only an admin can do this.', 403);
        return await route.run({
          state, user: user!, params, query: searchParams, body, type,
          json: async <T>() => {
            try {
              return JSON.parse(await body.text()) as T;
            } catch {
              throw new Fault('Invalid data.', 400);
            }
          },
        });
      }
      throw notFound();
    } catch (error) {
      if (!(error instanceof Fault)) throw error;
      return json({ error: error.message }, error.status);
    }
  };
}
