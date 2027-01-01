import { done, json, notFound, route } from './http.ts';
import { filePath, folderPath } from './rules.ts';
import type { State } from './state.ts';
import { authorize } from './access.ts';

const PAGE = 200;

export function filesOf(state: State, appId: number) {
  let files = state.files.get(appId);
  if (!files) state.files.set(appId, (files = new Map()));
  return files;
}

/** Like S3 with the "/" delimiter: folders on one side, files on the other. */
export const fileRoutes = [
  route('GET /apps/{app}/files', 'user', (call) => {
    const app = authorize(call, 'read');
    const folder = folderPath(call.query.get('path'));
    const cursor = call.query.get('cursor') ?? '';
    const entries = new Set<string>();
    for (const path of filesOf(call.state, app.id).keys()) {
      if (!path.startsWith(folder)) continue;
      const rest = path.slice(folder.length);
      const slash = rest.indexOf('/');
      entries.add(slash < 0 ? path : folder + rest.slice(0, slash + 1));
    }
    const sorted = [...entries].sort().filter((e) => e > cursor);
    const page = sorted.slice(0, PAGE);
    const files = filesOf(call.state, app.id);
    return json({
      folders: page.filter((e) => e.endsWith('/')),
      objects: page.filter((e) => !e.endsWith('/')).map((path) => {
        const file = files.get(path)!;
        return { path, size: file.blob.size, etag: `${file.blob.size}-${Date.parse(file.modified)}`, last_modified: file.modified };
      }),
      ...(sorted.length > PAGE && { next_cursor: page.at(-1) }),
    });
  }),
  route('GET /apps/{app}/object', 'user', (call) => {
    const app = authorize(call, 'read');
    const file = filesOf(call.state, app.id).get(filePath(call.query.get('path')));
    if (!file) throw notFound();
    return { status: 200, body: file.blob, type: file.blob.type || 'application/octet-stream' };
  }),
  route('PUT /apps/{app}/object', 'user', (call) => {
    const app = authorize(call, 'write');
    const path = filePath(call.query.get('path'));
    filesOf(call.state, app.id).set(path, { blob: new Blob([call.body], { type: call.type }), modified: new Date().toISOString() });
    return done(201);
  }),
  route('DELETE /apps/{app}/object', 'user', (call) => {
    const app = authorize(call, 'delete');
    filesOf(call.state, app.id).delete(filePath(call.query.get('path')));
    return done();
  }),
];
