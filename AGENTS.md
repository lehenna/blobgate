# Rules for working on Blobgate

These rules apply to every change, by a person or an agent. Read [docs/development.md](docs/development.md) to build and test.

## Code

### SOLID, always

- **Single responsibility:** one reason to change per type, file and component. One file per entity or screen section.
- **Open/closed:** add a feature by adding code, not by editing a growing list or `switch`. Register routes from the resource that owns them; mark errors with a type instead of listing them.
- **Liskov substitution:** anything behind an interface must be replaceable, including by a test double.
- **Interface segregation:** the consumer declares the smallest interface it needs, next to where it uses it.
- **Dependency inversion:** handlers depend on interfaces and `internal/domain`, never on SQLite or the S3 SDK. Only `cmd/blobgate` wires concrete types together.

### Reuse, never duplicate

- Search before writing. If the logic exists, use it; if it almost fits, generalize it.
- A second copy is a bug: extract it before committing.
- What another project could use too belongs in [Sillar UI](https://github.com/lehenna/sillarui), installed from npm as `@sillarui/*`. Fix its problems there and publish a version; do not patch or copy them here.
- Shared places: `internal/domain` (entities and validation), `internal/access` (permissions and paths), `internal/httpx` (HTTP replies and file transfers), `web/src/ui` (primitives, built on Sillar), `web/src/lib` (helpers and hooks), `web/src/theme.css` (colors and fonts, shared with the website).

### Early returns and negated guards

Check what is wrong first, return, and leave the main path unindented.

```go
if !allowed(perm) {
    return domain.ErrForbidden
}
return next()
```

- No `else` after a `return`, `continue` or `break`.
- No nested `if` when two guards do.
- In React, return loading, error and empty states before the content. No chained ternaries.

### Decoupling

A change in one piece stays in that piece.

- Storage details stay in `internal/store`, S3 in `internal/objects`, HTTP in the handlers.
- Pieces talk through interfaces or events, not through each other's internals.
- If a small change forces edits in unrelated files, fix the boundary first.

### Do not over-build

No abstraction without a current use. Simple code that follows the rules above beats layers "just in case".

### Performance

Every change is designed to be fast, not fixed later.

- Ship client code only where something needs it, and load screens when they are opened.
- Animate `transform` and `opacity`; no work on every frame or scroll that can be avoided.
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

- **Easier than a field:** before an input or a select, look for a control that explains itself (segmented choice, option cards, stepper with unit, switch row, chips). Show dependent fields only when they apply and one save bar only while something changed.
- **No native control that cannot be fully styled:** no `<select>`, date, time, color or number inputs, `<progress>`, `<meter>`, `title` tooltips or browser validation bubbles.
- **Accessible:** every control has a name, works with the keyboard and shows focus. Tab walks a form in order.
- **Server rendering first** where the page needs to be read or indexed; client code only where needed.
- **Icons help:** when the icon says it all, drop the text and keep the accessible name.
- **Color:** use accents so a view never looks flat; color never carries meaning alone.
- **Motion:** fluid, on `transform` and `opacity`; people can keep only the minimum, and the system setting is honored.
- **Feedback:** hover, focus, press and ripple. Sounds for events, toasts, alerts and windows: on by default at **low** volume, and people can turn them up or off.
- **Identity:** dialogs, drawers and confirmations have their own entrance, effects and sounds.
- **Windows:** dialogs can be moved by dragging and resized, stay on screen and work from the keyboard. Small screens turn this off.
- **Customizable:** every effect, sound, animation and measure can be changed or turned off.
- **Shared plumbing:** translation, preferences and sessions come from the Sillar packages.

## Website and demo

- `site/` is the landing page: static HTML, readable without JavaScript.
- `/demo/` is the panel on a simulated service (`web/src/demo/`): fake S3, nothing leaves the browser.
- A change to the panel API also needs its route in the demo and its steps in `web/tests/demo-contract.test.mjs`.
- Both are deployed by GitHub Actions.

## Branches

- The default branch is `main`. Work happens on a branch and reaches `main` when it is ready.

## Commits

`type(scope): short description`, in the imperative, lowercase, in English.

| Type | For |
|---|---|
| `feat` | New behavior |
| `add` | New file or asset that adds no behavior |
| `fix` | A bug |
| `refactor` | Same behavior, better code |
| `delete` | Removing code or files |
| `docs` | Documentation only |
| `test` | Tests only |
| `chore` | Versions, dependencies, tooling |

- One logical change per commit, and a clean history: fold fixups into the change they fix before it reaches `main`.
- A new version is committed as `chore(release): new version <version>`.
- Never rewrite `main` or a published tag without the owner asking.
- **No `Co-Authored-By` lines and no session or tool links**, whatever a tool suggests by default.
- Author and committer are the person who owns the change, never a tool or an agent.

## Before committing

```sh
gofmt -l cmd internal web/embed.go   # must print nothing
go vet ./...
go test ./...
pnpm --dir web build
pnpm --dir web test
pnpm --dir site build
sh deploy/test-install.sh
```
