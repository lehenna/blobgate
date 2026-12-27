import type { User } from '../../lib/types';
import { Badge } from '../../ui';

export function UserBadges({ user }: { user: User }) {
  return (
    <>
      {user.admin && <Badge tone="blue">admin</Badge>}
      {user.apiOnly && <Badge>API only</Badge>}
      {!user.active && <Badge tone="red">inactive</Badge>}
    </>
  );
}
