# Engineering

Architecture, stack, layout, and locked decisions. Code rules live in [code.md](./code.md).

## Architecture

The CLI is written entirely in Go, because `go/parser`, `go/types`, and `go/packages` exist only there and resolve aliases, generics, embedded structs, and constants the same way the compiler does. It is a single binary with no runtime dependencies, and the user already has Go installed because `route.go` requires it.

The data flow is linear, and each stage lives in its own package:

```
discovery → loader → analyzer → semantics → generators → filesystem
  routes      types    handlers   JSON rules   ts + zod     writer
```

Inside `generators`, `collect` turns analyzed routes into endpoints, `names` merges and names the types, and `typescript`, `client` and `zod` write `api.ts` and `api.zod.ts`.

## Repository layout

Every folder is one lowercase word, because Go package names are. Each package is split into subfolders by concern: the parent holds the shared types and imports no subfolder, and each subfolder imports the parent.

```
nxtgo/
├── cmd/nxtgo/main.go        # only parses commands and delegates to internal/
├── internal/
│   ├── commands/            # command wiring, flags, version
│   ├── configuration/       # "nxtgo" key in package.json: the Config type and defaults
│   │   ├── packagejson/     # reads and edits the key as text
│   │   └── questions/       # first-run questions and detected defaults
│   ├── discovery/           # shared types: Route, Param, Warning
│   │   ├── routes/          # orchestration: app folder, walking, building routes
│   │   ├── segments/        # folder segments to output path and params, layout checks
│   │   └── gofiles/         # Go file selection and build constraints
│   ├── loader/              # shared types: Program, Route, Handler, Warning
│   │   ├── program/         # orchestration: Load
│   │   ├── module/          # go.mod scanner
│   │   ├── parse/           # parsing route files, import paths
│   │   ├── imports/         # go/packages call, body stripping, package errors, importer
│   │   ├── check/           # type-checking, ParamValues stub
│   │   └── handlers/        # handler detection, signatures, variable warnings
│   ├── analyzer/            # shared types for what a route receives and returns
│   │   ├── routes/          # orchestration: analyze every route
│   │   ├── body/            # request body decoding
│   │   ├── response/        # response writes, status and content type
│   │   ├── params/          # path params
│   │   ├── query/           # query string reads
│   │   ├── literal/         # map and slice literals
│   │   ├── escape/          # writes to a literal after it is built
│   │   └── flow/            # helper calls and variable flow
│   ├── semantics/           # neutral type model, and encoding/json rules to TypeScript
│   │   ├── convert/         # Go types to the model
│   │   ├── fields/          # struct field names and omission
│   │   ├── known/           # well-known library types
│   │   └── tags/            # json and validate tags
│   ├── generators/          # shared types for generation
│   │   ├── tree/            # orchestration: builds api.ts and api.zod.ts
│   │   ├── collect/         # analyzed routes to endpoints and their named types
│   │   ├── names/           # merging identical types, unique names
│   │   ├── typescript/      # named types and the Routes interface
│   │   ├── client/          # typed fetch client appended to api.ts
│   │   └── zod/             # schema generator (bundle, checks, render, schema)
│   ├── filesystem/
│   │   ├── writer/          # writes the tree, removes stale generated files, compares
│   │   └── watcher/         # fsnotify, debounce
│   └── terminal/            # palette, styles and text wrapping
│       ├── box/             # boxed text
│       ├── field/           # prompts
│       ├── mark/            # logo
│       ├── step/            # spinner and steps
│       ├── summary/         # run summary
│       └── warnings/        # warning list
├── testdata/go/             # handler corpus and expected .ts files (golden)
├── testdata/next/           # example Next.js app with route.go
├── npm/                     # wrapper package and per-platform binaries
├── documentation/           # the single source of truth
├── tools/                   # pinned dev tools (lefthook, golangci-lint) in their own module
├── .github/                 # CI, templates, dependabot
├── .agents/                 # AGENTS.md, rules, skills (source of truth for agents)
└── .claude/                 # CLAUDE.md, settings, symlinks into .agents
```

Packages appear when their milestone starts, not before.

## Stack

