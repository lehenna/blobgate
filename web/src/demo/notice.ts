import { onLanguageChange, t } from '../ui/i18n.ts';

/** Fixed, dismissible notice: nobody should believe anything is saved here. */
export function notice(text: () => string) {
  const box = document.createElement('p');
  box.className = 'demo-notice';
  box.setAttribute('role', 'note');
  const message = document.createElement('span');
  const home = Object.assign(document.createElement('a'), { href: '../' });
  const close = Object.assign(document.createElement('button'), { type: 'button', textContent: '×' });
  close.addEventListener('click', () => box.remove());
  const write = () => {
    message.textContent = text();
    home.textContent = t('About Blobgate');
    close.setAttribute('aria-label', t('Dismiss'));
  };
  write();
  onLanguageChange(write);
  box.append(message, home, close);
  document.body.append(box);
}
