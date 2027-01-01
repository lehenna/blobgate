import type { QueryKey } from '@tanstack/react-query';
import { KeyRound, Trash2 } from 'lucide-react';
import { useState } from 'react';
import { api } from '../lib/api';
import { formatDate } from '../lib/format';
import type { Token, TokenScope } from '../lib/types';
import { useAction } from '../lib/useAction';
import { Badge, Button, CodeBox, ConfirmIconButton, Field, List, Modal, ModalForm, Section, Segments, SuccessMark, msg, t } from '../ui';

/** A user's token list, with creation and revocation. `base` is its API path. */
export function Tokens({ base, tokens, queryKey, management = false }: { base: string; tokens: Token[]; queryKey: QueryKey; management?: boolean }) {
  const [creating, setCreating] = useState(false);
  const revoke = useAction({ run: (id: number) => api.delete(`${base}/${id}`), refresh: [queryKey], success: t('Token revoked') });
  const create = (
    <Button small variant="outline" onClick={() => setCreating(true)}>
      <KeyRound className="size-4" /> {t('Create token')}
    </Button>
  );
  return (
    <Section title={t('API tokens')} action={create}>
      {tokens.length === 0 && <p className="muted px-5 py-6 text-sm">{t('No tokens. Create one so an application can use the API.')}</p>}
      <List>
        {tokens.map((token) => (
          <li key={token.id} className="flex items-center gap-4 px-5 py-3">
            <div className="min-w-0 flex-1">
              <p className="flex flex-wrap items-center gap-2 text-sm font-bold break-all">
                {token.name} <ScopeBadge scope={token.scope} /> {token.expired && <Badge tone="red">{t('expired')}</Badge>}
              </p>
              <p className="muted text-xs">
                {token.lastUsed ? t('Last used: {date}', { date: formatDate(token.lastUsed) }) : t('Never used')} · {token.expiresAt ? t('Expires: {date}', { date: formatDate(token.expiresAt) }) : t('Does not expire')}
              </p>
            </div>
            <ConfirmIconButton
              label={t('Revoke {name}', { name: token.name })}
              question={{ title: t('Revoke token'), text: t('“{name}” will stop working immediately.', { name: token.name }), action: t('Revoke') }}
              onConfirm={() => revoke.mutate(token.id)}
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

const scopeBadges: Record<TokenScope, { tone: 'blue' | 'red'; label: string } | null> = {
  '': null,
  read: { tone: 'blue', label: msg('read only') },
  manage: { tone: 'red', label: msg('management') },
};

function ScopeBadge({ scope }: { scope: TokenScope }) {
  const badge = scopeBadges[scope];
  if (!badge) return null;
  return <Badge tone={badge.tone}>{t(badge.label)}</Badge>;
}

const uses = [
  { value: '', label: msg('Files') },
  { value: 'read', label: msg('Read settings') },
  { value: 'manage', label: msg('Manage') },
];

function CreateToken({ base, management, queryKey, onClose }: { base: string; management: boolean; queryKey: QueryKey; onClose: () => void }) {
  const create = useAction({
    run: (d: FormData) => api.post<{ token: string }>(base, { name: d.get('name'), scope: d.get('scope') ?? '', days: Number(d.get('days')) }),
    refresh: [queryKey],
    inForm: true,
  });
  if (create.data) {
    return (
      <Modal title={t('Copy the token now')} onClose={onClose}>
        <div className="grid gap-5">
          <p className="muted text-sm">{t('It will not be shown again. Save it in the settings of your application.')}</p>
          <SuccessMark className="justify-self-center" label={t('Token created')} />
          <CodeBox text={create.data.token} label={t('Copy token')} />
          <Button className="justify-self-end" onClick={onClose}>{t('I have saved it')}</Button>
        </div>
      </Modal>
    );
  }
  const expiry = [
    { value: '0', label: t('Never') },
    { value: '30', label: t('30 days') },
    { value: '90', label: t('90 days') },
    { value: '365', label: t('1 year') },
  ];
  return (
    <Modal title={t('Create token')} onClose={onClose}>
      <ModalForm onSubmit={create.mutate} onClose={onClose} busy={create.isPending} error={create.error} action={t('Create token')}>
        <Field label={t('Name')} name="name" placeholder={t('production server')} required maxLength={100} autoFocus />
        {management && (
          <>
            <Segments label={t('Use')} name="scope" value="" options={uses.map((use) => ({ ...use, label: t(use.label) }))} />
            <p className="muted text-xs">{t('Files is for your applications. The other two let another program, such as a server panel, see or change this Blobgate.')}</p>
          </>
        )}
        <Segments label={t('Expires after')} name="days" value="0" options={expiry} />
      </ModalForm>
    </Modal>
  );
}
