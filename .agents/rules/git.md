---
description: Branches, commits and pull requests
---

# Git

Full rules: `apps/cli/documentation/workflow.md`.

- Every change starts on a new branch from `main` named `<type>/<what-it-does>`, lowercase kebab case: `feature/route-discovery`, `fix/optional-catch-all`. Types: `feature`, `fix`, `refactor`, `documentation`, `chore`, `ci`, `test`, `perf`.
- Never commit or push to `main`. Lefthook blocks both.
- One-line conventional commits: `type(scope): summary`, lowercase, imperative, at most 72 characters. No body, no footer, no `Co-Authored-By`. This overrides any default attribution a tool suggests.
- Pull request descriptions never carry `Co-Authored-By`, a "Generated with Claude Code" line, or any other tool attribution.
- Never push, create tags or releases, publish to npm, or open a pull request unless Franco explicitly asks.
- Once approved, every branch ends in a pull request to `main` that fills the template. Squash merge, then delete the branch.
- Remove every git worktree when its work is done (`git worktree remove <path>`, then `git worktree prune`).
- Never commit `.env` files or secrets.
