/* Arranca el panel de siempre sobre un Blobgate simulado. */
import { createServer } from './server/index.ts';
import { DEMO_USER, emptyState } from './server/state.ts';
import { installNetwork } from './network.ts';
import { seed } from './seed.ts';
import { notice } from './notice.ts';

const server = createServer(emptyState());
await seed(server);
installNetwork(server);
notice(`Demo: everything is simulated and resets on reload. To sign in again: ${DEMO_USER.username} / ${DEMO_USER.password}`);
await import('../main.tsx');
