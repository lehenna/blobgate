import { Pencil, Trash2 } from 'lucide-react';
import { api, enc } from '../../lib/api';
import { count } from '../../lib/format';
import { keys } from '../../lib/queries';
import type { Cdn } from '../../lib/types';
import { useAction } from '../../lib/useAction';
import { Badge, Button, CodeBox, ConfirmIconButton, t } from '../../ui';
import { cacheModes } from './cacheModes';

export function CdnCard({ cdn: c, onEdit }: { cdn: Cdn; onEdit: () => void }) {
  const remove = useAction({ run: () => api.delete(`/cdns/${enc(c.slug)}`), refresh: [keys.cdns], success: t('CDN deleted') });
  return (
    <li className="card flex flex-col gap-4 p-5">
      <div className="flex items-start justify-between gap-3">
        <h2 className="text-lg font-extrabold break-words">{c.name}</h2>
        <div className="flex flex-wrap justify-end gap-1.5">
          <Badge>{t(cacheModes[c.cache].label).toLowerCase()}</Badge>
          {c.rateLimit > 0 && <Badge>{c.rateLimit}/min</Badge>}
        </div>
      </div>
      <ul className="grid gap-1 text-sm">
        {c.mounts.map((m) => (
          <li key={m.path} className="font-mono text-xs break-all">
            /{m.path} <span className="muted">→ {m.app}/{m.folder}</span>
          </li>
        ))}
      </ul>
      <p className="muted text-xs">{c.domain ? t('Point your proxy for {domain} to port 2564, keeping the Host header.', { domain: c.domain }) : t('Point your proxy to this address:')}</p>
      <CodeBox text={c.domain ? `http://blobgate:2564   (Host: ${c.domain})` : `http://blobgate:2564/${c.slug}/`} label={t('Copy address of {name}', { name: c.name })} />
      <div className="mt-auto flex items-center gap-2">
        <Button small variant="outline" onClick={onEdit}><Pencil className="size-4" /> {t('Edit')}</Button>
        <span className="muted text-xs">{count(c.mounts.length, 'folder')}</span>
        <ConfirmIconButton
          label={t('Delete {name}', { name: c.name })}
          className="ml-auto"
          question={{ title: t('Delete CDN'), text: t('“{name}” will stop serving. The files stay in the bucket.', { name: c.name }), action: t('Delete CDN') }}
          onConfirm={() => remove.mutate()}
        >
          <Trash2 className="size-4" />
        </ConfirmIconButton>
      </div>
    </li>
  );
}
