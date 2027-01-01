import { openDialog } from '@sillarui/core';
import { Alert, Dialog, Form } from '@sillarui/react';
import { useEffect, useId, type ReactNode } from 'react';
import { Button } from './Button';
import { t } from './i18n';

/** Opens the freshly mounted dialog as modal. */
export function useModal() {
  const id = useId();
  useEffect(() => {
    const dialog = document.getElementById(id) as HTMLDialogElement;
    if (dialog.open) return;
    openDialog(id);
    // showModal focuses "Close": the first field is better, when there is one.
    dialog.querySelector<HTMLElement>('input:not([type=radio], [type=hidden])')?.focus();
  }, [id]);
  return id;
}

export function Modal({ title, onClose, wide, children }: { title: string; onClose: () => void; wide?: boolean; children: ReactNode }) {
  const id = useModal();
  return (
    <Dialog id={id} title={title} className={wide ? 'modal-wide' : undefined} movable resizable maximizable={wide} remember={wide ? 'preview' : undefined} onSlClose={onClose}>
      {children}
    </Dialog>
  );
}

/** Form inside a modal, with error and buttons. */
export function ModalForm({ onSubmit, onClose, busy, error, action, children }: {
  onSubmit: (data: FormData) => void;
  onClose: () => void;
  busy: boolean;
  error: Error | null;
  action: string;
  children: ReactNode;
}) {
  return (
    <Form
      className="grid gap-5"
      onSubmit={(e) => {
        e.preventDefault();
        onSubmit(new FormData(e.currentTarget as HTMLFormElement));
      }}
    >
      {children}
      <FormError error={error} />
      <div className="flex justify-end gap-2">
        <Button variant="ghost" onClick={onClose}>
          {t('Cancel')}
        </Button>
        <Button type="submit" busy={busy}>
          {action}
        </Button>
      </div>
    </Form>
  );
}

export function FormError({ error }: { error: Error | null }) {
  if (!error) return null;
  return <Alert tone="danger">{error.message}</Alert>;
}
