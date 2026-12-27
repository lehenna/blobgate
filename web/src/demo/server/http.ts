/*
 * El esqueleto del servidor simulado: peticiones, respuestas, errores y rutas.
 * No toca el navegador, así que la prueba de contrato lo ejecuta en Node.
 */
import type { State, UserRecord } from './state.ts';

export interface Reply {
  status: number;
  body?: string | Blob;
  type?: string;
}

export interface Call {
  state: State;
  /** Quien ha iniciado sesión; en las rutas públicas puede no haber nadie. */
  user: UserRecord;
  params: Record<string, string>;
  query: URLSearchParams;
  body: Blob;
  type: string;
  json: <T>() => Promise<T>;
}

/** Error que la persona ve tal cual, como en el servidor. */
export class Fault extends Error {
  status: number;
  constructor(message: string, status = 422) {
    super(message);
    this.status = status;
  }
}

export const notFound = () => new Fault('Not found.', 404);
export const forbidden = () => new Fault('You do not have permission for this action.', 403);
export const duplicate = () => new Fault('An entry with that data already exists.');

export const json = (value: unknown, status = 200): Reply => ({ status, body: JSON.stringify(value), type: 'application/json' });
export const done = (status = 204): Reply => ({ status });

export type Guard = 'public' | 'user' | 'admin';
export interface Route {
  method: string;
  path: string;
  guard: Guard;
  run: (call: Call) => Reply | Promise<Reply>;
}

export const route = (pattern: string, guard: Guard, run: Route['run']): Route => {
  const [method, path] = pattern.split(' ') as [string, string];
  return { method, path, guard, run };
};

/** Compara "/apps/{app}/files" con una ruta real y devuelve sus partes. */
export function match(pattern: string, path: string): Record<string, string> | undefined {
  const want = pattern.split('/');
  const got = path.split('/');
  if (want.length !== got.length) return undefined;
  const params: Record<string, string> = {};
  for (const [i, part] of want.entries()) {
    if (part.startsWith('{')) params[part.slice(1, -1)] = decodeURIComponent(got[i]!);
    else if (part !== got[i]) return undefined;
  }
  return params;
}
