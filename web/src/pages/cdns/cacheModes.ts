import type { CacheMode } from '../../lib/types';
import { t } from '../../ui/i18n';

export const cacheModes: Record<CacheMode, { label: string; hint: string; icon: string }> = {
  ttl: { icon: 'clock', label: t('For a time'), hint: t('Changes are seen when the time runs out.') },
  revalidate: { icon: 'refresh', label: t('Revalidate'), hint: t('Changes are seen immediately. Browsers ask every time.') },
  immutable: { icon: 'lock', label: t('Immutable'), hint: t('Kept for a year. To change a file, upload it with a new name.') },
};
