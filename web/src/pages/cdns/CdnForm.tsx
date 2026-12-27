import { useState } from 'react';
import { api, enc } from '../../lib/api';
import { slugify } from '../../lib/format';
import { keys, useApps } from '../../lib/queries';
import type { CacheMode, Cdn, Mount } from '../../lib/types';
import { useAction } from '../../lib/useAction';
import { Cards, Field, Modal, ModalForm, NumberStepper, Query, Switch } from '../../ui';
import { cacheModes } from './cacheModes';
import { MountsField } from './MountsField';

const empty: Cdn = { slug: '', name: '', domain: '', cache: 'ttl', maxAge: 3600, rateLimit: 0, burst: 0, cors: '', mounts: [] };

/** Alta y edición. El identificador no cambia después: forma parte de las URL. */
export function CdnForm({ cdn, onClose }: { cdn?: Cdn; onClose: () => void }) {
  const apps = useApps();
  const [value, setValue] = useState<Cdn>(cdn ?? { ...empty, mounts: [{ path: '', app: '', folder: '' }] });
  const [slug, setSlug] = useState(cdn?.slug); // sin tocar: se deduce del nombre
  const id = slug ?? slugify(value.name);
  const set = (change: Partial<Cdn>) => setValue((old) => ({ ...old, ...change }));
  const save = useAction({
    run: (mounts: Mount[]) => {
      const body = { ...value, slug: id, mounts };
      return cdn ? api.put(`/cdns/${enc(cdn.slug)}`, body) : api.post('/cdns', body);
    },
    refresh: [keys.cdns],
    success: 'CDN saved',
    done: onClose,
    inForm: true,
  });
  return (
    <Modal title={cdn ? `Edit ${cdn.name}` : 'New CDN'} onClose={onClose}>
      <Query query={apps}>
        {(all) => (
          <ModalForm
            // La app sin elegir toma la primera, que es la que muestra el selector.
            onSubmit={() => save.mutate(value.mounts.map((m) => ({ ...m, app: m.app || (all[0]?.slug ?? '') })))}
            onClose={onClose}
            busy={save.isPending}
            error={save.error}
            action="Save"
          >
            <Field label="Name" value={value.name} onChange={(e) => set({ name: (e.target as HTMLInputElement).value })} required maxLength={100} autoFocus />
            <Field label="Identifier" value={id} onChange={(e) => setSlug(e.target.value)} disabled={!!cdn} required maxLength={63} pattern="[a-z0-9]([a-z0-9\-]*[a-z0-9])?" hint="Used in the public URL. It cannot be changed later." />
            <MountsField mounts={value.mounts} apps={all} onChange={(mounts) => set({ mounts })} />
            <Field label="Domain (optional)" value={value.domain} onChange={(e) => set({ domain: e.target.value })} placeholder="cdn.example.com" hint="Requests for this domain are served without the identifier in the path." />
            <Cards label="Cache" options={Object.entries(cacheModes).map(([mode, { label, hint, icon }]) => ({ value: mode, label, text: hint, icon }))} value={value.cache} onChange={(cache) => set({ cache: cache as CacheMode })} />
            {value.cache === 'ttl' && <NumberStepper label="Cache time" unit="seconds" step={60} min={1} value={value.maxAge} onChange={(e) => set({ maxAge: numberOf(e) })} />}
            <Switch label="Limit requests from each visitor" checked={value.rateLimit > 0} onChange={(e) => set({ rateLimit: (e.target as HTMLInputElement).checked ? 600 : 0, burst: 0 })} />
            {value.rateLimit > 0 && (
              <div className="grid gap-5 sm:grid-cols-2">
                <NumberStepper label="Requests" unit="per minute" step={60} min={1} value={value.rateLimit} onChange={(e) => set({ rateLimit: numberOf(e) })} />
                <NumberStepper label="Burst" step={10} min={0} value={value.burst} hint="0 = same as the limit" onChange={(e) => set({ burst: numberOf(e) })} />
              </div>
            )}
            <Field label="CORS origin (optional)" value={value.cors} onChange={(e) => set({ cors: e.target.value })} placeholder="https://example.com or *" />
          </ModalForm>
        )}
      </Query>
    </Modal>
  );
}

const numberOf = (e: { target: unknown }) => Number((e.target as HTMLInputElement).value);
