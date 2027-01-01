import { CodeXml, FolderOpen, Settings, Users } from 'lucide-react';
import type { ReactNode } from 'react';
import { Link, NavLink, useParams } from 'react-router';
import { useApps } from '../../lib/queries';
import type { App, User } from '../../lib/types';
import { BackLink, Badge, Empty, Query, t } from '../../ui';
import { Door } from '../../ui/identity';
import { Files } from '../files/Files';
import { Access } from './Access';
import { ApiHelp } from './ApiHelp';
import { AppSettings } from './AppSettings';

export function AppPage({ user }: { user: User }) {
  const { slug = '' } = useParams();
  const apps = useApps();
  return <Query query={apps}>{(all) => <AppView app={all.find((a) => a.slug === slug)} user={user} />}</Query>;
}

function AppView({ app, user }: { app: App | undefined; user: User }) {
  const { tab } = useParams();
  if (!app) {
    return (
      <Empty title={t('This app does not exist or you have no access')}>
        <Link to="/" className="underline">{t('Back to apps')}</Link>
      </Empty>
    );
  }

  const useFiles = app.active && (app.perm.read || app.perm.write);
  const tabs: [string, string, ReactNode, ReactNode][] = [];
  if (useFiles) tabs.push(['files', t('Files'), <FolderOpen className="size-4" />, <Files app={app} />]);
  if (app.active && app.perm.manage) tabs.push(['access', t('Access'), <Users className="size-4" />, <Access app={app} admin={user.admin} />]);
  if (app.active) tabs.push(['api', t('API'), <CodeXml className="size-4" />, <ApiHelp app={app} />]);
  if (user.admin) tabs.push(['settings', t('Settings'), <Settings className="size-4" />, <AppSettings app={app} />]);
  const current = tabs.find(([id]) => id === tab) ?? tabs[0];
  return (
    <>
      <BackLink to="/">{t('Apps')}</BackLink>
      <div className="mt-2 mb-5 flex flex-wrap items-center gap-3">
        <Door slug={app.slug} name={app.name} />
        <h1 className="arcade text-3xl font-extrabold tracking-tight break-words">{app.name}</h1>
        {!app.active && <Badge tone="red">{t('inactive')}</Badge>}
        {app.bucket && <span className="muted font-mono text-xs break-all">{app.bucket} / {app.prefix}</span>}
      </div>
      <nav aria-label={t('App sections')} className="mb-6 flex gap-1 overflow-x-auto overflow-y-hidden border-b border-ink-300 dark:border-ink-800">
        {tabs.map(([id, label, icon]) => (
          <NavLink
            key={id}
            to={`/apps/${app.slug}/${id}`}
            aria-current={current?.[0] === id ? 'page' : undefined}
            className={`inline-flex items-center gap-2 border-b-2 px-4 py-3 text-sm font-semibold whitespace-nowrap ${
              current?.[0] === id ? 'border-brand text-ink-900 dark:text-white' : 'border-transparent text-ink-600 hover:text-ink-900 dark:text-ink-400 dark:hover:text-white'
            }`}
          >
            {icon} {label}
          </NavLink>
        ))}
      </nav>
      {current?.[3]}
    </>
  );
}
