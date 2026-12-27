import type { CacheMode } from '../../lib/types';

export const cacheModes: Record<CacheMode, { label: string; hint: string; icon: string }> = {
  ttl: { icon: 'clock', label: 'For a time', hint: 'Changes are seen when the time runs out.' },
  revalidate: { icon: 'refresh', label: 'Revalidate', hint: 'Changes are seen immediately. Browsers ask every time.' },
  immutable: { icon: 'lock', label: 'Immutable', hint: 'Kept for a year. To change a file, upload it with a new name.' },
};
