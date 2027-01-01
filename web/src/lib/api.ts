import { t } from '../ui/i18n';

export class ApiError extends Error {
  constructor(public status: number, message: string) {
    super(message);
  }
}

const offline = () => t('Could not connect to the server.');

function serverMessage(body: string): string | undefined {
  try {
    return (JSON.parse(body) as { error?: string }).error;
  } catch {
    return undefined; // a proxy may answer with HTML
  }
}

export function errorFrom(status: number, body: string): ApiError {
  const error = serverMessage(body);
  // The server answers with fixed English sentences, which are also the keys of the dictionaries.
  if (error) return new ApiError(status, t(error));
  if (status === 413) return new ApiError(status, t('The file exceeds the limit of the server or the proxy.'));
  return new ApiError(status, status ? t('Server error {status}.', { status }) : offline());
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(`/api${path}`, {
    method,
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  }).catch(() => {
    throw new ApiError(0, offline());
  });
  const text = await res.text();
  if (!res.ok) throw errorFrom(res.status, text);
  return (text ? JSON.parse(text) : undefined) as T;
}

export const api = {
  get: <T>(path: string) => request<T>('GET', path),
  post: <T = void>(path: string, body?: unknown) => request<T>('POST', path, body),
  put: (path: string, body: unknown) => request<void>('PUT', path, body),
  patch: (path: string, body: unknown) => request<void>('PATCH', path, body),
  delete: (path: string) => request<void>('DELETE', path),
};

export const enc = encodeURIComponent;
export const objectPath = (app: string, path: string) => `/apps/${enc(app)}/object?path=${enc(path)}`;
export const downloadURL = (app: string, path: string) => `/api${objectPath(app, path)}`;
