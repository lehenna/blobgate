import { Form, PreferencesPanel } from '@lehenna/react';
import { useQuery } from '@tanstack/react-query';
import { api } from '../lib/api';
import type { Token, User } from '../lib/types';
import { useAction } from '../lib/useAction';
import { Button, FormError, PageHeader, PasswordInput, Query, Section } from '../ui';
import { Tokens } from './Tokens';

const queryKey = ['account', 'tokens'];

export function AccountPage({ user }: { user: User }) {
  const tokens = useQuery({ queryKey, queryFn: () => api.get<Token[]>('/account/tokens') });
  return (
    <>
      <PageHeader title="My account" text="Your tokens have the same permissions as your user." />
      <div className="grid gap-6">
        <Query query={tokens}>{(list) => <Tokens base="/account/tokens" tokens={list} queryKey={queryKey} management={user.admin} />}</Query>
        <PasswordForm />
        <Section title="Appearance and sound" text="Saved in this browser.">
          <PreferencesPanel className="p-5" />
        </Section>
      </div>
    </>
  );
}

function PasswordForm() {
  const password = useAction({
    run: (form: HTMLFormElement) => {
      const d = new FormData(form);
      return api.put('/account/password', { current: d.get('current'), password: d.get('password') });
    },
    success: 'Password changed',
    done: (_, form) => form.reset(),
    inForm: true,
  });
  return (
    <Form
      className="card grid gap-5 p-5"
      onSubmit={(e) => {
        e.preventDefault();
        password.mutate(e.currentTarget as HTMLFormElement);
      }}
    >
      <div>
        <h2 className="font-extrabold">Change password</h2>
        <p className="muted text-sm">Your other sessions will be closed.</p>
      </div>
      <div className="grid gap-5 sm:grid-cols-2">
        <PasswordInput label="Current password" name="current" autoComplete="current-password" required />
        <PasswordInput label="New password" name="password" autoComplete="new-password" minLength={12} maxLength={72} required hint="At least 12 characters." />
      </div>
      <FormError error={password.error} />
      <Button type="submit" className="justify-self-start" busy={password.isPending}>Change password</Button>
    </Form>
  );
}