| Need | Choice | Reason |
| --- | --- | --- |
| Parse and type-check Go | `go/parser`, `go/types`, `go/packages` | Official and exact |
| Commands and flags | stdlib `flag` or `urfave/cli` | Few commands; Cobra would be overkill |
| Interactive wizard | `bubbletea` and `bubbles` (`textinput`) | Clack-style prompts, one at a time, full control of the layout |
| Watch | `fsnotify` | Standard in Go |
| Write TypeScript | Our own code (`strings.Builder` or `text/template`) | Deterministic output without depending on Prettier |
| Tests | Golden files with the stdlib | Each JSON rule is a case |
| Lint | `golangci-lint` v2 | One config, one command |
| Git hooks | `lefthook` | Same tool as the other repos, runs from `go tool` |

Dev tools are pinned in `tools/go.mod` and run with `go tool -modfile=tools/go.mod`. They never enter the product `go.mod`, which stays minimal. Every runtime dependency needs a justification in the pull request that adds it.

## Locked decisions

- 2026-12-08: Go module `github.com/francogalfre/nxtgo`, minimum Go 1.24 (the same floor `route.go` requires).
- 2026-12-08: Documentation lives in `documentation/`, split by topic. The original PRD was split into these files and removed.
- 2026-12-08: Dev tools in a separate `tools/` module so the product `go.mod` carries only runtime dependencies.
- 2026-12-08: Commit types are `feature`, `fix`, `refactor`, `documentation`, `chore`, `ci`, `test`, `perf`, `build`, `revert`.
- 2026-12-08: No `CLAUDE.md` or `AGENTS.md` in the repository root. They live in `.claude/` and `.agents/`.
- 2026-12-08: The handler corpus lives in `testdata/go/<case>/`, one self-contained Go module per case with its expected output tree. The output format it fixes is described in `requirements.md`.
- 2026-12-08: All test fixtures live under `testdata/`, split into `go/` (handler corpus) and `next/` (example Next.js app). There is no top-level `examples/` folder.
- 2026-12-08: Pull requests use the sections What changed, Why changed and Summary, written as prose.
- 2026-12-08: First runtime dependency is `golang.org/x/tools` (for `go/packages`), pinned to v0.42.0 with `x/sync` v0.19.0 and `x/mod` v0.33.0, the newest releases that still allow `go 1.24.0` in `go.mod`. Upgrading them must not raise the Go floor.
- 2026-12-08: The loader type-checks route folders under the synthetic path `<module>/.nxtgo/route/<output path>` and injects a `ParamValues` stub, because route folders are not valid import paths and Next generates that helper at build time.
- 2026-12-08: Packages outside the user's module are parsed without function bodies (`packages.Config.ParseFile`); type errors caused only by the missing bodies are filtered. Packages inside the module keep full syntax so the analyzer can follow helpers.
- 2026-12-08: Each package is split into subfolders by concern: the parent holds the shared types and imports no subfolder, each subfolder is a package named after what it does and imports the parent, and orchestration lives in its own subfolder (`discovery/routes`, `loader/program`). Blank-line spacing is enforced by the `wsl_v5` linter. Comments are rare: one short line only where the name does not explain the code.
- 2026-12-08: The CLI look and feel uses the Charm stack: `charmbracelet/bubbletea` and `bubbles` for prompts (one small program per question, in `internal/terminal/field`), `charmbracelet/lipgloss` for colors, the block logo and the summary. All styling lives in `internal/terminal` (palette, logo, components); no other package styles output directly.
- 2026-12-08: The analyzer never guesses. A reassigned variable, an unbound type parameter, a `w.Write` without a known Content-Type, a status that is not constant or differs between paths, and a call that receives `w` or `r` but cannot be followed all produce `unknown` or no entry plus a warning with file, method, reason and hint.
- 2026-12-08: The JSON semantics test overrides the requirements table. When they disagree, the table is corrected, never the other way.
- 2026-12-08: Charm versions on `go 1.24.0`: `charmbracelet/bubbletea` v1.3.6 and `charmbracelet/lipgloss` v1.1.1 (the newest releases whose `go.mod` allows 1.24). They leave `x/tools` v0.42.0, `x/sync` v0.19.0 and `x/mod` v0.33.0 untouched. Moving to huh v2 or bubbletea v2 needs a new decision.
- 2026-12-08: The `"nxtgo"` key of `package.json` holds `in` (the routes folder, such as `app` or `src/app`), `out`, `zod`, `scope` (`routes` or `all`) and `scripts`. It is edited as text so the rest of the file keeps its bytes, key order and indentation. With `scripts` on, `predev` and `prebuild` are set to `npx --yes nxtgo --yes`; an existing script with other content is kept and reported. Flags override saved answers, which override detected defaults.
- 2026-12-08: `charmbracelet/huh` was dropped. It cannot render the clack layout (gutter, collapsed answers, inline yes or no) without fighting its form padding, so prompts are small bubbletea models. The logo animation and the spinner use plain escape codes and are off without a terminal, with colors off, or when `CI` is set.
- 2026-12-08: The CLI never uses Bubble Tea or adaptive colors. Bubble Tea queries the terminal background in an `init`, which blocks up to 5 seconds on terminals that do not answer. Prompts read the raw terminal in `internal/terminal/field` and the palette uses fixed colors, so nothing asks the terminal anything. One accent (emerald), yellow for warnings, red for errors.
- 2026-12-08: Scope `all` generates every exported non-interface named type of the module packages the routes import, directly or through other module packages, into `api.ts`.
- 2026-12-08: Zod schemas are written only for what a request carries (params, query, body, form) and the types it reaches. The Zod major version comes from the range in `package.json` (3 or 4, default 4). A recursive generic type has no schema: it is `z.unknown()` with a warning, because a schema function cannot be annotated with its own type. A `validate` tag nxtgo cannot express keeps the base schema, adds a comment and a warning, and `dive` stops all later tags of that field. The corpus turns schemas on per case with a `zod` marker file (empty for Zod 4, `3` for Zod 3), so the TypeScript goldens stay independent of Zod.
- 2026-12-09: `--watch` uses `github.com/fsnotify/fsnotify` v1.9.0 (the standard Go file watcher; it works on Linux, macOS and Windows and keeps `go 1.24.0`). `--check` and the stale file cleanup treat a file as generated only when its first line is the nxtgo header, so nothing else in the output folder is ever read as stale or deleted.
- 2026-12-09: internal/ uses nine top-level packages named as long nouns (commands, configuration, discovery, loader, analyzer, semantics, generators, filesystem, terminal). Subfolders keep the split by concern.
- 2026-12-09: Releases run from `.github/workflows/release.yml` on a `v*` tag: GoReleaser (`.goreleaser.yaml`) builds five targets with `CGO_ENABLED=0` and the version through `-X main.version`, then `scripts/npm-publish.sh` copies each binary into `npm/platforms/nxtgo-<os>-<arch>/` and publishes the platform packages first and the `nxtgo` wrapper last, with provenance. npm authenticates through trusted publishing (OIDC, no token): the workflow installs npm 11 on Node 24, and the script adds `--provenance` only in GitHub Actions. The script skips versions already on the registry. Binaries are never committed. The version comes from the ldflag, falling back to `debug.ReadBuildInfo` for `go install`.
- 2026-12-10: The output is two files, not a tree that mirrors the routes: `api.ts` (every named type, a `Routes` interface keyed `"METHOD /path"`, and a typed fetch client with no dependencies) and `api.zod.ts`. One import gives the frontend every type, and per-route files repeated aliases and hid types. This replaces the per-route `route.ts`, `route.zod.ts` and `shared/<package>.ts` files. The client is a static `generators/client/runtime.ts` embedded in the binary, preceded by small per-route tables. nxtgo never overwrites a file that lacks its header.
- 2026-12-10: A route whose Go code does not load (an import no module provides, a type error) is skipped with a warning that names its folder, the failing import and the fix. The other routes are generated and the exit code stays 0, so `predev` and `prebuild` do not block the whole app. `--check` exits 1 when any route was skipped, because the types in the output folder are incomplete and CI must fail. Only when no route loads does the run fail with exit code 1 and write nothing, so the existing types are never wiped.
- 2026-12-10: The `predev` and `prebuild` scripts run `npx --yes nxtgo --yes`, not `nxtgo --yes`. The README tells users to run `npx nxtgo` without installing anything, so a bare `nxtgo` fails with `not found` on `npm run dev`. `npx --yes` fetches the package when it is not installed and uses the local binary when it is in `devDependencies`, and `--yes` stops npx from asking to install. The wizard does not add a dependency, because a project should not change its dependencies to run a script.
- 2026-12-11: Releases are automated by release-please in manifest mode (`release-please-config.json`, `.release-please-manifest.json`). Only `apps/cli` has a release: commits that touch only `apps/web` never cut one. Release type is `simple`, with `bump-minor-pre-major` so breaking changes bump the minor version while the CLI is 0.x. `feature` (and `feat`) bump the minor version, `fix` the patch. Squash-merge titles carry the type. The changelog is `apps/cli/CHANGELOG.md`.
- 2026-12-11: One workflow (`.github/workflows/release.yml`, on push to `main`) runs release-please and, when it reports a release, the `publish` job in the same run builds with GoReleaser and publishes to npm. A tag or release created with `GITHUB_TOKEN` does not trigger other workflows, so the publish job cannot be a separate workflow on `push: tags`. The file name stays `release.yml` because the npm trusted publisher points to it.
- 2026-12-11: The npm version is set from the release version by `scripts/npm-publish.sh` at publish time, for the wrapper and all five platform packages (and the wrapper's `optionalDependencies`). The `package.json` files in git keep their last published version, so release-please needs no extra-files entries.
- 2026-12-11: The wrapper is also published as `@francogalfre/nxtgo` to GitHub Packages (`scripts/npm-publish-github.sh`) with the same version, so the package appears under the repository's Packages. Its `optionalDependencies` still point to the public unscoped `nxtgo-<os>-<arch>` packages on npmjs, so the platform packages are not published to GitHub. Installing the GitHub copy needs a token with `read:packages`; `npx nxtgo` from npmjs is the install path.

- 2026-12-11: An explicit `--zod`, `--no-zod` or `--all` on a run that writes files (generate or `--watch`) is saved to the `"nxtgo"` key, so a later plain run such as the `predev` script produces the same output. When the key is missing, it is created from the detected defaults with `scripts` off, so no script is added. `--check` never writes `package.json`. The wizard is unchanged: its answers are saved as given.
- 2026-12-11: nxtgo works when the `go` on PATH is newer than the Go that built the binary (releases build with Go 1.24, users may run Go 1.27). The newer standard library source can fail to type-check with the older `go/types`, and `go/packages` then adds a 260 KB wall of "source-processing packages" notes. The loader ignores errors reported inside standard library packages (they are not user fixable, and the types nxtgo reads from them stay usable), and collapses the version notes of every other package into one error that says to update nxtgo. Releases keep building with Go 1.24. CI builds the loader tests with Go 1.24 and runs them with the newest `go` (`toolchains` job in `check.yml`).
- 2026-12-11: Flags are saved only after a run succeeds. A failed run (for example a project with no routes) leaves `package.json` untouched. The saved flags are reported with one muted line, `Saved --zod to package.json` (or `--no-zod` or `--all`), printed after the summary. In `--watch` they are saved after the first successful generation and the line is printed then.
- 2026-12-14: A response value is typed from its literal only while nxtgo can prove it is not written afterwards (`analyzer/escape`): every use of a `map[string]any` literal must be a read, a known read-only call (`fmt` printing, `log`, `slog`, `json` encoding) or a followed helper. Everything else is `unknown` plus a warning, even when the new value would have the same type. A second body write on one path makes that status `unknown` when either write is JSON. Writes in a returning block of a helper are not carried to the caller, because a guard helper that writes an error tells its caller to return.
- 2026-12-14: A later plain run reproduces the last saved one. When a run saves flags (`--zod`, `--no-zod` or `--all`), `--in` and `--out` of that run are saved too, both when creating the key and when updating it; `--in` or `--out` alone still save nothing. An empty `in`, `out` or `scope` in the key means the default. `--watch` reads the key again on every run, with flags over it. The stale file search skips `node_modules` and any folder below the output folder that holds a `package.json`, so another project's generated files are never deleted.
- 2026-12-14: When the routes are in `src/app`, the detected default output is `src/types/go`, because the usual `@/*` alias of such a project points to `./src/*`, so `@/types/go/api` keeps working. Saved answers and flags still win.
- 2026-12-14: An array in `query` or `form` repeats its key (`tag=go&tag=next`), which is how Go reads lists. Generated types write an empty object as `Record<never, never>` (same meaning as `{}`), so `api.ts` passes `@typescript-eslint/no-empty-object-type`.
- 2026-12-14: A request body read with `io.ReadAll` and never decoded is `body: unknown` (with the usual warning), so the client can send one without a new runtime path. The client sends it as JSON; raw bytes go in `init.body` with `body: undefined`. `GET`, `HEAD` and form handlers get no body.
- 2026-12-14: A call nxtgo cannot follow that receives the response writer poisons the statuses it may write instead of only warning, so a concrete type never stands next to an unseen write.
- 2026-12-14: Validate checks follow go-playground/validator on the Go type, not the JSON type: the model records whether a field is nilable and which scalar a named type is underneath. Behind a pointer or `[]byte` only nil counts as empty. Precision warnings of a struct field are printed once per run.
