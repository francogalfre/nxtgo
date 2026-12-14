# Testing

The quality metric is not the percentage of handlers covered; it is that **there is never an incorrect type without a warning**. An `unknown` with a warning is an acceptable result; an invented type that compiles and lies is not.

## Handler corpus

Before writing the analyzer, build a corpus in `testdata/go/` with about 12 real handler-writing styles, each with its expected `.ts` (golden file). It must include at least:

1. Direct decode with `json.NewDecoder(r.Body).Decode(&x)` and response with `json.NewEncoder(w).Encode(v)`.
2. Body read with `io.ReadAll` and `json.Unmarshal`, and response with `json.Marshal` + `w.Write`.
3. Own helpers `writeJSON(w, status, v any)` and `readJSON`, one and two levels deep.
4. Generic helpers `ReadJSON[T]` and `WriteJSON[T]`.
5. Responses built from a `map[string]any{...}` literal with mixed values.
6. Structs defined inside `route.go`, in sibling files, and in `internal/models`.
7. A route inside an `[id]` folder and another inside a `(group)` folder, using `r.PathValue` and `ParamValues`.
8. Several responses per status (200, 201, 400) with different shapes.
9. Non-JSON responses: `text/plain`, binaries, redirects.
10. An anonymous struct as the decode target.
11. Types with a custom `MarshalJSON`, `time.Time`, `uuid.UUID`, and `sql.NullString`.
12. A deliberately unresolvable case, which must produce `unknown` and a warning.

### Layout

All test fixtures live under `testdata/`, split by technology:

```
testdata/
├── go/      # handler corpus, one Go module per case, with expected/ goldens
└── next/    # real Next.js 16.5 app with route.go, used for end-to-end checks
```

Each case is a self-contained mini project in `testdata/go/<case>/`, with one-word names: `direct`, `unmarshal`, `helpers`, `generics`, `maps`, `locations`, `dynamic`, `statuses`, `nonjson`, `anonymous`, `marshalers`, `unresolvable` and `deletes`, in the order of the list above. `deletes` is a DELETE that only calls `w.WriteHeader(http.StatusNoContent)` and must stay `response: void`.

Eight cases cover the single-file output and failures:

- `client`: every shape the typed client handles. `usage.ts` holds calls that must compile and calls marked `@ts-expect-error` that must not. `runtime.mjs` runs the generated client in Node with a stubbed `fetch`.
- `forms`: form fields and file uploads, and `FormValue` staying a query param in `GET`.
- `broken`: a route that fails to load is skipped with a warning while the good route still generates.
- `variables`: a handler declared as a variable gets a warning with a fix instead of a silent skip.
- `failures`: error statuses that return text (`http.Error`) are listed in `errors` and the client reads their bodies as text.
- `mutated`: response values changed after they are built (a map written after its literal, a slice reset by pointer, a second `Encode`) are never typed from the literal.
- `opaque`: writes nxtgo cannot read or that happen twice through a helper are `unknown`, `http.NotFound` is typed, a raw body is `unknown`, and a shared helper warning names its route.
- `private`: same-named unexported types in two routes get qualified names that drop route segments repeating the type name.

```
testdata/go/<case>/
├── go.mod                 # module example.com/<case>, go 1.24
├── app/...                # route.go files, siblings, [id] and (group) folders
├── internal/...           # shared packages, when the case needs them
└── expected/              # the exact files nxtgo must write (types/go/)
    ├── api.ts
    ├── api.zod.ts         # only when the case turns Zod on
    └── warnings.txt       # only when the case expects warnings
```

The Go tooling ignores `testdata/`, so cases never enter the build or the linter. Every case except `dynamic` and `client` passes `go vet` on its own; those two do too once a `ParamValues` stub is added, as Next does. The expected `.ts` files pass `tsc --noEmit --strict`. `marshalers` depends on `github.com/google/uuid`, pinned in its own `go.sum`.

The corpus is completed with handlers taken from real Go repos (for example the mailpit and multica handlers already reviewed), so we do not test only code written to fit the analyzer.

## Test types

| Type | What it verifies |
| --- | --- |
| Golden files | The exact output of each corpus case; changing an expected `.ts` requires justifying it in the pull request |
| JSON semantics | Each row of the requirements table has a case that checks against what `encoding/json` actually produces |
| Determinism | Running twice gives the same bytes, on Linux, macOS, and Windows |
| TS compilation | The generated `.ts` files pass `tsc --noEmit` with `strict` enabled |
| Warnings | Each unsupported pattern produces a warning with file, method, and reason |
| End-to-end example | `testdata/next/` is a real Next 16.5 app with `route.go`; in CI, nxtgo runs and the frontend is compiled |

The JSON semantics test is the most important one: for each row, a Go test serializes a real value with `encoding/json` and checks that the resulting JSON matches the TypeScript type nxtgo generated. That turns the table from an opinion into a verified contract.

## Conventions

- Standard `testing` package, table-driven, `t.Run` per case, `t.Helper()` in helpers, `t.Parallel()` where safe.
- Golden files live next to the case in `testdata/go/`. Update them with `go test ./... -update`, then review the diff by hand.
- No network. No module mocking: pass a fake through the real interface.
- Tests must pass on Linux, macOS, and Windows. Never hardcode path separators.

## Quality criteria

- Zero incorrect types without a warning across the whole corpus.
- Every unsupported case emits `unknown` plus an actionable warning.
- Tests run in CI on every push, on all three platforms.
