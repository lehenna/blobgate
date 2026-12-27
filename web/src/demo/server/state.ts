import type { Bucket, Cdn, Options, Perm, Token, User } from '../../lib/types.ts';

export type UserRecord = User & { password: string };
export type BucketRecord = Omit<Bucket, 'apps'>;
export interface AppRecord {
  id: number;
  slug: string;
  name: string;
  bucketId: number;
  prefix: string;
  active: boolean;
}
export interface FileRecord {
  blob: Blob;
  modified: string;
}
export type TokenRecord = Omit<Token, 'expired'> & { userId: number };

export interface State {
  session: number | null;
  nextId: number;
  users: UserRecord[];
  buckets: BucketRecord[];
  apps: AppRecord[];
  /** Permisos por "usuario:app". */
  grants: Map<string, Perm>;
  /** Archivos por app (su id) y ruta. */
  files: Map<number, Map<string, FileRecord>>;
  tokens: TokenRecord[];
  cdns: Cdn[];
  options: Options;
  custom: boolean;
}

export const installed: Options = { cdn: true, maxUploads: 16, trustedProxies: '' };
export const DEMO_USER = { username: 'demo', password: 'demo-password' };

export function emptyState(admin = DEMO_USER): State {
  return {
    session: 1,
    nextId: 2,
    users: [{ id: 1, username: admin.username, password: admin.password, admin: true, active: true, apiOnly: false }],
    buckets: [],
    apps: [],
    grants: new Map(),
    files: new Map(),
    tokens: [],
    cdns: [],
    options: { ...installed },
    custom: false,
  };
}
