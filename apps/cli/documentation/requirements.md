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
| `r.URL.Query().Get("q")`, in any method | Optional query param of type `string` |
| `http.Error`, `http.NotFound` | `string` error body for that status |
| `io.ReadAll(r.Body)` never decoded, outside `GET` and `HEAD` | `body: unknown` with a warning |
| `r.FormValue`, `r.Form` in `GET`, `HEAD`, `DELETE`, `OPTIONS` | Optional query param of type `string` |
| `r.FormValue`, `r.PostFormValue`, `r.Form`, `r.PostForm`, `r.MultipartForm.Value` in `POST`, `PUT`, `PATCH` | Optional form field of type `string`; an index such as `r.PostForm["tag"]` is `string \| string[]` |
| `r.FormFile`, `r.MultipartForm.File` in `POST`, `PUT`, `PATCH` | Optional form field of type `Blob`; `r.MultipartForm.File["files"]` is `Blob \| Blob[]`; the route needs multipart |
| `r.ParseMultipartForm` in `POST`, `PUT`, `PATCH` | The route needs multipart. With no named field, the form is `Record<string, string \| Blob>` |
| `w.Write(bytes)` with `text/plain` or binary attachments | Non-JSON response: `string` or `Blob`, never an invented type |

Parsing a form is not an unknown body: it raises no warning, and neither does limiting that body with `http.MaxBytesReader` or `io.LimitReader`. A form field whose name is not constant raises one.

If the value cannot be resolved to a concrete type (for example an `any` with no visible literal), the result is `unknown` with a warning that gives the file, method, and reason.

A `map[string]any` literal keeps its typed keys only while it is read: passed to the response, kept in variables, or given to helpers nxtgo follows that only read it. Any element write, `delete`, or hand-off to code nxtgo cannot follow makes it `unknown` with a warning. A slice or map literal whose variable is passed by address to code that may overwrite it is `T[] | null`.

A response body written twice on the same path (two `Encode` calls, a missing `return` after `http.Error`, an `Encode` in a loop) is `unknown` with a warning when either write is JSON. An `if` that checks the result of a write is its failure path and does not count.

A helper or closure that writes and returns early counts for its caller when the caller reads no result, since the caller cannot know it must stop.

A call that nxtgo cannot follow and that receives the response writer may write anything: the current status, the statuses already written on the path, any constant status passed to it and every later write on the path are `unknown` with a warning. A deferred or concurrent call that uses the writer makes every status `unknown`. Printing and logging calls (`log`, `slog`, `fmt.Sprint`) do not count.

A warning that points outside the route folder names the route that reached it.

## 4. JSON to TypeScript semantics

This table defines the contract; every row must have its case in the test corpus.

| In Go | In TypeScript | Note |
| --- | --- | --- |
| `string`, `bool` | `string`, `boolean` | |
| `int`, `int32`, `float64` | `number` | |
| `int64`, `uint64` | `number` with a warning | Without the `,string` tag it can lose precision above 2^53. With `,string` it is `string`. The warning of a struct field is printed once, however many routes reach it |
| `[]T` | `T[] \| null` | A nil slice serializes as `null` |
| `[N]T` | `T[]` | Fixed-length arrays are never `null` |
| `[]byte` | `string \| null` | Base64. A nil slice serializes as `null` |
| `*T` | `T \| null` | Required if it has no `omitempty` |
| Field with `omitempty` or `omitzero` (Go 1.24) | Optional property `x?:` | A pointer with `omitempty` is `x?: T` |
| Field with `json:"-"` or unexported | Omitted | |
| `map[string]T` | `Record<string, T> \| null` | A nil map serializes as `null` |
| `time.Time` | `string` | RFC 3339 |
| `time.Duration` | `number` | Nanoseconds |
| `netip.Addr` | `string` | |
| `*big.Int` | `number \| null` with a warning | It can lose precision above 2^53. A `big.Int` by value has no `MarshalJSON`, so it is `unknown` with a warning |
| `json.RawMessage`, `any` | `unknown` | |
| Embedded struct without a tag | Fields flattened into the parent | Handle name collisions |
| `type Status string` with constants | Literal union of the constants. `""` joins it when a serialized use can hold the zero value: any use except a field with `omitempty` or `omitzero` that holds the type directly | `"" \| "draft" \| "sent"` |
| Generics `Page[T]` | `Page<T>` | |
| Interface other than `any`, anonymous struct embedding a type with a marshaler | `unknown` with a warning | The JSON depends on the value inside, or on the promoted marshaler |
| Map key that is not a string or integer kind and has no `MarshalText` on the key type itself | `unknown` with a warning | `encoding/json` refuses such a map |
| Types with their own `MarshalJSON` or `MarshalText` | Known-types table or `unknown` with a warning | Known: `uuid.UUID` and `decimal.Decimal` to `string`; `pgtype.UUID`, `uuid.NullUUID` and `decimal.NullDecimal` to `string \| null` (they marshal `null` when not valid). `sql.Null*` have no `MarshalJSON`, so they are plain structs: `{ String: string; Valid: boolean }` |

