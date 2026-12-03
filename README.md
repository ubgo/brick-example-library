# brick-example-library

A small sample component library for [brick](https://github.com/ubgo/brick), written the way you would write your own: started with `brick new library`, tested with `bricktest`, published at a Git tag. Use it to see what a library looks like from the inside, or vendor it into a site to try brick's library features.

![acme-ui components in a sample app](docs/screenshots/acme-ui-in-app.png)

*The stat cards, the price, and the "Release shipped" note come from this library; the chart and the table are the brick UI kit. Screenshot from [brick-example-app](https://github.com/ubgo/brick-example-app).*

## What is in it

The library is the root of this repository. The README, Taskfile, Go package and tests sit beside it, and `brick vendor` leaves them behind: it copies only the manifest, the licence, `components/` and the files those components import.

```text
brick-library.yaml          the manifest: name, components folder, engine pin, global stylesheets
components/
  Tokens.brick              --acme-* design tokens, linked on every page (global:)
  StatCard.brick + .css     typed props with oneof, its own sibling stylesheet
  Note.brick                slots: required children, optional title and actions blocks
  PriceTag.brick            a Starlark loader (lib/money.star) computes the price
  TeamList.brick            reads the library's own data/team.yaml; a scoped slot draws each row
  VoteButton.brick          a stateful component with an action
data/team.yaml              sample people (synthetic names), imported by TeamList
lib/money.star              price arithmetic, imported by PriceTag
LICENSE                     travels with every vendored copy
acmeui.go                   the same files as a Go package (embed), for Go programs; not vendored
acmeui_test.go              bricktest tests and golden files in testdata/; not vendored
README.md, Taskfile.yml     not vendored
```

A file that no component imports but a site needs (an image, a script module a site loads itself) would be listed in the manifest's `files:` (`files: [static/]`) so `brick vendor` copies it too.

| Component | Shows | Example |
|---|---|---|
| `StatCard` | `props:` with types, `required`, `default` and `oneof`; `cx` and `attrs` so a caller can add classes; a sibling `.css` file | `<StatCard label="Revenue" value="12.4" unit="k USD" trend="up" delta="+8%" />` |
| `Note` | `brick: {slots:}`: the body is required, `title` and `actions` are optional blocks | `<Note tone="warning"><brick:prop name="title">Heads up</brick:prop><p>Body</p></Note>` |
| `PriceTag` | `load:` a function from a `.star` module; the loader's dict becomes props | `<PriceTag amount="49" currency="EUR" discount="20" />` |
| `TeamList` | `use:` a data file through `~/`; a scoped slot (`.Slot`) | `<TeamList />` |
| `VoteButton` | `state:` and an action in `<brick:script>`; works without JavaScript too | `<VoteButton label="Useful" />` |
| `Tokens` | `global:` in the manifest: linked on every page that uses the library | (never written on a page) |

The styles read the library's own `--acme-*` tokens, and each token falls back to the brick UI kit's `--bk-*` token, so the library matches the kit (and its dark mode and accent colour) when both are on a page, and still looks right on its own.

## Use it in a site

### Vendored from the tag (no Go needed)

List it in the site's `brick.yaml`. The library is the repository's root, so the spec is the repository and the tag:

```yaml
libraries:
  - github.com/ubgo/brick-example-library@v0.2.0
```

(`v0.1.0` kept the library in an `acme-ui/` sub-folder, `github.com/ubgo/brick-example-library/acme-ui@v0.1.0`; that tag stays as it was.)

Then fetch it and commit what it writes:

```sh
brick vendor          # copies the library into brick_modules/ and pins every file in brick.lock
brick vendor -check   # in CI: brick_modules/ matches brick.lock, offline
```

A page can now write `<StatCard …>`, `<Note>`, `<PriceTag …>`, `<TeamList />` and `<VoteButton />` with no import line. `{{ assets }}` links the stylesheet of each component the page used plus `Tokens`.

### Prefix and only

Component names are global across a site's libraries, and the project's own `components/` always wins a name (the engine logs what it shadowed). This library calls its boxed note `Note` because the brick UI kit already has a `Callout`. When names collide, or you want only part of a library, give it a prefix and a list:

```yaml
libraries:
  - from: github.com/ubgo/brick-example-library@v0.2.0
    prefix: Acme              # <AcmeStatCard>, <AcmeNote>, …
    only: [StatCard, Note]    # the other components are not offered
```

### Embedded in a Go program

The root of this repository is also a Go package that embeds the library's files, so a Go program can use the library with no vendoring; `go.mod` pins its version:

```go
import acmeui "github.com/ubgo/brick-example-library"

opts := brick.Options{Libraries: []brick.Library{acmeui.Library()}}
// or let brick.yaml pick it by name (libraries: [acme-ui]):
err := cfg.Apply(&opts, acmeui.Library())
```

### What the host has to provide

| Component | Needs |
|---|---|
| `PriceTag`, `VoteButton` | a script engine: `brick.Options{Scripting: …}` from `github.com/ubgo/brick/contrib/script-starlark` (the `brick` CLI has one) |
| `VoteButton` | a state store: `brick.Options{State: state.Options{Store: …}}` (the `brick` CLI has one) |
| the others | nothing |

A complete app that vendors this library (and the UI kit) is [brick-example-app](https://github.com/ubgo/brick-example-app).

## Work on it

```sh
task test      # render every component and compare with testdata/*.golden (with -race)
task update    # rewrite the golden files after an intended change, then review the diff
task docs      # every component with its props and slots (brick docs)
task check     # fmt, vet and test: the gate before a tag
task hooks     # use .githooks/ (names guard and gitleaks before commits and pushes)
```

The tests in `acmeui_test.go` build an engine exactly as a host would and pin each component's output with `bricktest.Golden`; they also check that a wrong `oneof` value is refused, that `Tokens` is linked globally, that `prefix` and `only` work, and that `VoteButton` toggles through its action.

### Releasing a version

1. Run `task check`.
2. Bump `brick:` in `brick-library.yaml` if a component starts using a newer engine feature.
3. Tag and push: `git tag v0.2.1 && git push origin v0.2.1`. Never move a published tag: `brick vendor` refuses a tag whose files changed under a pinned `brick.lock`.

Sites upgrade by changing the tag in `brick.yaml` and running `brick vendor`.

## Versions

| This library | Works with |
|---|---|
| main (not tagged yet) | the components are `.brick` files, so a site needs a brick that reads `.brick` (commit `bc18da2` or later); the Go package and tests build against that commit |
| v0.2.0 | the library at the repository root; brick `>=0.1.0` (the manifest's `brick:` pin), and a `brick vendor` that copies only what the manifest declares (brick after commit `df528cc`; an older one also copies the README, Taskfile and `go.mod`); the Go package and tests build against the brick commit in `go.mod` |
| v0.1.0 | the library in the `acme-ui/` sub-folder; brick `>=0.1.0` |

## License

Apache-2.0, the same as brick. See [LICENSE](LICENSE).
