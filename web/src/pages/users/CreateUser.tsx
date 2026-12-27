import { useState } from 'react';
import { useNavigate } from 'react-router';
import { api } from '../../lib/api';
import { keys } from '../../lib/queries';
import { useAction } from '../../lib/useAction';
import { Cards, Field, Modal, ModalForm, PasswordInput, Switch } from '../../ui';

export function CreateUser({ onClose }: { onClose: () => void }) {
  const navigate = useNavigate();
  const [person, setPerson] = useState(true);
  const create = useAction({
    run: (d: FormData) => api.post<{ id: number }>('/users', { username: d.get('username'), password: d.get('password') ?? '', admin: d.has('admin') }),
    refresh: [keys.users],
    done: ({ id }) => navigate(`/users/${id}`),
    inForm: true,
  });
  const kinds = [
    { value: 'person', icon: 'user', label: 'Person', text: 'Signs in to the panel with a password' },
    { value: 'app', icon: 'code', label: 'Application', text: 'Only uses the API with tokens' },
  ];
  return (
    <Modal title="New user" onClose={onClose}>
      <ModalForm onSubmit={create.mutate} onClose={onClose} busy={create.isPending} error={create.error} action="Create user">
        <Cards label="User type" options={kinds} value={person ? 'person' : 'app'} onChange={(kind) => setPerson(kind === 'person')} />
        <Field label="Username" name="username" placeholder={person ? 'ana' : 'svc-store'} required maxLength={64} autoComplete="off" autoCapitalize="none" autoFocus />
        {person && (
          <>
            <PasswordInput label="Password" name="password" minLength={12} maxLength={72} required autoComplete="new-password" hint="At least 12 characters." />
            <Switch label="Admin: full access to apps, users and buckets" name="admin" />
          </>
        )}
      </ModalForm>
    </Modal>
  );
}
