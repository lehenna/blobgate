import type { Options } from '../../lib/types.ts';
import { done, Fault, json, route } from './http.ts';
import { installed } from './state.ts';

const VERSION = 'demo';
const PROXY = /^([0-9]{1,3}(\.[0-9]{1,3}){3}|[0-9a-fA-F:]+)(\/[0-9]{1,3})?$/;

export const systemRoutes = [
  route('GET /system', 'admin', ({ state }) => json({ version: VERSION, settings: state.options, custom: state.custom })),
  route('GET /system/latest', 'admin', () => json({ latest: VERSION })),
  route('PUT /system/settings', 'admin', async ({ state, json: body }) => {
    const input = await body<Options>();
    if (!(input.maxUploads >= 1 && input.maxUploads <= 256)) throw new Fault('Simultaneous uploads must be between 1 and 256.');
    const proxies = input.trustedProxies.split(',').map((p) => p.trim()).filter(Boolean);
    if (!proxies.every((p) => PROXY.test(p))) throw new Fault('Trusted proxies must be IPs or CIDR networks separated by commas.');
    state.options = input;
    state.custom = JSON.stringify(input) !== JSON.stringify(installed);
    return done();
  }),
  route('DELETE /system/settings', 'admin', ({ state }) => {
    state.options = { ...installed };
    state.custom = false;
    return done();
  }),
];
