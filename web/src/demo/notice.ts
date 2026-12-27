/** Aviso fijo y descartable: nadie debe creer que aquí se guarda algo. */
export function notice(text: string) {
  const box = document.createElement('p');
  box.className = 'demo-notice';
  box.setAttribute('role', 'note');
  const home = Object.assign(document.createElement('a'), { href: '../', textContent: 'About Blobgate' });
  const close = Object.assign(document.createElement('button'), { type: 'button', textContent: '×' });
  close.setAttribute('aria-label', 'Dismiss');
  close.addEventListener('click', () => box.remove());
  box.append(Object.assign(document.createElement('span'), { textContent: text }), home, close);
  document.body.append(box);
}
