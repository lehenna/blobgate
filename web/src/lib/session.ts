import type { QueryClient } from '@tanstack/react-query';
import type { User } from './types';

/**
 * Changes the session and forgets the previous one's data. It does not use client.clear():
 * that would also remove the "session" query the interface is watching.
 */
export function setSession(client: QueryClient, user: User | null) {
  client.removeQueries({ predicate: (q) => q.queryKey[0] !== 'session' });
  client.setQueryData(['session'], user);
}
