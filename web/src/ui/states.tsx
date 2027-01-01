import type { UseQueryResult } from '@tanstack/react-query';
import { Spinner } from '@sillarui/react';
import { CircleAlert } from 'lucide-react';
import type { ReactNode } from 'react';
import { Button } from './Button';
import { t } from './i18n';
import { GateArt } from './identity';

export function Empty({ icon, title, children }: { icon?: ReactNode; title: string; children?: ReactNode }) {
  return (
    <div className="flex flex-col items-center rounded-2xl border border-dashed border-ink-400 px-6 py-14 text-center dark:border-ink-700">
      {icon ? <span className="text-brand-dark dark:text-brand-soft [&>svg]:size-8">{icon}</span> : <GateArt />}
      <p className="mt-3 font-bold">{title}</p>
      {children && <div className="muted mt-1 flex max-w-md flex-col items-center gap-4 text-sm">{children}</div>}
    </div>
  );
}

export function Loading() {
  return (
    <div className="flex justify-center py-16">
      <Spinner />
    </div>
  );
}

export function Problem({ error, retry }: { error: Error; retry?: () => void }) {
  return (
    <Empty icon={<CircleAlert />} title={error.message}>
      {retry && (
        <Button variant="outline" small onClick={retry}>
          {t('Retry')}
        </Button>
      )}
    </Empty>
  );
}

/** Loading and error of a query; the content only receives data. */
export function Query<T>({ query, children }: { query: UseQueryResult<T>; children: (data: T) => ReactNode }) {
  if (query.isPending) return <Loading />;
  if (query.error) return <Problem error={query.error} retry={query.refetch} />;
  return children(query.data);
}
