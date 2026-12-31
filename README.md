<h1><img src="web/public/favicon.svg" alt="" width="36"> Blobgate</h1>

A gate between your applications and your S3 storage. Each app stores its files with its own token, can only reach its own space, and never sees the bucket credentials.

**[Website](https://lehenna.github.io/blobgate/)** · **[Try the demo](https://lehenna.github.io/blobgate/demo/)** (simulated, runs in your browser)

![Files of an app in the Blobgate panel](docs/panel.jpg)

- **REST API** for your applications, with read, write and delete permissions.
- **Web panel** for apps, files, users, permissions, tokens, buckets and CDNs.
- **Public CDN**: publish the folders you choose, with cache and request limits.
- **Any S3:** OVHcloud, AWS, MinIO and other compatible providers. You can combine several buckets.
- **Lightweight:** a single Go process with SQLite, or your own [PostgreSQL](docs/database.md). Files stream through without being stored on the server.

## Install

All you need is Docker. On your server, run:

```sh
sh -c "$(curl -fsSL https://raw.githubusercontent.com/lehenna/blobgate/main/install.sh)"
```

If you use Docker with `sudo`, put it in front: `sudo sh -c "..."`.

The installer detects Swarm, Compose or plain Docker, asks how you want to reach the panel (domain behind a proxy, Tailscale or private network, or only from the server) and does the rest. When it finishes, it tells you which command to run to update, change the settings or uninstall.

> [!IMPORTANT]
> At the end it shows the **master key**. Save it in your password manager: without it, the S3 credentials in a backup cannot be recovered.

More options, proxy settings and manual installation: [docs/installation.md](docs/installation.md).

## First steps

Sign in to the panel as `admin`, then:

1. **Buckets:** register your bucket and click **Test connection**. If it is an OVHcloud bucket, follow [this guide](docs/ovh.md) first.
2. **Apps:** create an app and choose its bucket and prefix.
3. **Users**: create a user of type **Application**, turn on its permissions for the app and create its token.

You can now use the API with that token:

```sh
export BLOBGATE_API=http://blobgate:2563
export BLOBGATE_TOKEN=bg_...

# Upload
curl -H "Authorization: Bearer $BLOBGATE_TOKEN" -H "Content-Type: image/png" \
  -T photo.png "$BLOBGATE_API/v1/apps/shop/objects/photos/photo.png"

# Download
curl -H "Authorization: Bearer $BLOBGATE_TOKEN" \
  "$BLOBGATE_API/v1/apps/shop/objects/photos/photo.png" -o photo.png
```

## Concepts

| | |
|---|---|
| **Bucket** | A real bucket, with its endpoint and its encrypted credentials |
| **App** | A space inside a bucket: bucket + prefix. Prefixes cannot overlap |
| **User** | A person, who signs in to the panel with a password, or an application, which only uses the API |
| **Permissions** | Per user and app: read, write, delete and manage |
| **Token** | A key for the API. It has the permissions of its user and is shown only once |

**Manage** lets a user grant or remove the other three permissions in that app, for users that already exist. **Admins** have full access, and so do their tokens: do not use an admin token in an application.

## Documentation

| | |
|---|---|
| [Installation](docs/installation.md) | Installer, proxy, manual installation and running without Docker |
| [OVHcloud bucket](docs/ovh.md) | Create the bucket and a user with only the permissions it needs |
| [REST API](docs/api.md) | Routes, parameters, responses and errors |
| [CDN](docs/cdn.md) | Publish folders without a token, proxy, cache and limits |
| [Configuration](docs/configuration.md) | Environment variables and networks |
| [Operations](docs/operations.md) | Backups, restore, passwords, troubleshooting and uninstall |
| [Development](docs/development.md) | Build, test and publish versions |

## Limits

- A single replica, even with PostgreSQL.
- It is not an S3 server: applications use its REST API, not an S3 SDK.
- No presigned URLs, quotas, versioning or two-factor authentication.

## License

[MIT](LICENSE)
