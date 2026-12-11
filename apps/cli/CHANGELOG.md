# Changelog

Version 0.x until `route.go` stops being experimental in Next.js. Changing the names of generated types is a breaking change.

## 0.2.0 (unreleased)

- **Breaking:** the output is no longer one folder per route. nxtgo writes `api.ts` and, with Zod on, `api.zod.ts`. The `<METHOD>Query`, `<METHOD>Body`, `<METHOD>Response` and `Params` exports are gone: use `Routes["METHOD /path"]` or `ResponseOf<"METHOD /path">`. Old generated files are deleted on the next run.
- Typed fetch client in `api.ts`, with no dependencies: `api`, `createClient` (with `baseUrl`) and `ApiError`.
- Form fields and file uploads read in `POST`, `PUT` and `PATCH` handlers are typed as `form`.
- `netip.Addr` is `string` and `*big.Int` is `number`.
- nxtgo refuses to overwrite a file that does not start with its header.

## 0.1.0

First release.

- Discover `route.go` files in the Next.js routes folder, including `[id]`, `[...slug]`, `[[...slug]]` and route group folders, and type-check them with the Go toolchain.
- Infer request bodies, responses, params and query parameters from standard `net/http` handlers, following helpers in the module.
- Generate TypeScript types that mirror the route tree, with `encoding/json` semantics (tags, `omitempty`, embedded structs, maps, `time.Time`, generics).
- Generate optional Zod schemas for params, query and body, for Zod 3 and 4, including `validate` tags.
- Interactive wizard that saves its answers under the `"nxtgo"` key of `package.json`, and the flags `--in`, `--out`, `--zod`, `--no-zod`, `--all`, `--yes`.
- `--watch` to regenerate on change and `--check` to fail CI when the types are out of date.
- Warnings with file, method, reason and hint: when a type cannot be inferred with certainty, nxtgo emits `unknown`.
- Distribution through `npx nxtgo`, `npm i -D nxtgo` and `go install`.
