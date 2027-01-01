# Map

Where things are. Rules: [AGENTS.md](../AGENTS.md) and [standards.md](standards.md).

Self-hosted gate between applications and S3-compatible storage: panel (2562), app API (2563) and public CDN (2564).
Go with SQLite or PostgreSQL; React and Vite panel with Sillar UI; Astro website.

## Tree

```text
cmd/blobgate/main.go     serve, healthcheck, reset-password, migrate, version; only wiring point
internal/
  domain/                entities and rules
  access/                permissions and path-to-key mapping
  store/                 SQLite and PostgreSQL; one migrations file for each
  api/                   app API (/v1)
  panel/                 panel API (router.go, one file per resource) and SPA server
  cdn/                   public CDN
  objects/               S3 operations
  httpx/                 HTTP replies and transfers
  config/                environment variables
  s3test/                simulated S3 for development
web/
  src/pages/             panel screens
  src/ui/                only place that imports Sillar UI
  src/theme.css          tokens (colors, fonts, sizes), shared with the website
  src/style.css          panel style entry
  src/styles/            base.css (shared with the website), primitives, shell, forms, screens, files
  src/lib/               api client, helpers, hooks
  src/locales/es.ts      Spanish translations
  src/demo/              simulated Blobgate for /demo/
  tests/                 boundary, i18n and demo contract tests
  embed.go               embeds web/dist in the binary
site/                    website
deploy/                  compose, Swarm, systemd and test scripts
docs/                    installation, configuration, api, cdn, database, operations, development, ovh
```

## I want to… → touch

| Change | Touch |
|---|---|
| App API route | `internal/api/`, `docs/api.md` |
| Panel API route | `internal/panel/` (`router.go` + resource), `web/src/demo/server/`, `web/tests/demo-contract.test.mjs` |
| DB schema | `internal/store/migrations.go` **and** `migrations_postgres.go` (position = version) |
| Permission | `internal/access/access.go`, `internal/domain/user.go`, `internal/store/grants.go`, `web/src/pages/permissions.tsx` |
| Panel screen | `web/src/pages/`, `web/src/Root.tsx`, `web/src/locales/es.ts` |
| Installer | `install.sh`, `deploy/test-install.sh` |
| Styles | `web/src/styles/` (panel), `site/src/styles.css` (website), tokens in `web/src/theme.css` |
| Website | `site/src/content.ts` |
| Release | `VERSION` |

## Commands

```sh
go run ./internal/s3test/cmd      # simulated S3
go run ./cmd/blobgate serve       # needs BLOBGATE_MASTER_KEY
pnpm --dir web dev                # panel
gofmt -l cmd internal web/embed.go && go vet ./... && go test ./...
pnpm --dir web build && pnpm --dir web test
pnpm --dir site build
sh deploy/test-install.sh
```

## Gotchas

- `web/dist/` is not committed: a Go build without `pnpm --dir web build` ships an empty panel.
- `web/tests/i18n.test.mjs` matches server sentences by regex: keep them literal.
- A changed `VERSION` on `main` publishes the image, tag and release; a push to `main` also deploys website and demo.

## Standards and releases

`scripts/check-standards.mjs` (configured in `scripts/standards.json`) enforces [standards.md](standards.md): run by
`.github/workflows/standards.yml` and the `.githooks/commit-msg` hook. Publishing: [releasing.md](releasing.md).
