# nxtgo

nxtgo is a Go CLI that reads the `route.go` files of a Next.js project and generates TypeScript types and optional Zod schemas for everything those routes receive and return, with one command and no annotations.

All project documentation lives in `apps/cli/documentation/`. There is no other source of truth: if a rule is not written there, it is not a rule.

| file | what it covers | read it before |
| --- | --- | --- |
| `apps/cli/documentation/context.md` | What nxtgo is, Next.js `route.go`, problem, users, competition | any product decision |
| `apps/cli/documentation/product.md` | Wizard, output tree, flags, warnings, ease of use | any CLI behavior or message |
| `apps/cli/documentation/requirements.md` | Pipeline, analyzer patterns, JSON to TypeScript table, Zod, scope | touching analysis or generation |
| `apps/cli/documentation/engineering.md` | Architecture, layout, stack, locked decisions | creating or moving any file |
| `apps/cli/documentation/code.md` | Naming, files, functions, errors, comments, anti-slop | writing any line of code |
| `apps/cli/documentation/testing.md` | Handler corpus, golden files, JSON semantics, quality criteria | writing or changing tests |
| `apps/cli/documentation/distribution.md` | npm wrapper, Go install, name, versioning | packaging or releasing |
| `apps/cli/documentation/roadmap.md` | Milestones M0 to M7, scope, risks, open questions | starting a new piece of work |
| `apps/cli/documentation/workflow.md` | Commands, hooks, branches, commits, pull requests, how the agent works | committing or opening a pull request |

## Rules that apply to every change

- Work on a branch named `<type>/<what-it-does>`, never on `main`. One branch, one pull request, one feature.
- Commits are one-line conventional commits: `feature(loader): resolve [id] route folders`, `documentation(workflow): describe hooks`. No body, no footer, no co-author line, no tool attribution, even if a tool suggests one.
- Never push, tag, release, publish to npm, or open a pull request unless Franco explicitly asks.
- One milestone at a time. Show measurements against its acceptance criterion and wait for confirmation.
- Never emit an incorrect type without a warning: when in doubt, `unknown` plus a warning.
- Never use the em dash character.
- Everything in the repository is in English.
- Files stay under 300 lines, functions small, dependencies minimal.
- No `CLAUDE.md` or `AGENTS.md` in the repository root.
- When a decision is not covered, resolve it from the principles in `apps/cli/documentation/`, then write it down in `engineering.md` under locked decisions with the date.

Path-scoped rules live in `.agents/rules/`. Installed skills live in `.agents/skills/`. Vendored skills are third party: when one disagrees with `apps/cli/documentation/`, `apps/cli/documentation/` wins.
