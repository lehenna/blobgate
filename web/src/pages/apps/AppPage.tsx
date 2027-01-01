import { CodeXml, FolderOpen, Settings, Users } from 'lucide-react';
import type { ReactNode } from 'react';
import { Link, NavLink, useParams } from 'react-router';
import { useApps } from '../../lib/queries';
import type { App, User } from '../../lib/types';
import { BackLink, Badge, cx, Empty, Query, t } from '../../ui';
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
        <Link to="/" className="link">{t('Back to apps')}</Link>
      </Empty>
    );
  }

  const useFiles = app.active && (app.perm.read || app.perm.write);
  const tabs: [string, string, ReactNode, ReactNode][] = [];
  if (useFiles) tabs.push(['files', t('Files'), <FolderOpen className="icon" />, <Files app={app} />]);
  if (app.active && app.perm.manage) tabs.push(['access', t('Access'), <Users className="icon" />, <Access app={app} admin={user.admin} />]);
  if (app.active) tabs.push(['api', t('API'), <CodeXml className="icon" />, <ApiHelp app={app} />]);
  if (user.admin) tabs.push(['settings', t('Settings'), <Settings className="icon" />, <AppSettings app={app} />]);
  const current = tabs.find(([id]) => id === tab) ?? tabs[0];
  return (
    <>
      <BackLink to="/">{t('Apps')}</BackLink>
      <div className="heading">
        <Door slug={app.slug} name={app.name} />
        <h1 className="arcade title title--small">{app.name}</h1>
        {!app.active && <Badge tone="red">{t('inactive')}</Badge>}
        {app.bucket && <span className="muted path">{app.bucket} / {app.prefix}</span>}
      </div>
      <nav aria-label={t('App sections')} className="tabs">
        {tabs.map(([id, label, icon]) => (
          <NavLink
            key={id}
            to={`/apps/${app.slug}/${id}`}
            aria-current={current?.[0] === id ? 'page' : undefined}
            className={cx('tabs__tab', current?.[0] === id && 'tabs__tab--active')}
          >
            {icon} {label}
          </NavLink>
        ))}
      </nav>
      {current?.[3]}
    </>
  );
}
