# Contributing

The source of truth is [documentation/](./apps/cli/documentation/). Start with [workflow.md](./apps/cli/documentation/workflow.md), [engineering.md](./apps/cli/documentation/engineering.md) and [code.md](./apps/cli/documentation/code.md).

## Layout

The CLI lives in [`apps/cli/`](./apps/cli/) (Go module), the landing page in [`apps/web/`](./apps/web/) (Astro). A [`go.work`](./go.work) at the root ties the workspace together.

## Setup

1. Install Go 1.24 or later.
2. `make -C apps/cli setup` installs the git hooks. Dev tools are pinned in `apps/cli/tools/go.mod`, nothing else to install.

## Branch and pull request flow

- Branch from `main` as `<type>/<what-it-does>`, for example `feature/route-discovery`. Types: `feature`, `fix`, `refactor`, `documentation`, `chore`, `ci`, `test`, `perf`.
- Never commit or push to `main`.
- One feature per pull request. Fill the template, link the issue, get CI green and at least one review.
- Pull requests are squash merged.

## Commits

One line, no body, no footer: `type(scope): summary`, lowercase and imperative. Example: `feature(loader): resolve [id] route folders`. Pull request descriptions carry no co-author or tool attribution line.

## Checks

```bash
make -C apps/cli check
```

## Security

Report vulnerabilities privately, see [SECURITY.md](./SECURITY.md).
