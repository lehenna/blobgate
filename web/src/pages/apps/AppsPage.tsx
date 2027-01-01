import { ArrowRight, Plus } from 'lucide-react';
import { useState } from 'react';
import { Link } from 'react-router';
import { matches } from '../../lib/format';
import { useApps } from '../../lib/queries';
import type { App, User } from '../../lib/types';
import { Badge, Button, Empty, PageHeader, Query, SearchInput, t } from '../../ui';
import { Door } from '../../ui/identity';
import { permLabels } from '../permissions';
import { CreateApp } from './CreateApp';

export function AppsPage({ user }: { user: User }) {
  const apps = useApps();
  const [search, setSearch] = useState('');
  const [creating, setCreating] = useState(false);
  return (
    <>
      <PageHeader title={user.admin ? t('Apps') : t('My apps')} text={user.admin ? t('Each app stores its files in a bucket, inside its prefix.') : undefined}>
        {user.admin && (
          <Button onClick={() => setCreating(true)}>
            <Plus className="icon" /> {t('New app')}
          </Button>
        )}
      </PageHeader>
      <Query query={apps}>{(all) => <AppList apps={all} admin={user.admin} search={search} onSearch={setSearch} />}</Query>
      {creating && <CreateApp onClose={() => setCreating(false)} />}
    </>
  );
}

function AppList({ apps, admin, search, onSearch }: { apps: App[]; admin: boolean; search: string; onSearch: (search: string) => void }) {
  if (apps.length === 0) return <NoApps admin={admin} />;
  const shown = apps.filter((a) => matches(search, a.name, a.slug, a.bucket));
  return (
    <>
      {apps.length > 6 && <SearchInput label={t('Search apps')} value={search} onChange={onSearch} />}
      {shown.length === 0 && <p className="muted">{t('No app matches “{search}”.', { search })}</p>}
      <ul className="card-grid card-grid--three" data-stagger>
        {shown.map((a) => (
          <li key={a.slug}>
            <AppCard app={a} admin={admin} />
          </li>
        ))}
      </ul>
    </>
  );
}

function NoApps({ admin }: { admin: boolean }) {
  const title = admin ? t('No apps yet') : t('You have no access to any app');
  const advice = admin ? t('Register a bucket and create your first app.') : t('Ask an administrator.');
  return (
    <Empty title={title}>
      <p>{advice}</p>
    </Empty>
  );
}

function AppCard({ app: a, admin }: { app: App; admin: boolean }) {
  return (
    <Link to={`/apps/${a.slug}`} className="card app-card" data-hover="lift border" data-ripple>
      <div className="app-card__top">
        <Door slug={a.slug} name={a.name} />
        <div className="app-card__title">
          <h2 className="app-card__name">{a.name}</h2>
          <p className="muted path app-card__slug">{a.slug}</p>
        </div>
        <ArrowRight className="icon icon--faint app-card__arrow" aria-hidden />
      </div>
      <div className="app-card__foot">
        {!a.active && <Badge tone="red">{t('inactive')}</Badge>}
        {admin ? (
          <p className="caption truncate" data-tip={`${a.bucket} / ${a.prefix}`}>{a.bucket} / {a.prefix}</p>
        ) : (
          permLabels.filter(([k]) => a.perm[k]).map(([k, label]) => <Badge key={k}>{t(label).toLowerCase()}</Badge>)
        )}
      </div>
    </Link>
  );
}
