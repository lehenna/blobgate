import { t } from '../ui/i18n.ts';

/** Fixed, dismissible notice: nobody should believe anything is saved here. */
export function notice(text: string) {
  const box = document.createElement('p');
  box.className = 'demo-notice';
  box.setAttribute('role', 'note');
  const home = Object.assign(document.createElement('a'), { href: '../', textContent: t('About Blobgate') });
  const close = Object.assign(document.createElement('button'), { type: 'button', textContent: '×' });
  close.setAttribute('aria-label', t('Dismiss'));
  close.addEventListener('click', () => box.remove());
  box.append(Object.assign(document.createElement('span'), { textContent: text }), home, close);
  document.body.append(box);
}
