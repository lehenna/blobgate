/* Las mismas reglas que valida el servidor, con sus mismos mensajes. */
import { Fault } from './http.ts';

const SLUG = /^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$/;
const USERNAME = /^[A-Za-z0-9][A-Za-z0-9._@-]{0,63}$/;
const PREFIX = /^[A-Za-z0-9._-]+(\/[A-Za-z0-9._-]+)*$/;

export const clean = (value: unknown) => String(value ?? '').trim();
const trimSlashes = (value: unknown) => clean(value).replace(/^\/+|\/+$/g, '');
export const required = () => new Fault('Required fields are missing.');

export function named(slug: unknown, name: unknown) {
  const id = clean(slug);
  if (!SLUG.test(id)) throw new Fault('Invalid identifier: lowercase letters, numbers and hyphens (63 at most).');
  return { slug: id, name: clean(name) || id };
}

export function username(value: unknown) {
  const name = clean(value);
  if (!USERNAME.test(name)) throw new Fault("Invalid username: letters, numbers, '.', '_', '@' or '-' (64 at most).");
  return name;
}

export function password(value: unknown) {
  const pw = String(value ?? '');
  const bytes = new TextEncoder().encode(pw).length;
  if (bytes < 12 || bytes > 72) throw new Fault('The password must have between 12 and 72 characters.');
  return pw;
}

const validSegments = (path: string) => !/[\\\p{Cc}]/u.test(path) && path.split('/').every((s) => s !== '' && s !== '.' && s !== '..');

export function filePath(value: string | null) {
  if (!value || !validSegments(value)) throw new Fault('Invalid path.', 400);
  return value;
}

export function folderPath(value: string | null) {
  const folder = (value ?? '').replace(/\/$/, '');
  return folder === '' ? '' : `${filePath(folder)}/`;
}

export function prefix(value: unknown) {
  const p = trimSlashes(value);
  if (p.length > 256 || !PREFIX.test(p) || !validSegments(p)) throw new Fault("Invalid prefix: use segments of letters, numbers, '.', '_' or '-' separated by '/'.");
  return `${p}/`;
}

export const overlap = (a: string, b: string) => a.startsWith(b) || b.startsWith(a);

export function endpoint(value: unknown) {
  const invalid = new Fault('Invalid endpoint (example: https://s3.gra.io.cloud.ovh.net).');
  let url: URL;
  try {
    url = new URL(clean(value));
  } catch {
    throw invalid;
  }
  if (!['http:', 'https:'].includes(url.protocol) || url.pathname.replace(/\//g, '') || url.username || url.search) throw invalid;
  return `${url.protocol}//${url.host}`;
}

export const mountPath = (value: unknown) => {
  const path = trimSlashes(value);
  if (path && !validSegments(path)) throw new Fault('Invalid folder or public path.');
  return path;
};
