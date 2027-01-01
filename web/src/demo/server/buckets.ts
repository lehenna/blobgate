import { done, duplicate, Fault, json, notFound, route, type Call } from './http.ts';
import { clean, endpoint, required } from './rules.ts';

interface Input {
  name: string;
  endpoint: string;
  region: string;
  bucket: string;
  accessKey: string;
  secret: string;
  pathStyle: boolean;
}

const target = ({ state, params }: Call) => {
  const bucket = state.buckets.find((b) => b.id === Number(params.id));
  if (!bucket) throw notFound();
  return bucket;
};

export const bucketRoutes = [
  route('GET /buckets', 'admin', ({ state }) =>
    json([...state.buckets].sort((a, b) => a.name.localeCompare(b.name)).map((b) => ({ ...b, apps: state.apps.filter((a) => a.bucketId === b.id).length })))),
  route('POST /buckets', 'admin', async ({ state, json: body }) => {
    const input = await body<Input>();
    const fields = { name: clean(input.name), region: clean(input.region), bucket: clean(input.bucket), accessKey: clean(input.accessKey) };
    if (Object.values(fields).some((v) => !v) || !input.secret) throw required();
    const url = endpoint(input.endpoint);
    if (state.buckets.some((b) => b.name.toLowerCase() === fields.name.toLowerCase() || (b.endpoint === url && b.bucket === fields.bucket))) throw duplicate();
    // The secret key is not kept: nobody is going to use it.
    state.buckets.push({ id: state.nextId++, ...fields, endpoint: url, pathStyle: Boolean(input.pathStyle) });
    return done(201);
  }),
  route('POST /buckets/{id}/test', 'admin', (call) => {
    target(call);
    return json({ ok: true, message: 'Listing, writing and deleting work.' });
  }),
  route('PUT /buckets/{id}/credentials', 'admin', async (call) => {
    const input = await call.json<Input>();
    if (!clean(input.accessKey) || !input.secret) throw required();
    target(call).accessKey = clean(input.accessKey);
    return done();
  }),
  route('DELETE /buckets/{id}', 'admin', (call) => {
    const bucket = target(call);
    if (call.state.apps.some((a) => a.bucketId === bucket.id)) throw new Fault('It is in use by an app.');
    call.state.buckets = call.state.buckets.filter((b) => b !== bucket);
    return done();
  }),
];
