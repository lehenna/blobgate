import { CircleAlert, CircleCheck, KeyRound, PlugZap, Trash2 } from 'lucide-react';
import { useState } from 'react';
import { api } from '../../lib/api';
import { count } from '../../lib/format';
import { keys } from '../../lib/queries';
import type { Bucket } from '../../lib/types';
import { useAction } from '../../lib/useAction';
import { Badge, Button, ConfirmIconButton, Field, Modal, ModalForm } from '../../ui';
import { SecretField } from './SecretField';

export function BucketCard({ bucket: b }: { bucket: Bucket }) {
  const [editing, setEditing] = useState(false);
  const test = useAction({ run: () => api.post<{ ok: boolean; message: string }>(`/buckets/${b.id}/test`) });
  const remove = useAction({ run: () => api.delete(`/buckets/${b.id}`), refresh: [keys.buckets], success: 'Bucket removed' });
  return (
    <li className="card flex flex-col p-5">
      <div className="flex items-start justify-between gap-3">
        <h2 className="text-lg font-extrabold break-words">{b.name}</h2>
        <Badge>{count(b.apps, 'app')}</Badge>
      </div>
      <dl className="mt-3 mb-5 grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-sm">
        <dt className="muted">Bucket</dt><dd className="font-mono text-xs leading-5 break-all">{b.bucket}</dd>
        <dt className="muted">Endpoint</dt><dd className="font-mono text-xs leading-5 break-all">{b.endpoint}</dd>
        <dt className="muted">Region</dt><dd className="font-mono text-xs leading-5">{b.region}</dd>
      </dl>
      {test.data && (
        <p role="status" className={`mb-4 flex gap-2 rounded-xl border px-3.5 py-2.5 text-sm break-words ${test.data.ok ? 'border-emerald-600/40 bg-emerald-600/10' : 'border-red-600/40 bg-red-600/10'}`}>
          {test.data.ok ? <CircleCheck className="mt-0.5 size-4 shrink-0" aria-hidden /> : <CircleAlert className="mt-0.5 size-4 shrink-0" aria-hidden />}
          <span className="min-w-0 break-words">{test.data.message}</span>
        </p>
      )}
      <div className="mt-auto flex items-center gap-2">
        <Button small variant="outline" busy={test.isPending} onClick={() => test.mutate()}><PlugZap className="size-4" /> Test connection</Button>
        <Button small variant="ghost" onClick={() => setEditing(true)}><KeyRound className="size-4" /> Credentials</Button>
        {b.apps === 0 && (
          <ConfirmIconButton
            label={`Remove ${b.name}`}
            className="ml-auto"
            question={{ title: 'Remove bucket', text: `“${b.name}” will be removed from Blobgate. The real bucket and its files are not touched.`, action: 'Remove bucket' }}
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
    <Modal title={`Credentials of ${b.name}`} onClose={onClose}>
      <ModalForm onSubmit={save.mutate} onClose={onClose} busy={save.isPending} error={save.error} action="Save and test">
        <Field label="Access key" name="accessKey" defaultValue={b.accessKey} required autoComplete="off" />
        <SecretField />
      </ModalForm>
    </Modal>
  );
}
