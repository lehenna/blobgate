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
    <li className="card flex flex-col p-5">
      <div className="flex items-start justify-between gap-3">
        <h2 className="text-lg font-extrabold break-words">{b.name}</h2>
        <Badge>{count(b.apps, 'app')}</Badge>
      </div>
      <dl className="mt-3 mb-5 grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-sm">
        <dt className="muted">Bucket</dt><dd className="font-mono text-xs leading-5 break-all">{b.bucket}</dd>
        <dt className="muted">Endpoint</dt><dd className="font-mono text-xs leading-5 break-all">{b.endpoint}</dd>
        <dt className="muted">{t('Region')}</dt><dd className="font-mono text-xs leading-5">{b.region}</dd>
      </dl>
      {test.data && (
        <p role="status" className={`mb-4 flex gap-2 rounded-xl border px-3.5 py-2.5 text-sm break-words ${test.data.ok ? 'border-emerald-600/40 bg-emerald-600/10' : 'border-red-600/40 bg-red-600/10'}`}>
          {test.data.ok ? <CircleCheck className="mt-0.5 size-4 shrink-0" aria-hidden /> : <CircleAlert className="mt-0.5 size-4 shrink-0" aria-hidden />}
          <span className="min-w-0 break-words">{outcome(test.data)}</span>
        </p>
      )}
      <div className="mt-auto flex items-center gap-2">
        <Button small variant="outline" busy={test.isPending} onClick={() => test.mutate()}><PlugZap className="size-4" /> {t('Test connection')}</Button>
        <Button small variant="ghost" onClick={() => setEditing(true)}><KeyRound className="size-4" /> {t('Credentials')}</Button>
        {b.apps === 0 && (
          <ConfirmIconButton
            label={t('Remove {name}', { name: b.name })}
            className="ml-auto"
            question={{ title: t('Remove bucket'), text: t('“{name}” will be removed from Blobgate. The real bucket and its files are not touched.', { name: b.name }), action: t('Remove bucket') }}
            onConfirm={() => remove.mutate()}
          >
            <Trash2 className="size-4" />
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
