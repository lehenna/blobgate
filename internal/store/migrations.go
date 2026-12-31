package store

// migrations se aplican en orden; la posición es la versión del esquema.
var sqliteMigrations = []string{`
CREATE TABLE meta (key TEXT PRIMARY KEY, value BLOB NOT NULL) STRICT;
CREATE TABLE buckets (
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL UNIQUE COLLATE NOCASE,
  endpoint TEXT NOT NULL,
  region TEXT NOT NULL,
  bucket TEXT NOT NULL,
  path_style INTEGER NOT NULL,
  access_key TEXT NOT NULL,
  secret BLOB NOT NULL,
  version INTEGER NOT NULL DEFAULT 1,
  UNIQUE (endpoint, bucket)
) STRICT;
CREATE TABLE apps (
  id INTEGER PRIMARY KEY,
  slug TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  bucket_id INTEGER NOT NULL REFERENCES buckets(id) ON DELETE RESTRICT,
  prefix TEXT NOT NULL,
  active INTEGER NOT NULL DEFAULT 1
) STRICT;
CREATE INDEX apps_bucket ON apps(bucket_id);
CREATE TABLE users (
  id INTEGER PRIMARY KEY,
  username TEXT NOT NULL UNIQUE COLLATE NOCASE,
  password_hash TEXT NOT NULL,
  is_admin INTEGER NOT NULL,
  active INTEGER NOT NULL DEFAULT 1
) STRICT;
CREATE TABLE grants (
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  app_id INTEGER NOT NULL REFERENCES apps(id) ON DELETE CASCADE,
  can_read INTEGER NOT NULL,
  can_write INTEGER NOT NULL,
  can_delete INTEGER NOT NULL,
  can_manage INTEGER NOT NULL,
  PRIMARY KEY (user_id, app_id)
) STRICT, WITHOUT ROWID;
CREATE INDEX grants_app ON grants(app_id);
CREATE TABLE tokens (
  id INTEGER PRIMARY KEY,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  hash TEXT NOT NULL UNIQUE,
  created_at INTEGER NOT NULL,
  expires_at INTEGER NOT NULL DEFAULT 0,
  last_used_at INTEGER NOT NULL DEFAULT 0
) STRICT;
CREATE INDEX tokens_user ON tokens(user_id);
CREATE TABLE sessions (
  hash TEXT PRIMARY KEY,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  expires_at INTEGER NOT NULL
) STRICT, WITHOUT ROWID;
CREATE INDEX sessions_user ON sessions(user_id);
`, `
CREATE TABLE cdns (
  id INTEGER PRIMARY KEY,
  slug TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  domain TEXT NOT NULL,
  cache TEXT NOT NULL,
  max_age INTEGER NOT NULL,
  rate_limit INTEGER NOT NULL,
  burst INTEGER NOT NULL,
  cors TEXT NOT NULL
) STRICT;
CREATE UNIQUE INDEX cdns_domain ON cdns(domain) WHERE domain<>'';
CREATE TABLE cdn_mounts (
  cdn_id INTEGER NOT NULL REFERENCES cdns(id) ON DELETE CASCADE,
  path TEXT NOT NULL,
  app_id INTEGER NOT NULL REFERENCES apps(id) ON DELETE CASCADE,
  folder TEXT NOT NULL,
  PRIMARY KEY (cdn_id, path)
) STRICT, WITHOUT ROWID;
CREATE INDEX cdn_mounts_app ON cdn_mounts(app_id);
`, `
ALTER TABLE tokens ADD COLUMN scope TEXT NOT NULL DEFAULT '';
`}
