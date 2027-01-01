import { useMutation, useQueryClient, type QueryKey } from '@tanstack/react-query';
import { toast, toastError } from './feedback';

interface Action<V, R> {
  run: (value: V) => Promise<R>;
  /** Queries that become stale when it finishes. */
  refresh?: QueryKey[];
  /** Toast when it goes well. */
  success?: string;
  /** Before refreshing: to leave a screen whose content is about to disappear. */
  leave?: () => void;
  done?: (result: R, value: V) => void;
  /** A form shows the error, not a toast. */
  inForm?: boolean;
}

/** A server change with what almost always goes with it. */
export function useAction<V = void, R = unknown>({ run, refresh = [], success, leave, done, inForm }: Action<V, R>) {
  const client = useQueryClient();
  return useMutation<R, Error, V>({
    mutationFn: run,
    onSuccess: async (result, value) => {
      leave?.();
      await Promise.all(refresh.map((queryKey) => client.invalidateQueries({ queryKey })));
      if (success) toast(success);
      done?.(result, value);
    },
    onError: inForm ? undefined : toastError,
  });
}
