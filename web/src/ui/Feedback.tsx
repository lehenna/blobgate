import { ConfirmDialog, Feedback as Effects, Toaster } from '@sillarui/react';
import { question, type Pending } from '../lib/feedback';
import { useModal } from './modal';

/** Efectos, avisos y la pregunta de confirmación: uno por página. */
export function Feedback() {
  const pending = question.use();
  return (
    <>
      <Effects />
      <Toaster position="top" />
      {pending && <Confirm {...pending} />}
    </>
  );
}

function Confirm({ title, text, action, resolve }: Pending) {
  const id = useModal();
  return (
    <ConfirmDialog
      id={id}
      title={title}
      confirm={action}
      onSlClose={(e) => {
        resolve(e.detail === 'confirm');
        question.set(null);
      }}
    >
      {text}
    </ConfirmDialog>
  );
}
