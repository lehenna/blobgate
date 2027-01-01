import { useMutation, useQueryClient } from '@tanstack/react-query';
import { api } from '../lib/api';
import { setSession } from '../lib/session';
import type { User } from '../lib/types';
import { Button, Field, PasswordInput, FormError, Form, LanguageSwitch, PreferencesMenu, t, ThemeToggle } from '../ui';
import { Arches, GateArt } from '../ui/identity';

export function Login() {
  const client = useQueryClient();
  const login = useMutation({
    mutationKey: ['login'],
    mutationFn: (d: FormData) => api.post<User>('/login', { username: d.get('username'), password: d.get('password') }),
    onSuccess: (user) => {
      setSession(client, user);
    },
  });
  return (
    <main className="login">
      <Arches at="center" />
      <div className="login__tools">
        <PreferencesMenu />
        <ThemeToggle />
      </div>
      <Form
        className="card card--pop form-stack login__card"
        onSubmit={(e) => {
          e.preventDefault();
          login.mutate(new FormData(e.currentTarget));
        }}
      >
        <div>
          <GateArt />
          <h1 className="title title--small login__title">Blobgate</h1>
          <p className="hint login__lead">{t('Sign in to manage your files.')}</p>
        </div>
        <Field label={t('Username')} name="username" autoComplete="username" autoCapitalize="none" required autoFocus />
        <PasswordInput label={t('Password')} name="password" autoComplete="current-password" required />
        <FormError error={login.error} />
        <Button type="submit" busy={login.isPending}>{t('Sign in')}</Button>
        <LanguageSwitch />
      </Form>
    </main>
  );
}
