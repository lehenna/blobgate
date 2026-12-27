/** Une clases, ignorando las que no apliquen. */
export const cx = (...c: (string | false | undefined)[]) => c.filter(Boolean).join(' ');
