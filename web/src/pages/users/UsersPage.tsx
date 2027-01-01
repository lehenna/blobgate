import { ChevronRight, CodeXml, User as UserIcon, UserPlus } from 'lucide-react';
import { useState } from 'react';
import { Link } from 'react-router';
import { matches } from '../../lib/format';
import { useUsers } from '../../lib/queries';
import { Button, PageHeader, Query, SearchInput, t } from '../../ui';
import { CreateUser } from './CreateUser';
import { UserBadges } from './UserBadges';

export function UsersPage() {
  const users = useUsers();
  const [creating, setCreating] = useState(false);
  const [search, setSearch] = useState('');
  const shown = users.data?.filter((u) => matches(search, u.username)) ?? [];
  return (
    <>
      <PageHeader title={t('Users')} text={t('People who sign in to the panel and applications that use the API.')}>
        <Button onClick={() => setCreating(true)}><UserPlus className="size-4" /> {t('New user')}</Button>
      </PageHeader>
      <Query query={users}>
        {() => (
          <>
            <SearchInput label={t('Search users')} value={search} onChange={setSearch} />
            {shown.length === 0 && <p className="muted">{t('No user matches “{search}”.', { search })}</p>}
            {shown.length > 0 && (
            <ul className="card divide-y divide-ink-200 overflow-hidden dark:divide-ink-800">
              {shown.map((u) => (
                <li key={u.id}>
                  <Link to={`/users/${u.id}`} className="flex items-center gap-4 px-5 py-4 hover:bg-ink-50 dark:hover:bg-ink-800/40">
                    <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-ink-100 text-ink-500 dark:bg-ink-800 dark:text-ink-300">
                      {u.apiOnly ? <CodeXml className="size-5" /> : <UserIcon className="size-5" />}
                    </span>
                    <span className="min-w-0 flex-1 truncate font-bold">{u.username}</span>
                    <UserBadges user={u} />
                    <ChevronRight className="size-4 text-ink-400" aria-hidden />
                  </Link>
                </li>
              ))}
            </ul>
            )}
          </>
        )}
      </Query>
      {creating && <CreateUser onClose={() => setCreating(false)} />}
    </>
  );
}