## 5. Naming and collisions

- Unexported types that appear in a response are also generated, with the first letter capitalized in TypeScript.
- Types with the same name and the same definition are merged into one.
- Different types with the same name are each prefixed in PascalCase, deterministically: with the route path for a type declared in a route folder (`ApiItemsResponse`), with the package name otherwise. A number is added if the name is still taken.
- The same prefix applies to a type named like a TypeScript global or a name the client uses: `Routes`, `Route`, `ResponseOf`, `Args`, `RequiredKey`, `OptionalKey`, `Rest`, `Sent`, `ResponseKind`, `ApiError`, `URL`, `URLSearchParams`, `FormData`, `Blob`, `Request`, `Response`, `RequestInit`, `Headers`, `Error`, `Record`, `Promise`, `Array`, `Partial`, `Required`, `Readonly`, `Pick`, `Omit`, `Exclude`, `Extract`, `Date`, `Map`, `Set`, `Object`, `String`, `Number`, `Boolean`.
- Function-local types with the same name in one package are numbered in the order the generator meets them (routes in order, methods as `GET`, `HEAD`, `POST`, ...): `response`, `response2`, `response3`. A local type also avoids the name of any package-level type.

## 6. Output format

Fixed by the golden files in `testdata/go/`. Any change needs Franco's approval.

The output folder holds `api.ts`, always, and `api.zod.ts` when Zod is on and some request carries something.

- Every file starts with `// Code generated by nxtgo. DO NOT EDIT.` and a blank line, uses two-space indentation, semicolons after fields, `\n` line endings and one blank line between declarations.
- `api.ts` has three parts: every named type reachable from any route, sorted by name, whatever package it comes from; the `Routes` interface; the client.
- Go structs become `export interface`; everything else (unions, aliases) becomes `export type`. Generic structs keep their type parameters: `export interface Page<T>`.
- Struct fields keep the order `encoding/json` writes them, embedded fields flattened in place. Map literal keys are sorted, as `encoding/json` sorts them.
- A slice from a variable or a call is `T[] | null`; a non-nil composite literal (`[]T{}`) is `T[]`.
- Constants of a string type become a union of their values, sorted.

### Routes

One line per route and method, sorted by path, then method (`GET`, `HEAD`, `POST`, `PUT`, `PATCH`, `DELETE`, `OPTIONS`).

```ts
export interface Routes {
  "GET /users/[id]": { params: { id: string }; response: User; errors: { 404: ErrorBody } };
  "POST /upload": { form: { file?: Blob; name?: string }; response: string };
}
```

- The key is `"<METHOD> <path>"`. `(group)` folders are dropped, the root is `/`, dynamic segments keep their brackets.
- Members, in order: `params`, `query`, `body`, `form`, `response`, `errors`. Only `response` is always there. Types are written inline; there are no per-method aliases.
- `params` comes from the folder name, even when the handler does not read it: `[id]` is `id: string`, `[...slug]` is `slug: string[]`, `[[...slug]]` is `slug?: string[]`.
- `response` is the union of the 2xx bodies, or `void` when none has a body. It adds `| undefined` when some 2xx responses have a body and others do not. `HEAD` is always `void`.
- `errors` maps each other status to its body. A status that answers with text, as `http.Error` does, is `string`; a binary body is left out.
- `text/plain` bodies are `string`; binary bodies are `Blob`; redirects have no body.
- A `w.Write` with no known Content-Type is `unknown` with a warning. The client reads it as JSON when it parses, else as text.
- Warnings in goldens (`expected/warnings.txt`) are two lines each: `<file> <METHOD>: <reason>`, then the fix indented by two spaces. The CLI adds its own prefix and colors on top.

