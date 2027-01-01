import { useQuery } from '@tanstack/react-query';
import { UserPlus } from 'lucide-react';
import { useState } from 'react';
import { Link } from 'react-router';
import { api, enc } from '../../lib/api';
import { useUsers } from '../../lib/queries';
import { noPerm, type App, type AppAccess, type Perm } from '../../lib/types';
import { useAction } from '../../lib/useAction';
import { Button, List, Modal, ModalForm, Query, Section, Switch, Combobox, t } from '../../ui';
import { permLabels, PermRow, useSavePerm } from '../permissions';
import { UserBadges } from '../users/UserBadges';

export function Access({ app, admin }: { app: App; admin: boolean }) {
  const queryKey = ['access', app.slug];
  const url = `/apps/${enc(app.slug)}/access`;
  const list = useQuery({ queryKey, queryFn: () => api.get<AppAccess[]>(url) });
  const [adding, setAdding] = useState(false);
  const save = useSavePerm<AppAccess[]>(queryKey, (name) => `${url}/${enc(name)}`, (old, name, perm) =>
    old.map((x) => (x.user.username === name ? { ...x, perm } : x)));
  const give = <Button small onClick={() => setAdding(true)}><UserPlus className="size-4" /> {t('Give access')}</Button>;
  return (
    <Query query={list}>
      {(entries) => (
        <Section title={t('Who has access')} text={t('Changes are saved immediately. Admins always have access.')} action={give}>
          {entries.length === 0 && <p className="muted px-5 py-8 text-center text-sm">{t('Nobody else has access yet.')}</p>}
          <List>
            {entries.map(({ user, perm }) => (
              <PermRow
                key={user.id}
                perm={perm}
                lockManage={!admin}
                onChange={(change) => save(user.username, perm, change)}
                title={
                  <span className="flex flex-wrap items-center gap-2 text-sm font-bold break-all">
                    {admin ? <Link to={`/users/${user.id}`} className="hover:underline">{user.username}</Link> : user.username}
                    <UserBadges user={user} />
                  </span>
                }
              />
            ))}
          </List>
          {adding && <GiveAccess app={app} admin={admin} current={entries} onClose={() => setAdding(false)} />}
        </Section>
      )}
    </Query>
  );
}

function GiveAccess({ app, admin, current, onClose }: { app: App; admin: boolean; current: AppAccess[]; onClose: () => void }) {
  // Only an admin can see the complete user list.
  const users = useUsers(admin);
  const [perm, setPerm] = useState<Perm>({ ...noPerm, read: true });
  const save = useAction({
    run: async (d: FormData) => {
      if (!Object.values(perm).some(Boolean)) throw new Error(t('Turn on at least one permission.'));
      const name = String(d.get('username')).trim();
      if (current.some((x) => x.user.username.toLowerCase() === name.toLowerCase())) throw new Error(t('That user already has access. Change their permissions in the list.'));
      await api.put(`/apps/${enc(app.slug)}/access/${enc(name)}`, perm);
    },
    refresh: [['access', app.slug]],
    success: t('Access granted'),
    done: onClose,
    inForm: true,
  });
  return (
    <Modal title={t('Give access to {name}', { name: app.name })} onClose={onClose}>
      <ModalForm onSubmit={save.mutate} onClose={onClose} busy={save.isPending} error={save.error} action={t('Give access')}>
        <Combobox
          label={t('Username')}
          name="username"
          placeholder=""
          options={users.data?.filter((u) => !u.admin).map((u) => ({ value: u.username, label: u.username })) ?? []}
          required
          autoFocus
          hint={admin ? undefined : t('Enter the exact name. The user must already exist.')}
        />
        <div className="grid grid-cols-2 gap-4">
          {permLabels.filter(([k]) => admin || k !== 'manage').map(([k, label]) => (
            <Switch key={k} label={t(label)} checked={perm[k]} onChange={(e) => setPerm({ ...perm, [k]: e.target.checked })} />
          ))}
        </div>
      </ModalForm>
    </Modal>
  );
}
