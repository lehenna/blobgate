import { CircleAlert, CircleCheck, KeyRound, PlugZap, Trash2 } from 'lucide-react';
import { useState } from 'react';
import { api } from '../../lib/api';
import { count } from '../../lib/format';
import { keys } from '../../lib/queries';
import type { Bucket } from '../../lib/types';
import { useAction } from '../../lib/useAction';
import { Badge, Button, ConfirmIconButton, Field, Modal, ModalForm, t } from '../../ui';
import { SecretField } from './SecretField';

export function BucketCard({ bucket: b }: { bucket: Bucket }) {
  const [editing, setEditing] = useState(false);
  const test = useAction({ run: () => api.post<TestResult>(`/buckets/${b.id}/test`) });
  const remove = useAction({ run: () => api.delete(`/buckets/${b.id}`), refresh: [keys.buckets], success: t('Bucket removed') });
  return (
    <li className="card entity-card">
      <div className="entity-card__head">
        <h2 className="entity-card__name">{b.name}</h2>
        <Badge>{count(b.apps, 'app')}</Badge>
      </div>
      <dl className="facts">
        <dt>Bucket</dt><dd>{b.bucket}</dd>
        <dt>Endpoint</dt><dd>{b.endpoint}</dd>
        <dt>{t('Region')}</dt><dd>{b.region}</dd>
      </dl>
      {test.data && (
        <p role="status" className={`callout callout--result callout--${test.data.ok ? 'ok' : 'failed'}`}>
          {test.data.ok ? <CircleCheck className="callout__icon" aria-hidden /> : <CircleAlert className="callout__icon" aria-hidden />}
          <span className="callout__text">{outcome(test.data)}</span>
        </p>
      )}
      <div className="entity-card__foot">
        <Button small variant="outline" busy={test.isPending} onClick={() => test.mutate()}><PlugZap className="icon" /> {t('Test connection')}</Button>
        <Button small variant="ghost" onClick={() => setEditing(true)}><KeyRound className="icon" /> {t('Credentials')}</Button>
        {b.apps === 0 && (
          <ConfirmIconButton
            label={t('Remove {name}', { name: b.name })}
            className="entity-card__last"
            question={{ title: t('Remove bucket'), text: t('“{name}” will be removed from Blobgate. The real bucket and its files are not touched.', { name: b.name }), action: t('Remove bucket') }}
            onConfirm={() => remove.mutate()}
          >
            <Trash2 className="icon" />
          </ConfirmIconButton>
        )}
      </div>
      {editing && <Credentials bucket={b} onClose={() => setEditing(false)} onSaved={() => test.mutate()} />}
    </li>
  );
}

/** A failed test names the step that failed; the detail comes from the storage provider. */
type TestResult = { ok: boolean; message: string; step?: 'list' | 'write' | 'delete'; detail?: string };

const failures = {
  list: (detail: string) => t('Failed to list: {detail}', { detail }),
  write: (detail: string) => t('Failed to write: {detail}', { detail }),
  delete: (detail: string) => t('Failed to delete: {detail}', { detail }),
};

function outcome({ ok, message, step, detail = '' }: TestResult) {
  if (ok) return t('Listing, writing and deleting work.');
  if (!step) return t('The connection failed: {detail}', { detail: message });
  return failures[step](detail);
}

function Credentials({ bucket: b, onClose, onSaved }: { bucket: Bucket; onClose: () => void; onSaved: () => void }) {
  const save = useAction({
    run: (d: FormData) => api.put(`/buckets/${b.id}/credentials`, { accessKey: d.get('accessKey'), secret: d.get('secret') }),
    refresh: [keys.buckets],
    done: () => {
      onClose();
      onSaved();
    },
    inForm: true,
  });
  return (
    <Modal title={t('Credentials of {name}', { name: b.name })} onClose={onClose}>
      <ModalForm onSubmit={save.mutate} onClose={onClose} busy={save.isPending} error={save.error} action={t('Save and test')}>
        <Field label={t('Access key')} name="accessKey" defaultValue={b.accessKey} required autoComplete="off" />
        <SecretField />
      </ModalForm>
    </Modal>
  );
}
