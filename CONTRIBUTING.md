# Contributing

The source of truth is [documentation/](./documentation/). Start with [workflow.md](./documentation/workflow.md), [engineering.md](./documentation/engineering.md) and [code.md](./documentation/code.md).

## Setup

1. Install Go 1.24 or later.
2. `make setup` installs the git hooks. Dev tools are pinned in `tools/go.mod`, nothing else to install.

## Branch and pull request flow

- Branch from `main` as `<type>/<what-it-does>`, for example `feature/route-discovery`. Types: `feature`, `fix`, `refactor`, `documentation`, `chore`, `ci`, `test`, `perf`.
- Never commit or push to `main`.
- One feature per pull request. Fill the template, link the issue, get CI green and at least one review.
- Pull requests are squash merged.

## Commits

One line, no body, no footer: `type(scope): summary`, lowercase and imperative. Example: `feature(loader): resolve [id] route folders`. Pull request descriptions carry no co-author or tool attribution line.

## Checks

```bash
make check
```

## Security

Report vulnerabilities privately, see [SECURITY.md](./SECURITY.md).
