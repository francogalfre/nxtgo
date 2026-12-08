# Context

What nxtgo is, who it is for, and why it exists. Product behavior lives in [product.md](./product.md), requirements in [requirements.md](./requirements.md).

## Summary and vision

nxtgo is a CLI that reads the `route.go` files of a Next.js project and generates, with a single command, TypeScript types (and optionally Zod schemas) for everything those routes receive and return. The user writes no new code and adds no annotations to their Go: nxtgo analyzes the standard `net/http` code that already exists.

The promise is `npx nxtgo` and you are done: the frontend gets the types of the Go backend, organized and without rewriting them by hand. The short pitch is "tRPC, but with a Go backend".

- **Repository:** github.com/francogalfre/nxtgo (MIT license)
- **npm package and command:** `nxtgo` (free on npm as of 2026-12-08)
- **Maintainer:** Franco Galfre
- **GitHub description:** `Run one command, get TypeScript types and Zod schemas from your Go route handlers. Built for Next.js route.go.`
- **Topics:** nextjs, go, typescript, zod, codegen, cli

## Next.js route.go

Next.js 16.5 (2026-12-02) added `route.go` as an experimental feature: it lets you write Route Handlers in Go with `net/http`, and today there is no official way to share their types with the TypeScript frontend. Everything below was checked against the official page on 2026-12-08 (page last updated 2026-12-06; it names no Next.js version and says the feature is not recommended for production): https://nextjs.org/docs/app/api-reference/file-conventions/route-go

- **Activation:** `experimental.goRoutes: true` in the Next config (the same flag enables `proxy.go`). Turbopack is required, webpack is unsupported. Go 1.24 or later on the PATH, or `TURBOPACK_GO` pointing to the executable. Builds use CGO disabled and target the host platform. `next start` needs no Go compiler.
- **Location:** a `route.go` can live in any folder under `app/`. It is an ordinary Go package; every docs example uses `package route`. It cannot be `package main`, because Next generates the entrypoint and imports the route directory.
- **Handlers:** top-level functions `GET`, `POST`, `PUT`, `PATCH`, `DELETE`, `HEAD`, `OPTIONS` with signature `(w http.ResponseWriter, r *http.Request)` and no return value, declared inside `route.go`. Functions declared only in sibling files are not registered. The docs say nothing about `var GET = ...`, methods or wrapped handlers, so nxtgo treats them as unsupported. `HEAD` falls back to `GET`, `OPTIONS` answers 204 with an `Allow` header, other methods answer 405.
- **Structs and helpers:** they can live in `route.go`, in sibling `.go` files in the same folder (same package, no import), or in local and `internal` packages imported through the module path. Go's normal file selection applies: build constraints, platform suffixes and `_test.go` files are excluded, and excluded files may use any package name.
- **Module:** every route directory belongs to the same Go module, or none of them has a `go.mod`. A `go.mod` is only required to import packages such as `nextjs.org/go/proxy`; `next dev` and `next build` add the `nextjs.org/go` requirement and a local replacement. Unsupported: workspaces, vendoring, source symlinks, versioned replacements and directory replacements outside `turbopack.root`.
- **Special folders:** folders with brackets or parentheses (`[id]`, `(group)`) are compiled from a virtual directory and are not valid Go import paths.
- **Parameters:** `r.PathValue("slug")` returns the decoded value, with catch-all segments joined by `/`. Next also generates an in-package helper `ParamValues(r, "slug") []string`: one value for a single segment, one value per segment for a catch-all, and `nil` for an absent optional catch-all.
- **Generated code:** `zz_next_route_*.go` names are reserved for generated code. The `ParamValues` helper only exists at build time: plain `go run`, `go test` or `go/types` on the source see it as undeclared.
- **Build:** `next build` compiles all routes into a single executable; in dev, each route is compiled separately. Dependencies must already be in the module cache, because the build downloads nothing and never modifies `go.sum`.
- **Verified in `testdata/next/` (Next.js 16.5.1, 2026-12-08):** `next dev` and `next build` work, and neither modified `go.mod`, created `go.sum` or left `zz_next_route_*.go` files when no SDK package is imported. In dev every route runs as its own process, so package-level state is not shared between routes. `next dev` also writes `AGENTS.md`, `next-env.d.ts` and rewrites `tsconfig.json`.
- **Snap Go:** when `go` on the PATH is the snap launcher (`/snap/bin/go`), Next resolves the symlink to `snap` and every Go route fails with `unknown command "env"`. Set `TURBOPACK_GO=/snap/go/current/bin/go`.

