import { useMutation, useQueryClient, type QueryKey } from '@tanstack/react-query';
import { useRef, type ReactNode } from 'react';
import { api } from '../lib/api';
import { toastError } from '../lib/feedback';
import type { Perm } from '../lib/types';
import { msg, Switch, t } from '../ui';

export const permLabels: [keyof Perm, string][] = [
  ['read', msg('Read')],
  ['write', msg('Write')],
  ['delete', msg('Delete')],
  ['manage', msg('Manage')],
];

/** Permission row. On mobile each switch carries its name. */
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
          <Switch key={key} label={t(label)} checked={perm[key]} disabled={key === 'manage' && lockManage} onChange={(e) => onChange({ [key]: e.target.checked })} />
        ))}
      </div>
    </li>
  );
}

/**
 * Saves permissions instantly. `scope` sends the changes one at a time, so that
 * several quick clicks do not reach the server out of order. `latest` accumulates them:
 * what is painted may lag behind while the list refreshes.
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
