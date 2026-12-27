import { useMutation, useQueryClient, type QueryKey } from '@tanstack/react-query';
import { useRef, type ReactNode } from 'react';
import { api } from '../lib/api';
import { toastError } from '../lib/feedback';
import type { Perm } from '../lib/types';
import { Switch } from '../ui';

export const permLabels: [keyof Perm, string][] = [
  ['read', 'Read'],
  ['write', 'Write'],
  ['delete', 'Delete'],
  ['manage', 'Manage'],
];

/** Fila de permisos. En móvil cada interruptor lleva su nombre. */
export function PermRow({ title, perm, onChange, lockManage }: {
  title: ReactNode;
  perm: Perm;
  onChange: (change: Partial<Perm>) => void;
  lockManage?: boolean;
}) {
  return (
    <li className="flex flex-wrap items-center gap-x-6 gap-y-3 px-5 py-4">
      <div className="min-w-0 flex-1 basis-48">{title}</div>
      <div className="grid grid-cols-2 gap-x-6 gap-y-3 sm:flex">
        {permLabels.map(([key, label]) => (
          <Switch key={key} label={label} checked={perm[key]} disabled={key === 'manage' && lockManage} onChange={(e) => onChange({ [key]: e.target.checked })} />
        ))}
      </div>
    </li>
  );
}

/**
 * Guarda permisos al instante. `scope` envía los cambios de uno en uno, para que
 * varios clics seguidos no lleguen desordenados al servidor. `latest` los acumula:
 * lo pintado puede ir por detrás mientras se refresca la lista.
 */
export function useSavePerm<T>(queryKey: QueryKey, url: (id: string) => string, apply: (old: T, id: string, perm: Perm) => T) {
  const client = useQueryClient();
  const latest = useRef(new Map<string, Perm>());
  const mutationKey = ['perm', ...queryKey];
  const save = useMutation({
    mutationKey,
    scope: { id: JSON.stringify(mutationKey) },
    mutationFn: ({ id, perm }: { id: string; perm: Perm }) => api.put(url(id), perm),
    onMutate: async ({ id, perm }) => {
      await client.cancelQueries({ queryKey });
      client.setQueryData<T>(queryKey, (old) => old && apply(old, id, perm));
    },
    onError: toastError,
    onSettled: () => {
      if (client.isMutating({ mutationKey }) !== 1) return;
      latest.current.clear();
      return client.invalidateQueries({ queryKey });
    },
  });
  return (id: string, shown: Perm, change: Partial<Perm>) => {
    const perm = { ...(latest.current.get(id) ?? shown), ...change };
    latest.current.set(id, perm);
    save.mutate({ id, perm });
  };
}
