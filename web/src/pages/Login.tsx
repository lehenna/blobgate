import { useMutation, useQueryClient } from '@tanstack/react-query';
import { api } from '../lib/api';
import { setSession } from '../lib/session';
import type { User } from '../lib/types';
import { Button, Field, PasswordInput, FormError, Form, LanguageSwitch, t, ThemeToggle } from '../ui';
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
    <main className="flex min-h-dvh items-center justify-center p-4">
      <Arches className="top-1/2 left-1/2 -translate-1/2" />
      <div className="absolute top-4 right-4">
        <ThemeToggle />
      </div>
      <Form
        className="card grid w-full max-w-sm animate-pop gap-5 p-7 sm:p-8"
        onSubmit={(e) => {
          e.preventDefault();
          login.mutate(new FormData(e.currentTarget));
        }}
      >
        <div>
          <GateArt />
          <h1 className="mt-4 text-3xl font-extrabold tracking-tight">Blobgate</h1>
          <p className="muted mt-1 text-sm">{t('Sign in to manage your files.')}</p>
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
