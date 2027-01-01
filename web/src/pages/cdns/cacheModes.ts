import type { CacheMode } from '../../lib/types';
import { msg } from '../../ui/i18n';

export const cacheModes: Record<CacheMode, { label: string; hint: string; icon: string }> = {
  ttl: { icon: 'clock', label: msg('For a time'), hint: msg('Changes are seen when the time runs out.') },
  revalidate: { icon: 'refresh', label: msg('Revalidate'), hint: msg('Changes are seen immediately. Browsers ask every time.') },
  immutable: { icon: 'lock', label: msg('Immutable'), hint: msg('Kept for a year. To change a file, upload it with a new name.') },
};
