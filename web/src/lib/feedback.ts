import { createStore } from './store';
import { toast as show } from '../ui';
import { t } from '../ui/i18n';

export function toast(text: string, error = false, sound?: string) {
  show(text, { tone: error ? 'danger' : 'success', duration: error ? 7000 : 3000, sound });
}
export const toastError = (e: unknown) => toast(e instanceof Error ? e.message : String(e), true);

export interface Question {
  title: string;
  text: string;
  action: string;
}
export type Pending = Question & { resolve: (ok: boolean) => void };
export const question = createStore<Pending | null>(null);

export const ask = (q: Question) => new Promise<boolean>((resolve) => question.set({ ...q, resolve }));

export async function copy(text: string) {
  try {
    await navigator.clipboard.writeText(text);
  } catch {
    // Without HTTPS the browser does not offer the modern clipboard.
    const area = document.createElement('textarea');
    area.value = text;
    (document.querySelector('dialog[open]') ?? document.body).append(area);
    area.select();
    const ok = document.execCommand('copy');
    area.remove();
    if (!ok) return toast(t('Could not copy. Select the text by hand.'), true);
  }
  toast(t('Copied'), false, 'copy');
}
