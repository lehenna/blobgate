export class ApiError extends Error {
  constructor(public status: number, message: string) {
    super(message);
  }
}

const offline = 'Could not connect to the server.';

function serverMessage(body: string): string | undefined {
  try {
    return (JSON.parse(body) as { error?: string }).error;
  } catch {
    return undefined; // un proxy puede responder con HTML
  }
}

export function errorFrom(status: number, body: string): ApiError {
  const error = serverMessage(body);
  if (error) return new ApiError(status, error);
  if (status === 413) return new ApiError(status, 'The file exceeds the limit of the server or the proxy.');
  return new ApiError(status, status ? `Server error ${status}.` : offline);
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(`/api${path}`, {
    method,
    headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  }).catch(() => {
    throw new ApiError(0, offline);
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
