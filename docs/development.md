# Development

Requires Go 1.27, Node 22 or later and pnpm.

```sh
go run ./internal/s3test/cmd     # simulated S3 on 127.0.0.1:9100 (path-style)
go run ./cmd/blobgate serve      # panel on :2562 and API on :2563; CDN on :2564
pnpm --dir web install
pnpm --dir web dev               # panel with live reload; uses the service on :2562
```

The service reads its configuration from the environment: set at least `BLOBGATE_MASTER_KEY` and, the first time, `BLOBGATE_ADMIN_PASSWORD`.

The rules for code and commits are in [AGENTS.md](../AGENTS.md).

## Sillar

The panel and the website are built with [Sillar UI](https://github.com/lehenna/sillarui) components, installed from npm as `@sillarui/*`. To update them:

```sh
pnpm --dir web up "@sillarui/*" --latest
pnpm --dir site up "@sillarui/*" --latest
```

Fix component problems in Sillar and publish a new version; do not patch them here.

## Website and demo

`site/` is the project page, built with Astro into static HTML. Its `/demo/` is the panel itself running on a simulated Blobgate in the browser (`web/src/demo/`): no server, no storage, and it resets on reload.

```sh
pnpm --dir web install && pnpm --dir site install
pnpm --dir web dev:demo          # the demo with live reload
pnpm --dir site dev              # the project page
pnpm --dir site build            # both, into site/dist
pnpm --dir web test              # runs the same requests on Blobgate and on the demo; needs Go
```

A change to the panel API also needs its route in `web/src/demo/server/`, and its steps in `web/tests/demo-contract.test.mjs`.

[pages.yml](../.github/workflows/pages.yml) publishes it to GitHub Pages on every push to `main`. Enable it once in **Settings → Pages → Source: GitHub Actions**.

## Check

```sh
go vet ./...
go test ./...                    # -short skips the 1 GiB upload
# The same tests on PostgreSQL: set BLOBGATE_TEST_DATABASE_URL to an empty test database.
pnpm --dir web build             # checks types and builds the panel
pnpm --dir web test              # the demo answers like the service
pnpm --dir site build            # project page and demo
sh deploy/test-install.sh        # tests the installer with a simulated Docker
```

GitHub Actions repeats these checks on every pull request and also tests the installer with real Docker and Swarm ([deploy/test-docker.sh](../deploy/test-docker.sh)).

## Publish a version

1. Change the number in [VERSION](../VERSION), for example to `0.2.0`.
2. Commit as `chore(release): new version 0.2.0` and push to `main`.

The [release.yml](../.github/workflows/release.yml) workflow runs the tests, publishes `ghcr.io/lehenna/blobgate:0.2.0` and `:latest` for amd64 and arm64, and creates the `v0.2.0` tag and release. **You do not need to create the tag by hand.** If the tests fail, nothing is published. A push that does not change `VERSION` only runs the tests.

The first time, check on GitHub that the `blobgate` package is public: **Packages → blobgate → Package settings → Change visibility**. While it is private, the installer builds the image on each server.

## Structure

| | |
|---|---|
| `cmd/blobgate` | The `serve`, `healthcheck`, `reset-password` and `version` commands |
| `internal/domain` | Entities and their rules |
| `internal/fault` | Errors the person can fix |
| `internal/config` | Environment variables |
| `internal/store` | SQLite and PostgreSQL: queries, migrations, copy between them and SQLite backups |
| `internal/auth` | Passwords, tokens, encryption and sign-in limits |
| `internal/access` | Permissions and mapping of paths to S3 keys |
| `internal/objects` | S3 operations |
| `internal/httpx` | JSON replies, errors and file transfers |
| `internal/api` | REST API for applications |
| `internal/cdn` | Public server of published folders |
| `internal/ratelimit` | Request limits |
| `internal/settings` | Options changed from the panel |
| `internal/release` | Latest published version |
| `internal/panel` | Panel API and server of the interface |
| `web` | Interface in React and Vite with plain CSS (`src/styles`). Embedded in the binary. `src/ui` primitives, `src/lib` helpers, `src/pages` screens, `src/demo` simulated service |
| `site` | Project page in Astro, published with the demo |
| `deploy` | Swarm, Compose, systemd and OVHcloud policy |
| `install.sh` | Installer |
| `VERSION` | Version to publish |

All file access goes through `internal/access`: it is what keeps an app inside its prefix. The API and the panel share that function.

## Languages

The panel is written in English. `t('English text')` (`web/src/ui/i18n.ts`) looks the text up in
`web/src/locales/es.ts`, so a new or changed text needs its Spanish there; `web/tests/i18n.test.mjs` fails when
one is missing or left over. The same test reads the fixed sentences the server answers with from the Go code, so
keep those literal and put values in separate fields.
