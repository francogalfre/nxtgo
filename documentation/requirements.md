# Requirements

The core is a five-stage pipeline written in Go: discover routes, load and type-check the code, analyze each handler, apply the JSON rules, and write TypeScript. The rule that governs everything: **when in doubt, emit `unknown` and warn, never guess.**

## 1. Route discovery

- Detect `app/` or `src/app/`; recursively scan every `route.go`, not only under `api/`.
- Ignore folders starting with an underscore (private in Next) and `_test.go` files.
- Turn folders into routes: drop `(group)` segments; `[id]` is a `string` param; `[...slug]` is `string[]`; `[[...slug]]` is an optional `string[]`.
- Respect Go's file selection: build tags, platform suffixes and the `zz_next_route_*.go` files Next generates are ignored.
- Only top-level functions named after an HTTP method inside `route.go` are handlers.
- Find `go.mod` by walking up from the routes. A project with no `go.mod` is valid: route folders then import only the standard library. Everything must work offline, using the module cache.

## 2. Loader

Standard Go tools (`go list`, `go/packages`) will likely fail on folders like `app/api/notes/[id]`, because they are not valid import paths. So the loader has two paths:

- **Route folders:** read the `.go` files in the folder with `go/parser` and type-check them with `go/types` under a synthetic package name, resolving imports with a custom importer.
- **Shared packages** (`internal/models`, `go/models`): load them normally with `go/packages`.
- **Generated helper:** `ParamValues` does not exist in the source. The loader declares `func ParamValues(r *http.Request, name string) []string` in the synthetic package before type-checking, the same way Next injects it at build time.
- **Speed:** one `packages.Load` call for every import of every route, with function bodies skipped outside the module. Measured: about 240ms for 30 routes.

This risk is validated first (milestone M2), before writing the analyzer.

## 3. Handler analyzer

For each `GET`, `POST`, etc. function, the analyzer walks the body and figures out what comes in and what goes out, using the **static type of the value at each call**, not the parameter type (which is usually `any`).

| Pattern the user already writes | What is inferred |
| --- | --- |
| `json.NewDecoder(r.Body).Decode(&x)`, also wrapped in `io.LimitReader`, `http.MaxBytesReader`, or with `DisallowUnknownFields` | `x` is the body |
| `json.Unmarshal(body, &x)` reading `r.Body` | `x` is the body |
| `var x struct{...}` anonymous as the decode target | Body with an inline type |
| `json.NewEncoder(w).Encode(v)` | `v` is the response |
| `json.Marshal(v)` followed by `w.Write` | `v` is the response |
| Own helper `writeJSON(w, status, v)` or `respondJSON(...)` | Follow the function up to 2 levels inside the module; `v` at each call is the response |
| Generic helpers `ReadJSON[T]` and `WriteJSON[T]` | Resolve `T` at the instantiation |
| Response `map[string]any{"issues": []IssueResponse{}}` | Object inferred from keys and value types: `{ issues: IssueResponse[] }` |
| Several `w.WriteHeader(http.StatusX)` with different shapes | One response per status when the status is a constant |
| `r.PathValue("id")`, `ParamValues(r, "id")` | Params from the folder, typed |
| `r.URL.Query().Get("q")`, `r.FormValue` | Optional query params of type `string` |
| `w.Write(bytes)` with `text/plain` or binary attachments | Non-JSON response: `string` or `Blob`, never an invented type |

If the value cannot be resolved to a concrete type (for example an `any` with no visible literal), the result is `unknown` with a warning that gives the file, method, and reason.

## 4. JSON to TypeScript semantics

This table defines the contract; every row must have its case in the test corpus.

| In Go | In TypeScript | Note |
| --- | --- | --- |
| `string`, `bool` | `string`, `boolean` | |
| `int`, `int32`, `float64` | `number` | |
| `int64`, `uint64` | `number` with a warning | Without the `,string` tag it can lose precision above 2^53. With `,string` it is `string` |
| `[]T` | `T[] \| null` | A nil slice serializes as `null` |
| `[N]T` | `T[]` | Fixed-length arrays are never `null` |
| `[]byte` | `string \| null` | Base64. A nil slice serializes as `null` |
| `*T` | `T \| null` | Required if it has no `omitempty` |
| Field with `omitempty` or `omitzero` (Go 1.24) | Optional property `x?:` | A pointer with `omitempty` is `x?: T` |
| Field with `json:"-"` or unexported | Omitted | |
| `map[string]T` | `Record<string, T> \| null` | A nil map serializes as `null` |
| `time.Time` | `string` | RFC 3339 |
| `time.Duration` | `number` | Nanoseconds |
| `json.RawMessage`, `any` | `unknown` | |
| Embedded struct without a tag | Fields flattened into the parent | Handle name collisions |
| `type Status string` with constants | Literal union | `"draft" \| "sent"` |
| Generics `Page[T]` | `Page<T>` | |
| Interface other than `any`, anonymous struct embedding a type with a marshaler | `unknown` with a warning | The JSON depends on the value inside, or on the promoted marshaler |
| Map key that is not a string or integer kind and has no `MarshalText` on the key type itself | `unknown` with a warning | `encoding/json` refuses such a map |
| Types with their own `MarshalJSON` or `MarshalText` | Known-types table or `unknown` with a warning | Known: `uuid.UUID` and `decimal.Decimal` to `string`; `pgtype.UUID`, `uuid.NullUUID` and `decimal.NullDecimal` to `string \| null` (they marshal `null` when not valid). `sql.Null*` have no `MarshalJSON`, so they are plain structs: `{ String: string; Valid: boolean }` |