The gap is concrete: Go and TypeScript share no types, so every struct that travels through a route is rewritten by hand.

## Problem and pain

Today every Go struct that travels through a route is rewritten by hand as a TypeScript type, and the two sides drift apart without anything warning you. With tRPC or Server Actions, type safety between server and client is free; with `route.go`, you lose exactly that advantage of having everything in one Next project.

- **Silent drift:** you add a field in Go, the frontend keeps compiling, and it fails only at runtime.
- **Types that lie:** a `*string` without `omitempty` arrives as `string | null`, a nil slice arrives as `null`, and a large `int64` loses precision. A hand-written type does not reflect any of this.
- **Duplicated validation:** rules like `validate:"required,max=120"` in Go and the same rules in Zod on the frontend.
- **Repeated work:** every new route forces you to hand-write interfaces for body, response, params, and query.

Why now: `route.go` came out days ago and people are only starting to try it. The only public repo with real `route.go` found (nextjs-drizzle-go, 0 stars) tackles the same need from the opposite side, generating Go structs from a Drizzle schema. That confirms sharing types between Next and Go is already a demand, but nobody covers the Go-to-TypeScript path with awareness of Next's routes.

## Target users and use cases

The main user is a TypeScript full-stack developer who is trying `route.go` on a real route and wants the backend types in their frontend with no effort.

| User | What they need |
| --- | --- |
| TS full-stack dev adding Go to their Next app (primary) | Types and Zod for their Go routes in one command, without learning another tool |
| Team with a Go backend adding a Next frontend | The contract between both sides should not depend on keeping it in sync by hand |
| Go dev who uses Next only as the frontend | A tool that respects their Go code as it is |

Use cases the product must cover end to end:

1. Add nxtgo to an existing project in under a minute: `npx nxtgo`, answer four or five questions, get the types.
2. Regenerate while developing with `nxtgo --watch`.
3. Fail CI if the types are out of date with `nxtgo --check`.

## Competition and how we stand out

No existing tool reads Next.js routes: the ones that convert Go structs to TypeScript know nothing about `[id]` folders or `route.go`, and the rest require changing how you write the backend. Star counts are approximate and must be verified before quoting them in the README.

| Tool | What it does | Why it does not cover this case |
| --- | --- | --- |
| tygo (~944 stars) | Converts Go structs to TS types | Types only, one file per package, no awareness of routes or Zod |
| guts (Coder, ~329) | TS type generator from Go with a type tree | Same limit: starts from structs, not handlers |
| go2ts (~83 for the most popular one; several repos share the name) | Converts structs to TS interfaces | Generic, no Next focus |
| quicktype (~13.9k) | JSON or schema to types in many languages | Starts from JSON, not from Go code |
| Huma + openapi-typescript, oapi-codegen | OpenAPI chain: Go to spec to TS | Forces adopting another framework or writing the spec |
| Connect-RPC / buf, Encore | Own contract (protobuf or framework) | Requires rewriting the backend around their model |
| nextjs-drizzle-go (0 stars) | Drizzle to Go structs | Opposite direction: does not generate TypeScript |

What makes nxtgo different, and what the product must deliver to sustain it:

1. **Understands Next routes:** `[id]`, `[...slug]`, `(group)` folders and `route.go` anywhere under `app/`.
2. **Zero code for the user:** infers body and response from standard `net/http` (decoders, encoders, own helpers, map literals), with no runtime package and no mandatory annotations.
3. **One command with a wizard:** first run asks questions, later runs just generate.
4. **Zod included:** schemas from the `validate` tags already present in the Go code.
5. **Correct JSON semantics:** `null`, `omitempty`, `int64`, enums, generics.
6. **Never silently wrong:** if it cannot infer a type, it emits `unknown` and reports exactly where and why.
7. **Organized output:** one file per route, mirroring `app/`, with shared types generated once.

Competitive risk: Vercel could build this into Next. The lasting differentiator is the quality of the analysis and the one-command experience, not just "generate types".