### Client

Plain `fetch`, no dependencies, passes `tsc --strict` with the `dom` and `es2022` libs.

- Exports: `Route`, `ResponseOf<R>`, `Args<R>`, `ApiError`, `createClient(options?)` and `api`, which is `createClient()`.
- `createClient` takes `RequestInit` plus `baseUrl`. The default `baseUrl` is empty.
- `api(route, args?)` resolves to `ResponseOf<R>`. `args` holds the route's `params`, `query`, `body`, `form`, plus `init: RequestInit`. `args` is required when the route has `body`, `form`, or a required param.
- Params are URL encoded; each catch-all segment is encoded and joined with `/`; an absent optional catch-all drops the segment.
- `body` is sent as JSON. `form` is sent as `URLSearchParams`, or as `FormData` when the route needs multipart or a value is a `Blob`.
- A JSON route is parsed as JSON even if the handler set no `Content-Type`. A table in the file lists the routes that answer with text, a blob or nothing. A 204 is `undefined`.
- A status that is not 2xx throws `ApiError` with `status` and `body`. The generated `errorKinds` table gives the kind of each error status: `"text"` stays a string even when it looks like JSON (`http.Error` writes `"123"` as text), `"json"` is parsed. A status that answers with both text and JSON has no entry, and so does a status the table does not know; both are parsed as JSON when possible, else text.

## 7. Zod schemas (optional)

Written when the `zod` answer is on (`--zod`, or the wizard), into one `api.zod.ts`. It covers params, query, body, form, and the types they reach. With nothing to cover there is no file. Responses are never validated.

### Versions

The Zod major version is read from `dependencies` or `devDependencies` of `package.json`. A range starting with `3` (`^3.23.8`, `~3.22.0`) writes Zod 3; anything else, including no dependency, writes Zod 4. Both import `{ z } from "zod"`. The only difference is where Zod 4 moved the string formats:

| Check | Zod 4 | Zod 3 |
| --- | --- | --- |
| `email` | `z.email()` | `z.string().email()` |
| `url` | `z.url()` | `z.string().url()` |
| `uuid` | `z.uuid()` | `z.string().uuid()` |

### Layout

- Named types a request reaches are exported consts named `<Type>Schema`, defined before they are used. There is no `export type`: `api.ts` has the types.
- Anything that is not a plain named type gets a schema named by method, path and part: `GetSearchQuerySchema`, `GetUsersIdParamsSchema`, `PostLoginFormSchema`. A body that is a named type has no second name.
- Names follow `api.ts`: a collision gets the same prefix in both.

### Mapping

The schema mirrors section 4 exactly.

| In the model | Zod |
| --- | --- |
| `string`, `number` (every Go number, `int64` included), `boolean` | `z.string()`, `z.number()`, `z.boolean()` |
| `unknown` | `z.unknown()` |
| `T[]` | `z.array(T)` |
| `Record<string, T>` | `z.record(z.string(), T)` |
| Anonymous object | `z.object({ ... })`, which strips unknown keys as the JSON decoder ignores them |
| `T \| null` | `T.nullable()` |
| Optional property | `.optional()` |
| Union of string literals | `z.enum(["a", "b"])` |
| Other union | `z.union([A, B])` |
| Named type | its `<Type>Schema` const |
| Generic type `Page<T>` | a function: `export const PageSchema = <T extends z.ZodTypeAny>(TSchema: T) => z.object({...})`, used as `PageSchema(TaskSchema)` |
| Recursive type | `z.lazy(() => NodeSchema)` at the recursive reference, and the const is annotated `: z.ZodType<Node>` with `Node` imported from `./api` |
| Recursive generic type | `z.unknown()` where it is used, and a warning: a function cannot be annotated with its own type |
| Params | `[id]` is `z.string()`, `[...slug]` is `z.array(z.string())`, `[[...slug]]` adds `.optional()` |
| Query | every key is `z.string().optional()`, or `z.union([z.string(), z.array(z.string())]).optional()` when read as a list |
| Form | every field is optional: `z.string()`, or `z.instanceof(Blob)` for a file; a field read as a list is a union with its array |

