import { useState } from 'react';
import { useNavigate } from 'react-router';
import { api } from '../../lib/api';
import { slugify } from '../../lib/format';
import { keys, useBuckets } from '../../lib/queries';
import { useAction } from '../../lib/useAction';
import { Button, Field, Modal, ModalForm, Query, Cards, t } from '../../ui';

export function CreateApp({ onClose }: { onClose: () => void }) {
  const navigate = useNavigate();
  const buckets = useBuckets();
  const [name, setName] = useState('');
  const [slug, setSlug] = useState<string>(); // untouched: derived from the name
  const [prefix, setPrefix] = useState<string>();
  const id = slug ?? slugify(name);
  const create = useAction({
    run: (d: FormData) => api.post('/apps', { name, slug: id, prefix: prefix ?? id, bucketId: Number(d.get('bucket')) }),
    refresh: [keys.apps, keys.buckets],
    done: () => navigate(`/apps/${id}`),
    inForm: true,
  });
  return (
    <Modal title={t('New app')} onClose={onClose}>
      <Query query={buckets}>
        {(all) =>
          all.length === 0 ? (
            <div className="grid gap-5">
              <p className="muted text-sm">{t('First you need to register the bucket where the files will be stored.')}</p>
              <Button className="justify-self-end" onClick={() => navigate('/buckets')}>{t('Go to buckets')}</Button>
            </div>
          ) : (
        <ModalForm onSubmit={create.mutate} onClose={onClose} busy={create.isPending} error={create.error} action={t('Create app')}>
          <Field label={t('Name')} value={name} onChange={(e) => setName(e.target.value)} placeholder={t('Online store')} required maxLength={100} autoFocus />
          <Field label={t('Identifier')} value={id} onChange={(e) => setSlug(e.target.value)} placeholder="online-store" required maxLength={63} pattern="[a-z0-9]([a-z0-9\-]*[a-z0-9])?" hint={t('Used in the API URL. Lowercase letters, numbers and hyphens.')} />
          <Cards label="Bucket" name="bucket" value={String(all[0]!.id)} options={all.map((b) => ({ value: String(b.id), icon: 'folder', label: b.name, text: b.bucket }))} />
          <Field label={t('Prefix')} value={prefix ?? id} onChange={(e) => setPrefix(e.target.value)} placeholder="online-store" required hint={t('Folder of the app inside the bucket. The bucket and prefix cannot be changed later.')} />
        </ModalForm>
          )
        }
      </Query>
    </Modal>
  );
}
