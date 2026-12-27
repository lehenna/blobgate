import { useMutation, useQueryClient, type QueryKey } from '@tanstack/react-query';
import { toast, toastError } from './feedback';

interface Action<V, R> {
  run: (value: V) => Promise<R>;
  /** Consultas que quedan antiguas al terminar. */
  refresh?: QueryKey[];
  /** Aviso al terminar bien. */
  success?: string;
  /** Antes de refrescar: para salir de una pantalla cuyo contenido va a desaparecer. */
  leave?: () => void;
  done?: (result: R, value: V) => void;
  /** El error lo muestra un formulario, no un aviso. */
  inForm?: boolean;
}

/** Cambio en el servidor con lo que casi siempre le acompaña. */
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
