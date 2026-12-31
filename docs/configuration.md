# Configuration

The installer writes these values to `.env`. To change them, run `install.sh` in the installation folder and choose **Change the settings**.

## Service variables

| Variable | Default | |
|---|---|---|
| `BLOBGATE_MASTER_KEY` | required | Encrypts the S3 credentials. At least 32 random characters |
| `BLOBGATE_ADMIN_PASSWORD` | | Password of `admin`, from 12 to 72 characters. Only used on the first start |
| `BLOBGATE_PUBLIC_URL` | | URL of the panel. With `https`, the session cookie is `Secure` |
| `BLOBGATE_TRUSTED_PROXIES` | none | Proxy IPs or networks, separated by commas. `X-Forwarded-For` is only accepted from them |
| `BLOBGATE_MAX_UPLOADS` | `16` | Simultaneous uploads. Each one normally uses 8 MiB of memory |
| `BLOBGATE_PANEL_ADDR` | `127.0.0.1:2562` | Where the panel listens |
| `BLOBGATE_API_ADDR` | `127.0.0.1:2563` | Where the API listens |
| `BLOBGATE_DATA_DIR` | `./data` | SQLite database and its backups |
| `BLOBGATE_DATABASE_URL` | none | `postgres://...` to use [your own PostgreSQL](database.md) instead of SQLite |
| `BLOBGATE_CDN_ADDR` | `127.0.0.1:2564`, `0.0.0.0:2564` in Docker | Where the [CDN](cdn.md) listens. `off` closes it |
| `BLOBGATE_TLS_CERT`, `BLOBGATE_TLS_KEY` | | Certificate and key to serve HTTPS without a proxy, on every port |

`BLOBGATE_MASTER_KEY`, `BLOBGATE_ADMIN_PASSWORD` and `BLOBGATE_DATABASE_URL` also accept a `_FILE` variant with the path of a file. Docker and systemd secrets use it.

The Docker image listens on `0.0.0.0` and stores its data in `/data`. The published ports decide what is open to the outside.

## Deployment variables

Used by `install.sh` and the files in `deploy/`.

| Variable | |
|---|---|
| `MODE` | `swarm`, `compose` or `docker`. Written by the installer |
| `NETWORK` | Docker network it connects to |
| `BIND` | Server IP where the ports are opened. Empty if none are opened |
| `PANEL_PORT`, `API_PORT`, `CDN_PORT` | Ports on the server |
| `OPEN_API` | `no` if the API stays inside the Docker network |
| `NODE` | ID of the Swarm node that holds the data |
| `DATABASE` | `sqlite` or `postgres`. Written by the installer |
| `DATABASE_SECRET` | In Swarm, the secret that holds the database URL |
| `BLOBGATE_IMAGE` | Image to deploy |

## Which network to use

| Network | How |
|---|---|
| **Public** | Always with HTTPS: behind a proxy or with your own certificate |
| **Tailscale** | On the server's `100.x` IP. Traffic is already encrypted. [It can be combined with an internal API](installation.md#panel-over-tailscale-internal-api) |
| **LAN** | On the private IP. Traffic is not encrypted: use it only if you trust that network |
| **Containers only** | No open ports: `http://blobgate:2563` inside the Docker network |

Docker opens published ports **even if UFW blocks them**. That is why the installer limits them to one IP and warns you if it is not private.

## Changed from the panel

Under **Settings**, an admin changes without restarting whether the CDN serves, the simultaneous uploads and the trusted proxies. What is changed there replaces the variable; what is not, keeps following it. **Use installation values** discards the changes.

The same screen checks for a new version when asked. To update, run the installer: Blobgate has no access to Docker and cannot replace itself.
