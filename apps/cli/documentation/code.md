# Code rules

These rules apply to every line of Go and config in this repo. The linter enforces some of them; review enforces the rest. Lint passing is the floor, not the ceiling.

The goal: a stranger can read the whole CLI in an afternoon. Long explicit names, small functions with one job, no cleverness.

## Language

- Code, identifiers, comments, docs, CLI messages, errors, and commit messages are in English.
- Never use the em dash character, anywhere. Use a comma, a colon, parentheses, or two sentences.

## Files and folders

- **Each package is split into subfolders by concern**, like the folders of a TypeScript project. The parent folder holds what the whole package shares (types, constants, small pure helpers) and imports none of its subfolders.
- **Each subfolder is a package named after what it does**: one lowercase word, such as `segments`, `gofiles`, `imports`. Never `helpers`, `utils`, `common`, `controllers` or `misc`. A subfolder imports the parent for the shared pieces.
- **Orchestration lives in its own subfolder** (`discovery/routes`, `loader/program`) and calls the other subfolders. Callers import that subfolder.
- Go forbids import cycles, so a subfolder never imports its parent's subfolders back: it never imports a sibling that imports it.
- Split a package once it has more than about four source files or mixes concerns.
- **Files are lowercase, named after what they do**: `decode.go`, `known.go`. Use an underscore only where Go demands it (`_test.go`).
- **300 lines per file, maximum. Aim for under 150.** When a file grows, split it into more files or a subfolder.
- **One concept per file.** A file exports its concept and its private helpers, nothing else.
- Tests mirror the source: `decode.go` has `decode_test.go` next to it, in the same subfolder.

## Names

- Identifiers are long and explicit: `responseTypeForStatus`, not `rts`. A reader should not need the surrounding code to know what a name means.
- No abbreviations except the ones Go itself uses (`ctx`, `err`, `ok`, `r`, `w` in HTTP handlers) and well-known ones (`ID`, `URL`, `JSON`, `AST`).
- Package names are short nouns and never repeat in their identifiers: `route.Discover`, not `route.DiscoverRoutes`.
- Exported identifiers exist only when another package needs them. Default to unexported.

## Functions

- **One function does one thing.** If describing it needs "and", split it.
- **Short.** Aim for under 20 lines of body, never over 40. Past that, extract a named step.
- Orchestration functions call other functions and touch no I/O directly.
- Accept interfaces, return structs. Define the interface where it is used.
- `context.Context` is the first parameter of anything that does I/O or can be cancelled.

## Errors

- Return errors, never panic outside `main`. Wrap with `%w` and context: `fmt.Errorf("load %s: %w", dir, err)`.
- Compare with `errors.Is` and `errors.As`, never by string.
- User-facing errors say what happened, where, and how to fix it.
- Never ignore an error silently. If it is truly irrelevant, assign to `_` with a comment saying why.

## Comments

- Comments are rare. A function gets one only when its name and signature do not explain it, and then it is one short line.
- Every package keeps a one-line package comment.
- Never restate the code. Explain why, not what.
- No commented-out code. No TODO without an issue number.

## Spacing

Put a blank line between every logical step. Only these stay together: a statement with the `if err != nil` that checks it, and the few lines that form one tiny step (for example `name := entry.Name()` followed by the `if` that uses `name`). Always leave a blank line after the closing `}` of a block when more code follows, and before a block that does not use the line above. A short final `return` may stay with the statement above it. Consecutive variable declarations stay together, without blank lines between them:

```go
var found *analyze.Value
var warnings []analyze.Warning
var firstRead *ast.CallExpr
```

The `wsl_v5` linter enforces the rest.

```go
entries, err := os.ReadDir(directory)
if err != nil {
    return nil, fmt.Errorf("read route folder %s: %w", directory, err)
}

var files []string
for _, entry := range entries {
    name := entry.Name()
    if entry.IsDir() || !isCandidateGoFile(name) {
        continue
    }

    matches, matchErr := matchesBuildContext(directory, name)
    if matchErr != nil {
        return nil, matchErr
    }

    if matches {
        files = append(files, filepath.Join(directory, name))
    }
}

sort.Strings(files)
return files, nil
```

## Types

- No `any` unless the value is truly unconstrained (the generated TypeScript `unknown` mirrors it). Prefer generics or a named interface.
- Prefer small structs with named fields over positional ones.
- Enums are typed constants with a `String` method when printed.

## Dependencies

- Standard library first. A new dependency needs a one-line justification in the pull request.
- Dev tools never enter the product `go.mod`: they live in `tools/go.mod`.

## Anti-slop

- No speculative abstractions: no interface with one implementation, no option struct with one option.
- No feature flags or config for things nobody asked for.
- No dead code, no unused parameters, no "for future use".
- Delete before adding. The simplest code that passes the tests wins.

## Output rules for generated code

- Deterministic: sorted keys, stable ordering, `\n` line endings on every platform.
- Every generated file starts with `// Code generated by nxtgo. DO NOT EDIT.`
- Never depend on Prettier or any formatter at runtime.