## 5. Naming and collisions

- Unexported types that appear in a response are also generated, with the first letter capitalized in TypeScript.
- Two types with the same name in different packages are qualified with the package name, deterministically.
- A type named like a TypeScript global (`Record`, `Blob`, `Array`, `Partial`, `Required`, `Readonly`, `Pick`, `Omit`, `Date`, `Map`, `Set`, `Promise`, `Error`, `Object`, `String`, `Number`, `Boolean`) or like an export of the route (`Params`, `<METHOD>Query`, `<METHOD>Body`, `<METHOD>Response...`) gets the package name as a prefix: `ModelsRecord`.
- Function-local types with the same name in one package are numbered in the order the generator meets them (routes in order, methods as `GET`, `HEAD`, `POST`, ...): `response`, `response2`, `response3`. A local type also avoids the name of any package-level type.
- Types from shared packages go to `shared/<package>.ts`, once; routes import them. A top-level route folder named `shared` is an error, because its output would sit among those files.

## 6. Output format

Proposed in M1 and fixed by the golden files in `testdata/go/`. Any change after M4 needs Franco's approval.

- Every file starts with `// Code generated by nxtgo. DO NOT EDIT.` and a blank line, uses two-space indentation, semicolons after fields, `\n` line endings and one blank line between declarations.
- Imports come first, as `import type { A, B } from "<relative path>";`, with relative paths and no extension, sorted by path.
- Then the route exports, in this order: `Params`, then per method in the order `GET`, `HEAD`, `POST`, `PUT`, `PATCH`, `DELETE`, `OPTIONS`: `<METHOD>Query`, `<METHOD>Body`, `<METHOD>Response`.
- Then every route-local named type the exports reach, sorted by name.
- A named Go type keeps its name and the export is an alias: `export type POSTBody = CreateNoteRequest;`. An anonymous struct or a map literal becomes the export itself: `export interface POSTBody { ... }`.
- Go structs become `export interface`; everything else (unions, aliases) becomes `export type`. Generic structs keep their type parameters: `export interface Page<T>`.
- Struct fields keep the order `encoding/json` writes them, embedded fields flattened in place. Map literal keys are sorted, as `encoding/json` sorts them.
- A slice from a variable or a call is `T[] | null`; a non-nil composite literal (`[]T{}`) is `T[]`.
- Constants of a string type become a union of their values, sorted.
- `Params` comes from the folder name, even when the handler does not read it: `[id]` is `id: string`, `[...slug]` is `slug: string[]`, `[[...slug]]` is `slug?: string[]`. `(group)` and `_private` folders do not appear in the output path.
- Query keys read with `r.URL.Query().Get` or `r.FormValue` become optional `string` fields of `<METHOD>Query`.
- A status that writes no body produces no type. When only one status has a body, the export is `<METHOD>Response`. When several do, each gets `<METHOD>Response<status>` and `<METHOD>Response` is the union, sorted by status.
- `http.Error` and `text/plain` bodies are `string`; binary bodies are `Blob`; redirects produce no type.
- A route with nothing to type produces no file.
- Warnings in goldens (`expected/warnings.txt`) are two lines each: `<file> <METHOD>: <reason>`, then the fix indented by two spaces. The CLI adds its own prefix and colors on top.

## 7. Zod schemas (optional)

- Generate from the `validate` tags of go-playground/validator: `required`, `min`, `max`, `len`, `email`, `url`, `uuid`, `oneof`, `gte`, `lte`.
- Detect the Zod version in `package.json`; default to Zod 4 with `import { z } from "zod"`.
- A `route.zod.ts` file next to `route.ts`, covering body, params, and query. An unsupported tag produces a comment and a warning, never an incorrect schema.

## 8. Struct scope

- **Default:** everything reachable from the handlers, transitively (fields, nested types, generics).
- **`--all`:** all exported structs from the packages the routes import. It must show a warning: it may include database models and internal types that no route serializes, and expose to the frontend fields that should never reach it.

## 9. Output and operation

- Deterministic output: same input code, same output bytes, with stable ordering and our own formatting (no dependency on Prettier).
- Do not rewrite files that did not change. `--check` writes nothing and returns a non-zero exit code if there are differences.
- `--watch` with fsnotify and a short debounce.
- Performance target to measure in M2: under 1 second for about 30 routes.
- Platforms: Linux, macOS, and Windows.
