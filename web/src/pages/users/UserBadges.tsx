import type { User } from '../../lib/types';
import { Badge, t } from '../../ui';

export function UserBadges({ user }: { user: User }) {
  return (
    <>
      {user.admin && <Badge tone="blue">{t('admin')}</Badge>}
      {user.apiOnly && <Badge>{t('API only')}</Badge>}
      {!user.active && <Badge tone="red">{t('inactive')}</Badge>}
    </>
  );
}
