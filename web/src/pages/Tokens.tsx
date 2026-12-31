import { SuccessMark } from '@lehenna/react';
import type { QueryKey } from '@tanstack/react-query';
import { KeyRound, Trash2 } from 'lucide-react';
import { useState, type ReactNode } from 'react';
import { api } from '../lib/api';
import { formatDate } from '../lib/format';
import type { Token, TokenScope } from '../lib/types';
import { useAction } from '../lib/useAction';
import { Badge, Button, CodeBox, ConfirmIconButton, Field, List, Modal, ModalForm, Section, Segments } from '../ui';

/** Lista de tokens de un usuario, con alta y revocación. `base` es su ruta en la API. */
export function Tokens({ base, tokens, queryKey, management = false }: { base: string; tokens: Token[]; queryKey: QueryKey; management?: boolean }) {
  const [creating, setCreating] = useState(false);
  const revoke = useAction({ run: (id: number) => api.delete(`${base}/${id}`), refresh: [queryKey], success: 'Token revoked' });
  const create = (
    <Button small variant="outline" onClick={() => setCreating(true)}>
      <KeyRound className="size-4" /> Create token
    </Button>
  );
  return (
    <Section title="API tokens" action={create}>
      {tokens.length === 0 && <p className="muted px-5 py-6 text-sm">No tokens. Create one so an application can use the API.</p>}
      <List>
        {tokens.map((t) => (
          <li key={t.id} className="flex items-center gap-4 px-5 py-3">
            <div className="min-w-0 flex-1">
              <p className="flex flex-wrap items-center gap-2 text-sm font-bold break-all">
                {t.name} {scopeBadges[t.scope]} {t.expired && <Badge tone="red">expired</Badge>}
              </p>
              <p className="muted text-xs">
                {t.lastUsed ? `Last used: ${formatDate(t.lastUsed)}` : 'Never used'} · {t.expiresAt ? `Expires: ${formatDate(t.expiresAt)}` : 'Does not expire'}
              </p>
            </div>
            <ConfirmIconButton
              label={`Revoke ${t.name}`}
              question={{ title: 'Revoke token', text: `“${t.name}” will stop working immediately.`, action: 'Revoke' }}
              onConfirm={() => revoke.mutate(t.id)}
            >
              <Trash2 className="size-4" />
            </ConfirmIconButton>
          </li>
        ))}
      </List>
      {creating && <CreateToken base={base} management={management} queryKey={queryKey} onClose={() => setCreating(false)} />}
    </Section>
  );
}

const scopeBadges: Record<TokenScope, ReactNode> = {
  '': null,
  read: <Badge tone="blue">read only</Badge>,
  manage: <Badge tone="red">management</Badge>,
};

const uses = [
  { value: '', label: 'Files' },
  { value: 'read', label: 'Read settings' },
  { value: 'manage', label: 'Manage' },
];

function CreateToken({ base, management, queryKey, onClose }: { base: string; management: boolean; queryKey: QueryKey; onClose: () => void }) {
  const create = useAction({
    run: (d: FormData) => api.post<{ token: string }>(base, { name: d.get('name'), scope: d.get('scope') ?? '', days: Number(d.get('days')) }),
    refresh: [queryKey],
    inForm: true,
  });
  if (create.data) {
    return (
      <Modal title="Copy the token now" onClose={onClose}>
        <div className="grid gap-5">
          <p className="muted text-sm">It will not be shown again. Save it in the settings of your application.</p>
          <SuccessMark className="justify-self-center" label="Token created" />
          <CodeBox text={create.data.token} label="Copy token" />
          <Button className="justify-self-end" onClick={onClose}>I have saved it</Button>
        </div>
      </Modal>
    );
  }
  const expiry = [
    { value: '0', label: 'Never' },
    { value: '30', label: '30 days' },
    { value: '90', label: '90 days' },
    { value: '365', label: '1 year' },
  ];
  return (
    <Modal title="Create token" onClose={onClose}>
      <ModalForm onSubmit={create.mutate} onClose={onClose} busy={create.isPending} error={create.error} action="Create token">
        <Field label="Name" name="name" placeholder="production server" required maxLength={100} autoFocus />
        {management && (
          <>
            <Segments label="Use" name="scope" value="" options={uses} />
            <p className="muted text-xs">Files is for your applications. The other two let another program, such as a server panel, see or change this Blobgate.</p>
          </>
        )}
        <Segments label="Expires after" name="days" value="0" options={expiry} />
      </ModalForm>
    </Modal>
  );
}
