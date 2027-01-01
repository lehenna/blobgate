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
        <Button onClick={() => setCreating(true)}><UserPlus className="icon" /> {t('New user')}</Button>
      </PageHeader>
      <Query query={users}>
        {() => (
          <>
            <SearchInput label={t('Search users')} value={search} onChange={setSearch} />
            {shown.length === 0 && <p className="muted">{t('No user matches “{search}”.', { search })}</p>}
            {shown.length > 0 && (
            <ul className="card divided user-list">
              {shown.map((u) => (
                <li key={u.id}>
                  <Link to={`/users/${u.id}`} className="user-list__link">
                    <span className="user-list__avatar">
                      {u.apiOnly ? <CodeXml className="icon--medium" /> : <UserIcon className="icon--medium" />}
                    </span>
                    <span className="truncate user-list__name">{u.username}</span>
                    <UserBadges user={u} />
                    <ChevronRight className="icon icon--faint" aria-hidden />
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
