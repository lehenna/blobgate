import type { QueryClient } from '@tanstack/react-query';
import type { User } from './types';

/**
 * Cambia la sesión y olvida los datos de la anterior. No usa client.clear():
 * eliminaría también la consulta "session" que la interfaz está observando.
 */
export function setSession(client: QueryClient, user: User | null) {
  client.removeQueries({ predicate: (q) => q.queryKey[0] !== 'session' });
  client.setQueryData(['session'], user);
}
