import { ArrowRight, Boxes, Plus } from 'lucide-react';
import { useState } from 'react';
import { Link } from 'react-router';
import { matches } from '../../lib/format';
import { useApps } from '../../lib/queries';
import type { App, User } from '../../lib/types';
import { Badge, Button, Empty, PageHeader, Query, SearchInput } from '../../ui';
import { Door } from '../../ui/identity';
import { permLabels } from '../permissions';
import { CreateApp } from './CreateApp';

export function AppsPage({ user }: { user: User }) {
  const apps = useApps();
  const [search, setSearch] = useState('');
  const [creating, setCreating] = useState(false);
  const shown = apps.data?.filter((a) => matches(search, a.name, a.slug, a.bucket)) ?? [];
  return (
    <>
      <PageHeader title={user.admin ? 'Apps' : 'My apps'} text={user.admin ? 'Each app stores its files in a bucket, inside its prefix.' : undefined}>
        {user.admin && (
          <Button onClick={() => setCreating(true)}>
            <Plus className="size-4" /> New app
          </Button>
        )}
      </PageHeader>
      <Query query={apps}>
        {(all) =>
          all.length === 0 ? (
            <Empty icon={<Boxes />} title={user.admin ? 'No apps yet' : 'You have no access to any app'}>
              <p>{user.admin ? 'Register a bucket and create your first app.' : 'Ask an administrator.'}</p>
            </Empty>
          ) : (
            <>
              {all.length > 6 && <SearchInput label="Search apps" value={search} onChange={setSearch} />}
              {shown.length === 0 && <p className="muted">No app matches “{search}”.</p>}
              <ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3" data-stagger>
                {shown.map((a) => (
                  <li key={a.slug}>
                    <AppCard app={a} admin={user.admin} />
                  </li>
                ))}
              </ul>
            </>
          )
        }
      </Query>
      {creating && <CreateApp onClose={() => setCreating(false)} />}
    </>
  );
}

function AppCard({ app: a, admin }: { app: App; admin: boolean }) {
  return (
    <Link to={`/apps/${a.slug}`} className="card group flex h-full flex-col p-5" data-hover="lift border" data-ripple>
      <div className="flex items-center gap-4">
        <Door slug={a.slug} name={a.name} />
        <div className="min-w-0 flex-1">
          <h2 className="text-xl leading-tight font-bold break-words">{a.name}</h2>
          <p className="muted mt-1 font-mono text-xs break-all">{a.slug}</p>
        </div>
        <ArrowRight className="size-4 shrink-0 text-ink-400 transition-transform group-hover:translate-x-1" aria-hidden />
      </div>
      <div className="mt-auto flex min-w-0 flex-wrap items-center gap-1.5 pt-5">
        {!a.active && <Badge tone="red">inactive</Badge>}
        {admin ? (
          <p className="muted min-w-0 truncate text-xs" title={`${a.bucket} / ${a.prefix}`}>{a.bucket} / {a.prefix}</p>
        ) : (
          permLabels.filter(([k]) => a.perm[k]).map(([k, label]) => <Badge key={k}>{label.toLowerCase()}</Badge>)
        )}
      </div>
    </Link>
  );
}
