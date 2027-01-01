# Rules for working on Blobgate

These rules apply to every change, by a person or an agent. Read [docs/development.md](docs/development.md) to build and test.

Read [docs/standards.md](docs/standards.md) (shared base: code, architecture, design, experience, git and how
Claude's agents work) and [docs/map.md](docs/map.md) (where things are). This file holds what is particular to this
project and **wins over the base**.

## Code

### Go structure

- One file per entity or screen section.
- Register routes from the resource that owns them; mark errors with a type instead of listing them.
- Handlers depend on interfaces and `internal/domain`, never on SQLite or the S3 SDK. Only `cmd/blobgate` wires concrete types together.

### Reuse, never duplicate

- What another project could use too belongs in [Sillar UI](https://github.com/lehenna/sillarui), installed from npm as `@sillarui/*`. Fix its problems there and publish a version; do not patch or copy them here.
- Shared places: `internal/domain` (entities and validation), `internal/access` (permissions and paths), `internal/httpx` (HTTP replies and file transfers), `web/src/ui` (primitives, built on Sillar), `web/src/lib` (helpers and hooks), `web/src/theme.css` (colors, fonts and sizes) and `web/src/styles/base.css` (reset and element defaults), both shared with the website.

### Decoupling

Storage details stay in `internal/store`, S3 in `internal/objects`, HTTP in the handlers.

### Performance

- Load screens when they are opened.
- Stream files; never hold a whole upload or download in memory on the server.

### Language

Everything is written in English: identifiers, comments, documentation, the installer, logs, errors and interface
texts. Other languages exist only as i18n translations of the English text (Sillar's `translate` and `addMessages`),
never written into the code or screens. Comments explain why, not what.

## Theme

- **Concept:** a gatehouse that guards your files. **Motif:** a row of small arches under titles. **Palette:** petrol and saffron.
- The logo (`web/public/favicon.svg`) and the illustration (`web/src/ui/gate.svg`) are single files shared by the panel, the website and the README.
- Sections keep their usual names (Users, Buckets, CDN): a themed name only if it replaces one without losing meaning, and never one that makes the navigation grow.
- The theme never changes the wording of errors, confirmations or security messages.

## UI and UX

- **Library:** Sillar UI (`@sillarui/*`), imported only from `web/src/ui`; a test checks it.
- Follow its [UI rules](https://github.com/lehenna/sillarui/blob/main/docs/ui-rules.md).
- **Styling:** plain CSS with BEM classes, in `web/src/styles/` by area and `site/src/styles.css`; values come from `theme.css`.
- **Sounds:** wherever they play, a control turns them off and sets the volume (Sillar's `PreferencesPanel`): the account page, and a menu on the sign-in screen and the website.

## Website and demo

- `site/` is the landing page: static HTML, readable without JavaScript.
- `/demo/` is the panel on a simulated service (`web/src/demo/`): fake S3, nothing leaves the browser.
- A change to the panel API also needs its route in the demo and its steps in `web/tests/demo-contract.test.mjs`.
- Both are deployed by GitHub Actions.

## Differences from the base

- Spanish exists only as i18n translations of the English text (Sillar's `translate` and `addMessages`).
- A changed `VERSION` on `main` publishes a release.

## Before committing

```sh
node scripts/check-standards.mjs   # shared rules: commits, versions, language, styling, lint
gofmt -l cmd internal web/embed.go   # must print nothing
go vet ./...
go test ./...
pnpm --dir web build
pnpm --dir web test
pnpm --dir site build
sh deploy/test-install.sh
```
