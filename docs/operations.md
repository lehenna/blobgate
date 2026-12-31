# Operations

`install.sh` is the one in the installation folder: `/opt/blobgate`, or `~/blobgate` if it was not installed as root.

In these commands, `$(docker ps -qf name=blobgate)` finds the container in any installation mode.

## Logs

```sh
docker logs -f $(docker ps -qf name=blobgate)
```

## Forgotten password

Generates a new one and shows it. It also closes that user's sessions.

```sh
docker exec $(docker ps -qf name=blobgate) /blobgate reset-password admin
```

## Backups

Blobgate saves a daily copy of its database in the `backups` folder of the `blobgate_data` volume and keeps the last 7. **It does not copy the files in the bucket.** With [PostgreSQL](database.md), back up that database instead: Blobgate makes no copies of it.

To recover from losing the server you need, stored elsewhere:

- the **master key**;
- the `backups` folder.

To copy the backups to the current folder:

```sh
docker run --rm -v blobgate_data:/data:ro -v "$PWD":/copy alpine cp -r /data/backups /copy/
```

## Restore

1. Stop Blobgate: run `sh install.sh` and choose **Uninstall**. It keeps the data.
2. See which backups are available:

   ```sh
   docker run --rm -v blobgate_data:/data alpine ls /data/backups
   ```

3. Put the one you want in place of the current database. This step **replaces the current data**:

   ```sh
   docker run --rm -v blobgate_data:/data alpine sh -c \
     'cd /data && rm -f blobgate.db-wal blobgate.db-shm && cp backups/blobgate-YYYY-MM-DD.db blobgate.db && chown 65532:65532 blobgate.db'
   ```

4. Run `sh install.sh` and choose **Install it again**. On a new server it asks for the master key the backup was created with.

## Uninstall

`sh install.sh` → **Uninstall** stops Blobgate and keeps the data and the key.

To also delete the database, its backups and the key, **with no way back**:

```sh
docker volume rm blobgate_data
docker secret rm blobgate_master_key blobgate_admin_password   # only in Swarm
rm .env
```

The files in your buckets are not touched.

## Troubleshooting

| What happens | What to do |
|---|---|
| `docker` answers *permission denied* | Repeat the command with `sudo` in front |
| It does not start and mentions the master key | The key is not the one that created that data. Use the original one |
| Large uploads fail with error 413 | The proxy limits the size. Check [its settings](installation.md#proxy) |
| The proxy answers 502 | The proxy is not in the same Docker network as Blobgate |
| After a server restart it does not start on the Tailscale IP | Docker started before Tailscale. Run `docker start blobgate` and [make it wait](installation.md#after-a-server-restart) |
| **Test connection** fails with OVHcloud | Check that the region is in lowercase, the keys and [the user's policy](ovh.md) |
| Sign-in says there were too many attempts | Wait a few minutes. If it happens to everyone at once, check [the visitors' IP](installation.md#check-the-visitors-ip) |

## Good to know

- **A single replica.** Part of the state lives in memory, and two processes must not open the same SQLite file.
- **Deleting an app does not delete its files.** Another app with the same bucket and prefix would see them again.
- In Swarm, the database lives on one node. Always run the installer on that server.
