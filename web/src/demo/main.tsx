/* Starts the usual panel on top of a simulated Blobgate. */
import { t } from '../ui/i18n.ts';
import { createServer } from './server/index.ts';
import { DEMO_USER, emptyState } from './server/state.ts';
import { installNetwork } from './network.ts';
import { seed } from './seed.ts';
import { notice } from './notice.ts';

const server = createServer(emptyState());
await seed(server);
installNetwork(server);
notice(() => t('Demo: everything is simulated and resets on reload. To sign in again: {user} / {password}', { user: DEMO_USER.username, password: DEMO_USER.password }));
await import('../main.tsx');
