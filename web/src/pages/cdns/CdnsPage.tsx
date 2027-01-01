import { Plus, TriangleAlert } from 'lucide-react';
import { useState } from 'react';
import { Link } from 'react-router';
import { useCdns } from '../../lib/queries';
import type { Cdn } from '../../lib/types';
import { Button, Empty, fill, PageHeader, Query, t } from '../../ui';
import { CdnCard } from './CdnCard';
import { CdnForm } from './CdnForm';

export function CdnsPage() {
  const cdns = useCdns();
  const [editing, setEditing] = useState<{ cdn?: Cdn }>();
  return (
    <>
      <PageHeader title={t('CDN')} text={t('Public addresses, without a token, for the folders you choose.')}>
        <Button onClick={() => setEditing({})}>
          <Plus className="size-4" /> {t('New CDN')}
        </Button>
      </PageHeader>
      <Query query={cdns}>
        {({ listening, enabled, cdns: all }) => (
          <>
            {(!listening || !enabled) && <Disabled listening={listening} />}
            {all.length === 0 ? (
              <Empty title={t('No CDN yet')}>
                <p>{t('Create one and choose which folders of your apps anyone can download.')}</p>
              </Empty>
            ) : (
              <ul className="grid gap-4 lg:grid-cols-2" data-stagger>
                {all.map((c) => (
                  <CdnCard key={c.slug} cdn={c} onEdit={() => setEditing({ cdn: c })} />
                ))}
              </ul>
            )}
          </>
        )}
      </Query>
      {editing && <CdnForm cdn={editing.cdn} onClose={() => setEditing(undefined)} />}
    </>
  );
}

function Disabled({ listening }: { listening: boolean }) {
  return (
    <p role="status" className="mb-5 flex gap-2 rounded-xl border border-glow-deep/50 bg-glow/15 px-4 py-3 text-sm">
      <TriangleAlert className="mt-0.5 size-4 shrink-0" aria-hidden />
      <span>{t('Nothing is being served.')} {listening ? <TurnOn /> : t('The CDN was turned off at installation: run the installer and change the settings.')}</span>
    </p>
  );
}

function TurnOn() {
  return (
    <>
      {fill(t('The CDN is off in {settings}.'), { settings: <Link to="/settings" className="font-semibold underline">{t('Settings')}</Link> })}
    </>
  );
}
