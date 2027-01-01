import { useState, type FormEvent } from 'react';
import { api } from '../../lib/api';
import { keys } from '../../lib/queries';
import type { Options } from '../../lib/types';
import { useAction } from '../../lib/useAction';
import { Button, ConfirmButton, Field, NumberStepper, Section, SettingRow, Switch, Form, t } from '../../ui';

export function OptionsForm({ saved, custom }: { saved: Options; custom: boolean }) {
  const [options, setOptions] = useState(saved);
  const set = (change: Partial<Options>) => setOptions((o) => ({ ...o, ...change }));
  const refresh = [keys.system, keys.cdns];
  const save = useAction({ run: () => api.put('/system/settings', options), refresh, success: t('Settings saved') });
  const reset = useAction({ run: () => api.delete('/system/settings'), refresh, success: t('Installation values restored') });
  // The save bar only shows up when there is something to save.
  const changed = JSON.stringify(options) !== JSON.stringify(saved);
  const submit = (e: FormEvent) => {
    e.preventDefault();
    save.mutate();
  };
  return (
    <Section title={t('Options')} text={custom ? t('Some values replace the ones set at installation.') : t('These are the values set at installation.')}>
      <Form onSubmit={submit}>
        <SettingRow title={t('CDN')} text={t('Serve the folders published by your CDNs. Turned off, every address answers 404.')}>
          <Switch className="check-only" label={t('CDN')} checked={options.cdn} onChange={(e) => set({ cdn: e.target.checked })} />
        </SettingRow>
        <div className="grid gap-5 border-t border-ink-200 p-5 dark:border-ink-800">
          <NumberStepper label={t('Simultaneous uploads')} unit={t('files')} min={1} max={256} required value={options.maxUploads} onChange={(e) => set({ maxUploads: Number((e.target as HTMLInputElement).value) })} />
          <Field
            label={t('Trusted proxies')}
            hint={t('IPs or networks, separated by commas, whose visitor address is accepted. A wrong value lets anyone skip the request limits.')}
            placeholder="10.0.1.0/24"
            value={options.trustedProxies}
            onChange={(e) => set({ trustedProxies: (e.target as HTMLInputElement).value })}
          />
        </div>
        {(changed || custom) && (
          <div className="flex flex-wrap justify-end gap-2 border-t border-ink-200 p-5 dark:border-ink-800" data-animate="rise">
            {custom && (
              <ConfirmButton variant="ghost" busy={reset.isPending} question={{ title: t('Use installation values?'), text: t('What you changed here will be discarded.'), action: t('Restore') }} onConfirm={() => reset.mutate()}>
                {t('Use installation values')}
              </ConfirmButton>
            )}
            {changed && (
              <>
                <Button variant="ghost" onClick={() => setOptions(saved)}>
                  {t('Discard')}
                </Button>
                <Button type="submit" busy={save.isPending}>
                  {t('Save')}
                </Button>
              </>
            )}
          </div>
        )}
      </Form>
    </Section>
  );
}
