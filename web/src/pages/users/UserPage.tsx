import { useQuery } from '@tanstack/react-query';
import { useParams, Link } from 'react-router';
import { api } from '../../lib/api';
import type { User, UserDetail } from '../../lib/types';
import { BackLink, Badge, List, Query, Section, t } from '../../ui';
import { PermRow, useSavePerm } from '../permissions';
import { Tokens } from '../Tokens';
import { AccountSettings } from './AccountSettings';
import { UserBadges } from './UserBadges';

export function UserPage({ me }: { me: User }) {
  const { id = '' } = useParams();
  const url = `/users/${id}`;
  const queryKey = ['user', id];
  const detail = useQuery({ queryKey, queryFn: () => api.get<UserDetail>(url) });
  return (
    <Query query={detail}>
      {({ user, grants, tokens }) => (
        <>
          <BackLink to="/users">{t('Users')}</BackLink>
          <div className="mt-2 mb-6 flex flex-wrap items-center gap-3">
            <h1 className="arcade text-3xl font-extrabold tracking-tight break-all">{user.username}</h1>
            <UserBadges user={user} />
          </div>
          <div className="grid gap-6">
            <Permissions user={user} grants={grants} url={url} queryKey={queryKey} />
            <Tokens base={`${url}/tokens`} tokens={tokens} queryKey={queryKey} />
            <AccountSettings user={user} self={user.id === me.id} queryKey={queryKey} />
          </div>
        </>
      )}
    </Query>
  );
}

function permissionsNote(user: User, apps: number) {
  if (user.admin) return t('Admin: has full access to every app.');
  if (apps === 0) return t('No apps yet.');
}

function Permissions({ user, grants, url, queryKey }: { user: User; grants: UserDetail['grants']; url: string; queryKey: string[] }) {
  const save = useSavePerm<UserDetail>(queryKey, (slug) => `${url}/grants/${slug}`, (old, slug, perm) => ({
    ...old,
    grants: old.grants.map((g) => (g.slug === slug ? { ...g, perm } : g)),
  }));
  const note = permissionsNote(user, grants.length);
  return (
    <Section title={t('Permissions by app')} text={user.admin ? undefined : t('Changes are saved immediately. “Manage” lets them give access to other users.')}>
      {note && <p className="muted px-5 py-6 text-sm">{note}</p>}
      {!note && (
        <List>
          {grants.map((g) => (
            <PermRow
              key={g.slug}
              perm={g.perm}
              onChange={(change) => save(g.slug, g.perm, change)}
              title={
                <span className="flex flex-wrap items-center gap-2 text-sm font-bold">
                  <Link to={`/apps/${g.slug}`} className="hover:underline">{g.name}</Link>
                  {!g.active && <Badge tone="red">{t('inactive')}</Badge>}
                </span>
              }
            />
          ))}
        </List>
      )}
    </Section>
  );
}
