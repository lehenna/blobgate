import { language, t } from '../ui/i18n';

export const baseName = (path: string) => path.replace(/\/$/, '').split('/').pop() ?? '';

export function formatBytes(n: number): string {
  if (n < 1024) return `${n} B`;
  const units = ['KB', 'MB', 'GB', 'TB'];
  let i = -1;
  do {
    n /= 1024;
    i++;
  } while (n >= 1024 && i < units.length - 1);
  const digits = n < 10 ? 1 : 0;
  return `${n.toLocaleString(language, { minimumFractionDigits: digits, maximumFractionDigits: digits })} ${units[i]}`;
}

// Built on each call: the language can change while the page is open.
export const formatDate = (d: string | number) =>
  new Date(typeof d === 'number' ? d * 1000 : d).toLocaleString(language === 'en' ? 'en-GB' : language, { dateStyle: 'medium', timeStyle: 'short' });

const nouns = {
  app: (n: number) => (n === 1 ? t('{n} app', { n }) : t('{n} apps', { n })),
  file: (n: number) => (n === 1 ? t('{n} file', { n }) : t('{n} files', { n })),
  folder: (n: number) => (n === 1 ? t('{n} folder', { n }) : t('{n} folders', { n })),
};
export const count = (n: number, noun: keyof typeof nouns) => nouns[noun](n);

export const slugify = (s: string) =>
  s.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '').slice(0, 63).replace(/-+$/, '');

/** Match for the search boxes. */
export const matches = (term: string, ...fields: (string | undefined)[]) => fields.join(' ').toLowerCase().includes(term.trim().toLowerCase());
