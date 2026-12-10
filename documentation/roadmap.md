# Roadmap

Eight milestones, M0 through M7. Each ends with a verifiable acceptance criterion before moving to the next. The order puts the riskiest work first (loading code from `[id]` folders and analyzing handlers) and leaves for last what depends on the earlier pieces working.

| Milestone | Deliverable | Acceptance criterion |
| --- | --- | --- |
| **M0** Skeleton | Repo with an English `README.md`, MIT license, `go.mod`, `cmd/nxtgo/main.go` that prints the version, basic CI (`go vet`, `go test`, lint), npm name reservation | `go run ./cmd/nxtgo --version` works and CI is green |
| **M1** Corpus | `testdata/go/` with the 12 handler styles and hand-written expected `.ts` files; `testdata/next/` app with Next 16.5 and `route.go` | Every case has its golden; the example app runs with `next dev` |
| **M2** Loader | Route discovery and loading with `go/parser` + `go/types` for `[id]` and `(group)` folders, plus `go/packages` for shared packages | For each corpus case, its handlers are listed and imported types are resolved; time is measured with 30 routes |
| **M3** Analyzer | Detection of body, response, params, and query according to the pattern table | All resolvable corpus cases yield the correct type, and unresolvable ones yield `unknown` with a warning |
| **M4** TS generator | IR to TypeScript with full JSON semantics and the mirrored output tree | Golden files match byte for byte and pass `tsc --noEmit` in `strict` mode |
| **M5** Wizard and Zod | Wizard, `nxtgo` key in `package.json`, Zod schemas from `validate`; branded CLI (`internal/terminal`: palette, ASCII logo, clack-style prompts, styled summary and warnings with lipgloss) | Guided first run end to end in `testdata/next/` |
| **M6** Watch and check | `--watch`, `--check`, adjustment of `dev` and `build` scripts | `--check` fails in CI when types are out of date |
| **M7** Packaging and launch | npm packages per platform, `go install`, README with a GIF demo, `0.1.0` release | `npx nxtgo` works on a clean macOS, Linux, and Windows machine |

## Decisions the agent does not make alone

- Moving from M2 to M3 if the loader misses the time target or does not resolve `[id]` folders: report to Franco with the measurements.
- Any change to the output format after M4.
- Publishing to npm, creating releases, or pushing tags.

## Out of scope for v1

Version 1 does one thing: Go to TypeScript and Zod for Next.js routes.

- **Typed client:** a generated `api.notes.get()` function. The natural v2, as a self-contained generated file with no runtime package.
- **Server Actions that call Go:** generating `'use server'` actions with the types ready.
- **Routers other than `net/http`:** chi, gin, echo, fiber. `route.go` uses `net/http`, so v1 does too.
- **OpenAPI output.**
- **`proxy.go` support** and WebSockets (Next does not support them in `route.go` either).
- **Other frameworks:** Vite, Remix, Astro. The focus is Next.js.

## Risks

| Risk | Why it matters | Mitigation |
| --- | --- | --- |
| `route.go` is experimental | The API may change and break discovery | `0.x` version, re-read the documentation before M2, isolate Next-specific logic in `discovery/` |
| Vercel may build this into Next | It would leave the CLI with no reason to exist | Compete on analysis quality and experience; community value and brand show up before any official feature |
| Static inference has limits | An `any` with no clues cannot be resolved | `unknown` with a warning, never an invented type; optional help through a `// nxtgo:response` comment |
| `--all` exposes too much | Database models and sensitive fields would reach the frontend | Explicit warning; the default is only what the routes reach |
| The loader fails on `[id]` folders | It is the core of the product | Validate it in M2 before building the rest |
| Few public projects with `route.go` | The corpus may not represent real usage | Complement with handlers from real Go repos and adjust as real user cases appear |
| The user's Go code changes between versions | A new pattern breaks inference | Corpus tests in CI and clear warnings for anything unrecognized |

## Open questions

1. Resolved 2026-12-08: Next ignores handlers declared as `var PUT = func(...)`. The example app answered 405 with no build error or warning, so discovery only looks for top-level functions, and nxtgo warns when it finds a `var` named after an HTTP method.
2. Can handlers be generic or wrapped in middleware, and how will the analyzer detect them?
3. Measured 2026-12-08: loading 30 routes takes about 240ms warm and 260ms cold on the development machine (one corpus case alone also takes about 240ms, mostly `go list`). Skipping function bodies outside the module halved the time. No cache is needed for now; re-measure on real projects.
4. Is the `// nxtgo:response` comment needed for v1, or are warnings enough?
5. Which URL do calls from the Next server to the Go routes use? Only matters for the later Server Actions idea.
6. Does version 2 of `encoding/json` (experimental in Go) change any rule in the table?
7. Should the name "nxtgo" be checked for trademark conflicts before the public launch?
