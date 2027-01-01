import type { UseQueryResult } from '@tanstack/react-query';
import { Spinner } from '@sillarui/react';
import { CircleAlert } from 'lucide-react';
import type { ReactNode } from 'react';
import { Button } from './Button';
import { t } from './i18n';
import { GateArt } from './identity';

export function Empty({ icon, title, children }: { icon?: ReactNode; title: string; children?: ReactNode }) {
  return (
    <div className="empty">
      {icon ? <span className="empty__icon">{icon}</span> : <GateArt />}
      <p className="empty__title">{title}</p>
      {children && <div className="hint empty__body">{children}</div>}
    </div>
  );
}

export function Loading() {
  return (
    <div className="loading">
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
