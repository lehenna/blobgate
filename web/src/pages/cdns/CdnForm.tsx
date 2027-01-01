import { useState } from 'react';
import { api, enc } from '../../lib/api';
import { slugify } from '../../lib/format';
import { keys, useApps } from '../../lib/queries';
import type { CacheMode, Cdn, Mount } from '../../lib/types';
import { useAction } from '../../lib/useAction';
import { Cards, Field, Modal, ModalForm, NumberStepper, Query, Switch, t } from '../../ui';
import { cacheModes } from './cacheModes';
import { MountsField } from './MountsField';

const empty: Cdn = { slug: '', name: '', domain: '', cache: 'ttl', maxAge: 3600, rateLimit: 0, burst: 0, cors: '', mounts: [] };

/** Creation and editing. The identifier does not change later: it is part of the URLs. */
export function CdnForm({ cdn, onClose }: { cdn?: Cdn; onClose: () => void }) {
  const apps = useApps();
  const [value, setValue] = useState<Cdn>(cdn ?? { ...empty, mounts: [{ path: '', app: '', folder: '' }] });
  const [slug, setSlug] = useState(cdn?.slug); // untouched: derived from the name
  const id = slug ?? slugify(value.name);
  const set = (change: Partial<Cdn>) => setValue((old) => ({ ...old, ...change }));
  const save = useAction({
    run: (mounts: Mount[]) => {
      const body = { ...value, slug: id, mounts };
      return cdn ? api.put(`/cdns/${enc(cdn.slug)}`, body) : api.post('/cdns', body);
    },
    refresh: [keys.cdns],
    success: t('CDN saved'),
    done: onClose,
    inForm: true,
  });
  return (
    <Modal title={cdn ? t('Edit {name}', { name: cdn.name }) : t('New CDN')} onClose={onClose}>
      <Query query={apps}>
        {(all) => (
          <ModalForm
            // The app left unchosen takes the first one, which is what the selector shows.
            onSubmit={() => save.mutate(value.mounts.map((m) => ({ ...m, app: m.app || (all[0]?.slug ?? '') })))}
            onClose={onClose}
            busy={save.isPending}
            error={save.error}
            action={t('Save')}
          >
            <Field label={t('Name')} value={value.name} onChange={(e) => set({ name: (e.target as HTMLInputElement).value })} required maxLength={100} autoFocus />
            <Field label={t('Identifier')} value={id} onChange={(e) => setSlug(e.target.value)} disabled={!!cdn} required maxLength={63} pattern="[a-z0-9]([a-z0-9\-]*[a-z0-9])?" hint={t('Used in the public URL. It cannot be changed later.')} />
            <MountsField mounts={value.mounts} apps={all} onChange={(mounts) => set({ mounts })} />
            <Field label={t('Domain (optional)')} value={value.domain} onChange={(e) => set({ domain: e.target.value })} placeholder="cdn.example.com" hint={t('Requests for this domain are served without the identifier in the path.')} />
            <Cards label={t('Cache')} options={Object.entries(cacheModes).map(([mode, { label, hint, icon }]) => ({ value: mode, label: t(label), text: t(hint), icon }))} value={value.cache} onChange={(cache) => set({ cache: cache as CacheMode })} />
            {value.cache === 'ttl' && <NumberStepper label={t('Cache time')} unit={t('seconds')} step={60} min={1} value={value.maxAge} onChange={(e) => set({ maxAge: numberOf(e) })} />}
            <Switch label={t('Limit requests from each visitor')} checked={value.rateLimit > 0} onChange={(e) => set({ rateLimit: (e.target as HTMLInputElement).checked ? 600 : 0, burst: 0 })} />
            {value.rateLimit > 0 && (
              <div className="grid gap-5 sm:grid-cols-2">
                <NumberStepper label={t('Requests')} unit={t('per minute')} step={60} min={1} value={value.rateLimit} onChange={(e) => set({ rateLimit: numberOf(e) })} />
                <NumberStepper label={t('Burst')} step={10} min={0} value={value.burst} hint={t('0 = same as the limit')} onChange={(e) => set({ burst: numberOf(e) })} />
              </div>
            )}
            <Field label={t('CORS origin (optional)')} value={value.cors} onChange={(e) => set({ cors: e.target.value })} placeholder={t('https://example.com or *')} />
          </ModalForm>
        )}
      </Query>
    </Modal>
  );
}

const numberOf = (e: { target: unknown }) => Number((e.target as HTMLInputElement).value);
