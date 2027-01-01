import { useState } from 'react';
import { useNavigate } from 'react-router';
import { api } from '../../lib/api';
import { ask } from '../../lib/feedback';
import { keys } from '../../lib/queries';
import type { User } from '../../lib/types';
import { useAction } from '../../lib/useAction';
import { Button, ConfirmButton, PasswordInput, Modal, ModalForm, Section, SettingRow, Switch, t } from '../../ui';

/** State, role, password and deletion of a user. */
export function AccountSettings({ user, self, queryKey }: { user: User; self: boolean; queryKey: string[] }) {
  const url = `/users/${user.id}`;
  const navigate = useNavigate();
  const [changing, setChanging] = useState(false);
  const refresh = [keys.users, queryKey, keys.session];
  const flags = useAction({ run: (patch: Partial<Pick<User, 'admin' | 'active'>>) => api.patch(url, patch), refresh });
  const remove = useAction({ run: () => api.delete(url), leave: () => navigate('/users'), refresh: [keys.users], success: t('User deleted') });
  const makeAdmin = async (admin: boolean) => {
    if (admin && !(await ask({ title: t('Make admin'), text: t('“{name}” will have full access to apps, users and buckets.', { name: user.username }), action: t('Make admin') }))) return;
    flags.mutate({ admin });
  };
  return (
    <Section title={t('Account')}>
      <div className="divide-y divide-ink-200 dark:divide-ink-800">
        <SettingRow title={t('Active')} text={t('An inactive user cannot sign in or use their tokens.')}>
          <Switch className="check-only" label={t('Active')} checked={user.active} disabled={self || flags.isPending} onChange={(e) => flags.mutate({ active: e.target.checked })} />
        </SettingRow>
        {!user.apiOnly && (
          <SettingRow title={t('Admin')} text={t('Full access to apps, users and buckets.')}>
            <Switch className="check-only" label={t('Admin')} checked={user.admin} disabled={self || flags.isPending} onChange={(e) => makeAdmin(e.target.checked)} />
          </SettingRow>
        )}
        <SettingRow title={t('Password')} text={user.apiOnly ? t('With a password, it can sign in to the panel.') : t('Changing it closes their sessions.')}>
          <Button small variant="outline" onClick={() => setChanging(true)}>{user.apiOnly ? t('Set password') : t('Change password')}</Button>
        </SettingRow>
        {!self && (
          <SettingRow title={t('Delete user')} text={t('Their permissions and tokens are deleted too.')}>
            <ConfirmButton
              small
              variant="danger"
              busy={remove.isPending}
              question={{ title: t('Delete user'), text: t('“{name}” will be deleted with their permissions and tokens. Applications that use them will stop working.', { name: user.username }), action: t('Delete user') }}
              onConfirm={() => remove.mutate()}
            >
              {t('Delete user')}
            </ConfirmButton>
          </SettingRow>
        )}
      </div>
      {changing && <ChangePassword user={user} url={url} refresh={refresh} onClose={() => setChanging(false)} />}
    </Section>
  );
}

function ChangePassword({ user, url, refresh, onClose }: { user: User; url: string; refresh: string[][]; onClose: () => void }) {
  const password = useAction({
    run: (d: FormData) => api.put(`${url}/password`, { password: d.get('password') }),
    refresh,
    success: t('Password changed'),
    done: onClose,
    inForm: true,
  });
  return (
    <Modal title={t('Password of {name}', { name: user.username })} onClose={onClose}>
      <ModalForm onSubmit={password.mutate} onClose={onClose} busy={password.isPending} error={password.error} action={t('Save password')}>
        <PasswordInput label={t('New password')} name="password"  minLength={12} maxLength={72} required autoComplete="new-password" autoFocus hint={t('At least 12 characters.')} />
      </ModalForm>
    </Modal>
  );
}
