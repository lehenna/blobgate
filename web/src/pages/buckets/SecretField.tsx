import { Field, t } from '../../ui';

export function SecretField() {
  return <Field label={t('Secret key')} name="secret" type="password" required autoComplete="new-password" hint={t('Stored encrypted and never shown again.')} />;
}
