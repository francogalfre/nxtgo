# Workflow

How to run, check, and ship a change. Architecture lives in [engineering.md](./engineering.md); code rules in [code.md](./code.md); tests in [testing.md](./testing.md); roadmap in [roadmap.md](./roadmap.md).

## How the agent works

1. **One milestone at a time.** Finish it, show the measurements against its acceptance criterion, and wait for confirmation before the next. Never deliver the whole plan at once.
2. **Risky parts first.** The milestone order is designed this way. Do not skip ahead.
3. **Be honest about results.** If something does not work, misses a case, or is slower than expected, say so with data.
4. **Do not invent APIs.** `route.go` is experimental: re-read the official documentation before M2 and verify assumptions against real Next.js 16.5.
5. **Never an incorrect type without a warning.** When in doubt, `unknown` plus a warning.

## Commands

Run from `apps/cli/` (or `make -C apps/cli <target>` from the root).

| command | what it does |
| --- | --- |
| `make setup` | install the git hooks (`lefthook install`) |
| `make build` | build `bin/nxtgo` |
| `make run` | `go run ./cmd/nxtgo` |
| `make lint` | golangci-lint, warnings are errors |
| `make format` | gofumpt and goimports, write in place |
| `make check-format` | formatters in check mode |
| `make vet` | `go vet ./...` |
| `make test` | `go test -race ./...` |
| `make check` | everything CI runs: format, vet, lint, test, em dash, file length |

Dev tools (`lefthook`, `golangci-lint`) are pinned in `tools/go.mod` and run through `go tool -modfile=tools/go.mod`. Nothing to install except Go 1.24 or later.

The example app in `testdata/next/` runs with `npm install` and `npx next dev` from that folder. With a snap Go, export `TURBOPACK_GO=/snap/go/current/bin/go` first.

## Git hooks

Lefthook runs on every commit and push. Never bypass it with `--no-verify`.

Run lefthook only through `make setup` or `bin/lefthook`, never through `go tool lefthook`. When `lefthook.yml` changes, any lefthook run reinstalls the hooks pointing at its own binary, and `go tool` builds that binary in a temporary folder that disappears, which silently disables the hooks.

- **pre-commit**: blocks commits on `main`; `gofmt`/`goimports` check on staged Go; `golangci-lint` on the repo; rejects em dashes; rejects Go files over 300 lines.
- **commit-msg**: one-line conventional commit, no body, no footer, no co-author.
- **pre-push**: the branch name must match `<type>/<what-it-does>`; `go test ./...` must pass.

## Branches

- Every change lives on a new branch named `<type>/<what-it-does>`, lowercase kebab case.
- Types: `feature`, `fix`, `refactor`, `documentation`, `chore`, `ci`, `test`, `perf`.
- Examples: `feature/route-discovery`, `fix/optional-catch-all`.
- Never commit or push to `main`.
- One branch, one pull request, one feature.

## Commits

- One-line conventional commit: `type(scope): summary`, for example `feature(loader): resolve [id] route folders` or `documentation(workflow): describe hooks`.
- Types: `feature`, `fix`, `refactor`, `documentation`, `chore`, `ci`, `test`, `perf`, `build`, `revert`.
- Scope is the package or area: `loader`, `analyzer`, `wizard`, `ci`, `repository`.
- Lowercase, imperative, no trailing period, at most 72 characters.
- No body, no footer, no `Co-Authored-By`, no other attribution to the agent, even if the tool suggests one.
- One commit per small logical change.

## Pull requests

- One topic per pull request, filled from the [template](../.github/pull_request_template.md).
- Title follows the commit format. Squash merge with the title as the commit message. Delete the branch after merge.
- CI green and at least one review.
- Pull request descriptions carry no co-author or tool attribution line.
- Do not push, create tags or releases, publish to npm, or open a pull request unless Franco explicitly asks.

## Closing out a change

Before reporting a change as done:

1. `make check` passes from `apps/cli/`.
2. The rules in [code.md](./code.md) that the linter cannot see hold.
3. Documentation is updated in the same pull request.
4. Anything not verified is stated explicitly.

## Releases

- release-please opens or updates a release pull request on every push to `main`. Merging it releases `apps/cli` only. Details in [distribution.md](./distribution.md).
- Repository setting required: Actions may create and approve pull requests.

## Documentation rules

- `documentation/` is the single source of truth. If a rule is not written there, it is not a rule.
- English, short direct sentences, no filler. Never use the em dash.
- New locked decisions go in [engineering.md](./engineering.md) with the date.
- No `CLAUDE.md` or `AGENTS.md` in the repository root: they live in `.claude/` and `.agents/`.
