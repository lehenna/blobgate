import { useState } from 'react';
import { useNavigate } from 'react-router';
import { api } from '../../lib/api';
import { ask } from '../../lib/feedback';
import { keys } from '../../lib/queries';
import type { User } from '../../lib/types';
import { useAction } from '../../lib/useAction';
import { Button, ConfirmButton, PasswordInput, Modal, ModalForm, Section, SettingRow, Switch } from '../../ui';

/** Estado, rol, contraseña y borrado de un usuario. */
export function AccountSettings({ user, self, queryKey }: { user: User; self: boolean; queryKey: string[] }) {
  const url = `/users/${user.id}`;
  const navigate = useNavigate();
  const [changing, setChanging] = useState(false);
  const refresh = [keys.users, queryKey, keys.session];
  const flags = useAction({ run: (patch: Partial<Pick<User, 'admin' | 'active'>>) => api.patch(url, patch), refresh });
  const remove = useAction({ run: () => api.delete(url), leave: () => navigate('/users'), refresh: [keys.users], success: 'User deleted' });
  const makeAdmin = async (admin: boolean) => {
    if (admin && !(await ask({ title: 'Make admin', text: `“${user.username}” will have full access to apps, users and buckets.`, action: 'Make admin' }))) return;
    flags.mutate({ admin });
  };
  return (
    <Section title="Account">
      <div className="divide-y divide-ink-200 dark:divide-ink-800">
        <SettingRow title="Active" text="An inactive user cannot sign in or use their tokens.">
          <Switch className="check-only" label="Active" checked={user.active} disabled={self || flags.isPending} onChange={(e) => flags.mutate({ active: e.target.checked })} />
        </SettingRow>
        {!user.apiOnly && (
          <SettingRow title="Admin" text="Full access to apps, users and buckets.">
            <Switch className="check-only" label="Admin" checked={user.admin} disabled={self || flags.isPending} onChange={(e) => makeAdmin(e.target.checked)} />
          </SettingRow>
        )}
        <SettingRow title="Password" text={user.apiOnly ? 'With a password, it can sign in to the panel.' : 'Changing it closes their sessions.'}>
          <Button small variant="outline" onClick={() => setChanging(true)}>{user.apiOnly ? 'Set password' : 'Change password'}</Button>
        </SettingRow>
        {!self && (
          <SettingRow title="Delete user" text="Their permissions and tokens are deleted too.">
            <ConfirmButton
              small
              variant="danger"
              busy={remove.isPending}
              question={{ title: 'Delete user', text: `“${user.username}” will be deleted with their permissions and tokens. Applications that use them will stop working.`, action: 'Delete user' }}
              onConfirm={() => remove.mutate()}
            >
              Delete user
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
    success: 'Password changed',
    done: onClose,
    inForm: true,
  });
  return (
    <Modal title={`Password of ${user.username}`} onClose={onClose}>
      <ModalForm onSubmit={password.mutate} onClose={onClose} busy={password.isPending} error={password.error} action="Save password">
        <PasswordInput label="New password" name="password"  minLength={12} maxLength={72} required autoComplete="new-password" autoFocus hint="At least 12 characters." />
      </ModalForm>
    </Modal>
  );
}
