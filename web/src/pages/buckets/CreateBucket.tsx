import { useState } from 'react';
import { api } from '../../lib/api';
import { keys } from '../../lib/queries';
import { useAction } from '../../lib/useAction';
import { Field, Modal, ModalForm, Segments, Switch, t } from '../../ui';
import { SecretField } from './SecretField';

export function CreateBucket({ onClose }: { onClose: () => void }) {
  const [ovh, setOvh] = useState(true);
  const [region, setRegion] = useState('gra');
  const create = useAction({
    run: (d: FormData) => api.post('/buckets', {
      name: d.get('name'), region, bucket: d.get('bucket'), accessKey: d.get('accessKey'), secret: d.get('secret'),
      endpoint: ovh ? `https://s3.${region}.io.cloud.ovh.net` : d.get('endpoint'),
      pathStyle: !ovh && d.has('pathStyle'),
    }),
    refresh: [keys.buckets],
    success: t('Bucket registered. Test the connection.'),
    done: onClose,
    inForm: true,
  });
  return (
    <Modal title={t('Register bucket')} onClose={onClose}>
      <ModalForm onSubmit={create.mutate} onClose={onClose} busy={create.isPending} error={create.error} action={t('Register')}>
        <Segments label={t('Provider')} value={ovh ? 'ovh' : 'other'} options={[{ value: 'ovh', label: 'OVHcloud' }, { value: 'other', label: t('Other S3') }]} onChange={(provider) => setOvh(provider === 'ovh')} />
        <Field label={t('Name')} name="name" placeholder={t('Main OVH')} required maxLength={100} autoFocus />
        {!ovh && <Field label="Endpoint" name="endpoint" type="url" placeholder="https://s3.example.com" required />}
        <div className="grid gap-5 sm:grid-cols-[1fr_2fr]">
          <Field label={t('Region')} value={region} onChange={(e) => setRegion(e.target.value.trim().toLowerCase())} required pattern="[a-z0-9\-]+" />
          <Field label="Bucket" name="bucket" placeholder="my-bucket" required />
        </div>
        {ovh && <p className="muted -mt-2 font-mono text-xs break-all">https://s3.{region || '…'}.io.cloud.ovh.net</p>}
        <Field label={t('Access key')} name="accessKey" required autoComplete="off" />
        <SecretField />
        {!ovh && <Switch label={t('Path-style (MinIO and similar)')} name="pathStyle" />}
      </ModalForm>
    </Modal>
  );
}
