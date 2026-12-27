# Installation

- [With the installer](#with-the-installer)
- [Panel over Tailscale, internal API](#panel-over-tailscale-internal-api)
- [Proxy](#proxy)
- [Manual, with Docker Swarm](#manual-with-docker-swarm)
- [Manual, with Docker Compose](#manual-with-docker-compose)
- [Without Docker](#without-docker)

## With the installer

Requirements: Docker running, `curl` and an internet connection. Nothing else needs to be installed.

```sh
sh -c "$(curl -fsSL https://raw.githubusercontent.com/lehenna/blobgate/main/install.sh)"
```

If you use Docker with `sudo`, put it in front: `sudo sh -c "..."`.

The installer saves itself in `/opt/blobgate`, or in `~/blobgate` if you are not root, and downloads the prebuilt image `ghcr.io/lehenna/blobgate`. If it cannot download the image, it builds it with Docker on the server.

| Optional variable | |
|---|---|
| `BLOBGATE_VERSION=0.1.0` | Installs that version instead of the latest one |
| `BLOBGATE_DIR=/path` | Keeps the installation in another folder |

Inside a copy of the repository, `sh install.sh` builds the image from the code in that folder.

| You choose | On a Swarm manager | On any other Docker |
|---|---|---|
| Domain, proxy in Docker | `blobgate` stack with Docker secrets | Container in the proxy's network |
| Domain, proxy installed on the server | Container on `127.0.0.1` | Container on `127.0.0.1` |
| Private network or Tailscale | Container on the IP you choose | Container on the IP you choose |
| Only this server | Container on `127.0.0.1` | Container on `127.0.0.1` |

The container is created with Compose if available, otherwise with `docker run`. Swarm managers also get a container when ports have to be opened, because Swarm publishes them on every IP of the server.

**What it creates**

| | |
|---|---|
| `.env` | Settings, in the installation folder. Outside Swarm it contains the master key |
| `blobgate_data` | Volume with the database and its backups |
| `blobgate_master_key`, `blobgate_admin_password` | Docker secrets, only in Swarm |
| `blobgate`, `blobgate_net` or `proxy_net` | Docker network, if the one you choose does not exist |

**Update:** run `install.sh` in the installation folder and choose **Update to version …**. It downloads the latest version. The service stops for a few seconds.

**CDN:** the installer asks whether to turn it on (it is, by default) and, if the panel listens on an IP, whether to open its port `2564` there. See [CDN](cdn.md).

**Use the API from another container:** connect it to the same Docker network as Blobgate and use `http://blobgate:2563`.

## Panel over Tailscale, internal API

The panel is only open in your tailnet, and your apps use the API inside Docker. You need no domain or proxy, and nothing is opened on the public IP.

In the installer, choose:

1. **Over the private network or Tailscale**, then the IP marked as Tailscale.
2. The Docker network of your apps, for example `proxy_net`.
3. **No** when asked whether to open the API outside Docker.

| | |
|---|---|
| Panel | `http://100.x.x.x:2562`, from the devices in your tailnet |
| API | `http://blobgate:2563`, from the containers and services in that network |

To sign in only from the server itself, choose **Only from this server**. It asks the same questions.

### Non-attachable network

In Swarm, a regular container can only join a network created with `--attachable`. To check yours:

```sh
docker network inspect proxy_net -f '{{.Attachable}}'
```

If the answer is `false`, choose **Create a new network (blobgate_net)** in the installer, then add that network to the stacks that use the API:

```yaml
services:
  my-app:
    networks: [proxy_net, blobgate_net]

networks:
  proxy_net:
    external: true
  blobgate_net:
    external: true
```

### After a server restart

Docker may start before Tailscale and fail to find the IP. To make it wait, run `sudo systemctl edit docker`, add these lines and save:

```ini
[Unit]
Wants=tailscaled.service
After=tailscaled.service
```

Restart the server when convenient and check that Blobgate responds. If it did not start, run `docker start blobgate`.

## Proxy

The panel is on port `2562` of the `blobgate` container. The proxy must use HTTPS and must not limit the size or duration of uploads. If Blobgate was installed on `127.0.0.1`, replace `blobgate:2562` with `127.0.0.1:2562`.

Do not publish port `2563` if only your containers use the API.

### Nginx Proxy Manager

Create a proxy host:

- **Scheme** `http`, **Forward Hostname** `blobgate`, **Forward Port** `2562`.
- **SSL:** request a certificate and turn on **Force SSL**.
- **Advanced:**

```nginx
client_max_body_size 0;
proxy_request_buffering off;
proxy_buffering off;
proxy_read_timeout 300s;
proxy_send_timeout 300s;
```

### Nginx

```nginx
location / {
    proxy_pass http://127.0.0.1:2562;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    client_max_body_size 0;
    proxy_request_buffering off;
    proxy_buffering off;
    proxy_read_timeout 300s;
    proxy_send_timeout 300s;
}
```

### Caddy

```caddy
blobgate.example.com {
    reverse_proxy blobgate:2562
}
```

### Check the visitors' IP

After you sign in to the panel, the Blobgate logs should show your real IP in `login`. If the same internal IP always appears, check `BLOBGATE_TRUSTED_PROXIES` and that the proxy sends `X-Forwarded-For`. Otherwise, all visitors share the same limit of failed sign-in attempts.

## Manual, with Docker Swarm

On the manager node that will hold the data, with [deploy/swarm.yml](../deploy/swarm.yml) in the current folder:

```sh
openssl rand -base64 32 | tee /dev/tty | docker secret create blobgate_master_key -
```

Save the master key shown on screen. Then create the `admin` password, from 12 to 72 characters:

```sh
stty -echo; IFS= read -r PW; stty echo
printf %s "$PW" | docker secret create blobgate_admin_password -; unset PW
```

Deploy with your proxy's network:

```sh
export BLOBGATE_IMAGE=ghcr.io/lehenna/blobgate:0.1.0
export NETWORK=proxy_net
export NODE=$(docker info -f '{{.Swarm.NodeID}}')
export BLOBGATE_PUBLIC_URL=https://blobgate.example.com
export BLOBGATE_TRUSTED_PROXIES=$(docker network inspect $NETWORK -f '{{(index .IPAM.Config 0).Subnet}}')
docker stack deploy -c swarm.yml blobgate
```

In Portainer, paste that file and define the same variables. The secrets must exist first.

To update, change the version in `BLOBGATE_IMAGE` and deploy again.

## Manual, with Docker Compose

In a copy of the repository:

```sh
cp .env.example .env      # then fill it in
docker network create blobgate
docker compose --env-file .env -p blobgate -f deploy/compose.yml \
  -f deploy/compose.panel-port.yml -f deploy/compose.api-port.yml up -d
```

Remove `compose.api-port.yml` if only the containers in the `NETWORK` network use the API. Remove `compose.panel-port.yml` too if you reach the panel through a proxy in that same network.

## Without Docker

Build the binary on any computer with Go 1.27, Node 22 or later and pnpm:

```sh
pnpm --dir web install && pnpm --dir web build
CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o blobgate ./cmd/blobgate
```

On the server, with systemd:

1. Copy the binary to `/usr/local/bin/blobgate`.
2. Save the master key in `/etc/blobgate/master_key` and the `admin` password in `/etc/blobgate/admin_password`, owned by root with `0600` permissions.
3. Copy [deploy/blobgate.service](../deploy/blobgate.service) to `/etc/systemd/system/` and adjust its addresses.
4. Run `systemctl daemon-reload` and `systemctl enable --now blobgate`.
