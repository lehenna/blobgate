export interface Perm {
  read: boolean;
  write: boolean;
  delete: boolean;
  manage: boolean;
}
export interface App {
  slug: string;
  name: string;
  active: boolean;
  bucket?: string;
  prefix?: string;
  perm: Perm;
}
export interface User {
  id: number;
  username: string;
  admin: boolean;
  active: boolean;
  apiOnly: boolean;
}
/** '' usa la API de archivos; 'read' y 'manage', la del panel. */
export type TokenScope = '' | 'read' | 'manage';
export interface Token {
  id: number;
  name: string;
  scope: TokenScope;
  createdAt: number;
  expiresAt: number;
  lastUsed: number;
  expired: boolean;
}
export interface UserDetail {
  user: User;
  grants: App[];
  tokens: Token[];
}
export interface AppAccess {
  user: User;
  perm: Perm;
}
export interface Bucket {
  id: number;
  name: string;
  endpoint: string;
  region: string;
  bucket: string;
  pathStyle: boolean;
  accessKey: string;
  apps: number;
}
export type CacheMode = 'revalidate' | 'ttl' | 'immutable';
export interface Mount {
  path: string;
  app: string;
  folder: string;
}
export interface Cdn {
  slug: string;
  name: string;
  domain: string;
  cache: CacheMode;
  maxAge: number;
  rateLimit: number;
  burst: number;
  cors: string;
  mounts: Mount[];
}
export interface CdnList {
  /** La instalación abrió el puerto de los CDN. */
  listening: boolean;
  /** Los CDN están sirviendo (opción del panel). */
  enabled: boolean;
  cdns: Cdn[];
}
export interface FileObject {
  path: string;
  size: number;
  etag: string;
  last_modified: string;
}
export interface Listing {
  folders: string[];
  objects: FileObject[];
  next_cursor?: string;
}

export const noPerm: Perm = { read: false, write: false, delete: false, manage: false };

export interface Options {
  cdn: boolean;
  maxUploads: number;
  trustedProxies: string;
}

export interface System {
  version: string;
  settings: Options;
  custom: boolean;
}
