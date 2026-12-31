# Database

Blobgate keeps its settings, users, permissions and tokens in a database. The files stay in your buckets either way.

| | SQLite (default) | PostgreSQL |
|---|---|---|
| Setup | Nothing to do | A database you already run |
| Backups | A daily copy, the last 7 are kept | Yours, with the tools of your PostgreSQL |
| Replicas and failover | No | Yours: Blobgate only reads and writes |

With PostgreSQL, Blobgate still runs as a single instance: part of its state lives in memory.

## Use PostgreSQL

Create an empty database and a user that owns it. Then run `install.sh` and choose PostgreSQL, or set `BLOBGATE_DATABASE_URL`:

```
postgres://blobgate:password@db.internal:5432/blobgate
```

Blobgate creates its tables on the first start. The database must be reachable from the Docker network of Blobgate. Add `?sslmode=require` to the URL when the connection leaves a private network, and percent-encode symbols in the password.

## Move an existing installation

Run `install.sh`, choose **Change the settings**, pick PostgreSQL and accept copying the data. If the copy fails, nothing changes.

By hand, with the database still unused:

```sh
docker run --rm --network NETWORK -v blobgate_data:/data -e BLOBGATE_MIGRATE_TO ghcr.io/lehenna/blobgate migrate
```

`BLOBGATE_MIGRATE_TO` holds the destination URL. Then set `BLOBGATE_DATABASE_URL` to the same value and restart, **keeping the same master key**. Avoid changes in the panel between the copy and the restart.

To go back to SQLite with the current data, run the command with `BLOBGATE_DATABASE_URL` set to PostgreSQL and `BLOBGATE_MIGRATE_TO=sqlite`, into an empty data folder.
