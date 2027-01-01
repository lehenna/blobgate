import { useQuery } from '@tanstack/react-query';
import { api } from '../lib/api';
import type { Token, User } from '../lib/types';
import { useAction } from '../lib/useAction';
import { Button, FormError, LanguageSwitch, PageHeader, PasswordInput, Query, Section, Form, PreferencesPanel, t } from '../ui';
import { Tokens } from './Tokens';

const queryKey = ['account', 'tokens'];

export function AccountPage({ user }: { user: User }) {
  const tokens = useQuery({ queryKey, queryFn: () => api.get<Token[]>('/account/tokens') });
  return (
    <>
      <PageHeader title={t('My account')} text={t('Your tokens have the same permissions as your user.')} />
      <div className="sections">
        <Query query={tokens}>{(list) => <Tokens base="/account/tokens" tokens={list} queryKey={queryKey} management={user.admin} />}</Query>
        <PasswordForm />
        <Section title={t('Appearance and sound')} text={t('Saved in this browser.')}>
          <div className="card__body card__body--open">
            <LanguageSwitch />
          </div>
          <PreferencesPanel className="card__body" />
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
    success: t('Password changed'),
    done: (_, form) => form.reset(),
    inForm: true,
  });
  return (
    <Form
      className="card card__body form-stack"
      onSubmit={(e) => {
        e.preventDefault();
        password.mutate(e.currentTarget as HTMLFormElement);
      }}
    >
      <div>
        <h2 className="card__title">{t('Change password')}</h2>
        <p className="hint">{t('Your other sessions will be closed.')}</p>
      </div>
      <div className="fields-pair">
        <PasswordInput label={t('Current password')} name="current" autoComplete="current-password" required />
        <PasswordInput label={t('New password')} name="password" autoComplete="new-password" minLength={12} maxLength={72} required hint={t('At least 12 characters.')} />
      </div>
      <FormError error={password.error} />
      <Button type="submit" className="form-stack__start" busy={password.isPending}>{t('Change password')}</Button>
    </Form>
  );
}