### Validate tags

Read from the `validate` tag of go-playground/validator, only on struct fields. The tag changes the schema of the field; the JSON contract stays the base.

| Tag | String | Number | Slice |
| --- | --- | --- | --- |
| `min=n`, `gte=n` | `.min(n)` (length) | `.min(n)` (value) | `.min(n)` (items) |
| `max=n`, `lte=n` | `.max(n)` | `.max(n)` | `.max(n)` |
| `len=n` | `.length(n)` | `.min(n).max(n)` | `.length(n)` |
| `email`, `url`, `uuid` | see Versions | not supported | not supported |
| `oneof=a b c` | `z.enum(["a", "b", "c"])`; `'two words'` in single quotes | `z.union([z.literal(1), z.literal(2)])` | not supported |
| `required` | `.min(1)` unless a check already needs one character | `.refine((value) => value !== 0)` unless `min` or `gte` is above zero | drops `.nullable()` |
| `omitempty` | property is `.optional()`, and on a non-pointer the empty string or 0 passes the other checks | same | property is `.optional()` |

- `required` also drops `.optional()` and `.nullable()`: the value must be present and not null. On a boolean it is `.refine((value) => value)`, as validator wants `true`. On a struct it adds nothing.
- `required` together with `omitempty` is `omitempty`.
- Behind a pointer (and for `[]byte`) only nil is empty for validator: `required` accepts `false`, `0` and `""`, and `omitempty` does not skip them, so the other checks apply.
- A named string, number or boolean type supports `required` and `oneof`: `required` refines its schema (`""` fails even when the union has it) and `oneof` replaces it with the listed values. Other checks on it are unsupported.
- Null follows validator, which fails a nil value: a nil pointer fails every tag except `omitempty`, so any check on a nullable non-slice drops `.nullable()`; a nil slice has length zero, so only `required`, `min=n` or `len=n` with `n` at least 1 drop it (`min=0` and `max=n` keep it). A nil map fails only `required`, the one tag supported on it.
- A warning about a tag points at the Go field (`file.go:line`); the schema file is used only when no position exists.
- Anything else (`dive`, `eqfield`, `required_if`, `a|b` alternatives, a bad parameter, a tag on a type it cannot check) leaves the base schema, puts `// nxtgo: unsupported validate tag "x"` on the line above the property, and adds a warning. `dive` and every tag after it are unsupported, because they check the elements.
- A schema is never stricter or looser than the JSON contract plus the supported tags. Known approximations: `email`, `url` and `uuid` use Zod's own formats, not validator's regular expressions; `min` and `max` on strings count UTF-16 units in Zod and runes in Go; `[]byte` is a base64 string, so its length checks count characters.

## 8. Struct scope

- **Default:** everything reachable from the handlers, transitively (fields, nested types, generics).
- **`--all`:** all exported structs from the packages the routes import. It must show a warning: it may include database models and internal types that no route serializes, and expose to the frontend fields that should never reach it.

## 9. Output and operation

- Deterministic output: same input code, same output bytes, with stable ordering and our own formatting (no dependency on Prettier).
- Do not rewrite files that did not change. `--check` writes nothing and returns a non-zero exit code if there are differences.
- `--watch` with fsnotify and a 150 ms debounce. It watches the routes folder, the module packages the routes import, `go.mod` and `package.json`, and keeps running after a Go type error.
- A file that does not start with the nxtgo header is never overwritten: the run fails.
- Generated files (first line is the nxtgo header) that the run no longer produces are deleted, with the empty folders they leave; `--check` reports them as `stale`.
- Performance target to measure in M2: under 1 second for about 30 routes.
- Platforms: Linux, macOS, and Windows.
