import { Field } from '../../ui';

export function SecretField() {
  return <Field label="Secret key" name="secret" type="password" required autoComplete="new-password" hint="Stored encrypted and never shown again." />;
}
