import { Form } from '@lehenna/react';
import { useState, type FormEvent } from 'react';
import { api } from '../../lib/api';
import { keys } from '../../lib/queries';
import type { Options } from '../../lib/types';
import { useAction } from '../../lib/useAction';
import { Button, ConfirmButton, Field, NumberStepper, Section, SettingRow, Switch } from '../../ui';

export function OptionsForm({ saved, custom }: { saved: Options; custom: boolean }) {
  const [options, setOptions] = useState(saved);
  const set = (change: Partial<Options>) => setOptions((o) => ({ ...o, ...change }));
  const refresh = [keys.system, keys.cdns];
  const save = useAction({ run: () => api.put('/system/settings', options), refresh, success: 'Settings saved' });
  const reset = useAction({ run: () => api.delete('/system/settings'), refresh, success: 'Installation values restored' });
  // La barra de guardar solo aparece cuando hay algo que guardar.
  const changed = JSON.stringify(options) !== JSON.stringify(saved);
  const submit = (e: FormEvent) => {
    e.preventDefault();
    save.mutate();
  };
  return (
    <Section title="Options" text={custom ? 'Some values replace the ones set at installation.' : 'These are the values set at installation.'}>
      <Form onSubmit={submit}>
        <SettingRow title="CDN" text="Serve the folders published by your CDNs. Turned off, every address answers 404.">
          <Switch className="check-only" label="CDN" checked={options.cdn} onChange={(e) => set({ cdn: e.target.checked })} />
        </SettingRow>
        <div className="grid gap-5 border-t border-ink-200 p-5 dark:border-ink-800">
          <NumberStepper label="Simultaneous uploads" unit="files" min={1} max={256} required value={options.maxUploads} onChange={(e) => set({ maxUploads: Number((e.target as HTMLInputElement).value) })} />
          <Field
            label="Trusted proxies"
            hint="IPs or networks, separated by commas, whose visitor address is accepted. A wrong value lets anyone skip the request limits."
            placeholder="10.0.1.0/24"
            value={options.trustedProxies}
            onChange={(e) => set({ trustedProxies: (e.target as HTMLInputElement).value })}
          />
        </div>
        {(changed || custom) && (
          <div className="flex flex-wrap justify-end gap-2 border-t border-ink-200 p-5 dark:border-ink-800" data-animate="rise">
            {custom && (
              <ConfirmButton variant="ghost" busy={reset.isPending} question={{ title: 'Use installation values?', text: 'What you changed here will be discarded.', action: 'Restore' }} onConfirm={() => reset.mutate()}>
                Use installation values
              </ConfirmButton>
            )}
            {changed && (
              <>
                <Button variant="ghost" onClick={() => setOptions(saved)}>
                  Discard
                </Button>
                <Button type="submit" busy={save.isPending}>
                  Save
                </Button>
              </>
            )}
          </div>
        )}
      </Form>
    </Section>
  );
}
