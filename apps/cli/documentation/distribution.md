# Distribution

The main install is `npx nxtgo`, because the target audience already lives in npm, and the Go binary ships inside the package. It is also published for people who prefer the Go toolchain.

| Channel | Command | For whom |
| --- | --- | --- |
| npm (primary) | `npx nxtgo` or `npm i -D nxtgo` | Next.js devs, who already use npm |
| Go tool | `go get -tool github.com/francogalfre/nxtgo/cmd/nxtgo` and then `go tool nxtgo` | Those who want to pin the version in their `go.mod` |
| Direct install | `go install github.com/francogalfre/nxtgo/cmd/nxtgo@latest` | Those who already use Go daily |

## npm package with per-platform binaries

Same pattern as esbuild and Turborepo: a lightweight `nxtgo` package in JavaScript declares one package per platform as `optionalDependencies` (for example `nxtgo-darwin-arm64`, `nxtgo-linux-x64`, `nxtgo-win32-x64`), each containing the compiled binary. npm installs only the one that matches the system, and the wrapper runs it. Releases are built with GoReleaser from GitHub Actions when a tag is created.

Minimum platforms: macOS arm64 and x64, Linux x64 and arm64, Windows x64.

## The name

- **`nxtgo` on npm:** free as of 2026-12-08 (checked against the registry). Other names evaluated were taken: `nextgo` and `gonext` are empty placeholder packages someone reserved, and the `@nextgo` scope is also taken.
- **Domain:** `nxtgo.dev` was available at about 13 USD as of 2026-12-08.
- **GitHub:** the repo exists at github.com/francogalfre/nxtgo.

**Pending, needs Franco:** publish a minimal `0.0.1` on npm to reserve the name. A name that is free today may not be free tomorrow. This requires Franco to log in to npm; the agent never publishes without confirmation.

## Versioning

- Version `0.x` until `route.go` stops being experimental in Next.js.
- Strict semver for the output format: changing the names of generated types is a breaking change.
- A `CHANGELOG.md` generated from the conventional commits.

## Repository layout

```
npm/
├── nxtgo/                  # wrapper: package.json, bin/nxtgo.js, README.md (copied from the root at publish time)
└── platforms/
    └── nxtgo-<os>-<arch>/  # package.json with os and cpu; bin/ is filled at publish time and ignored by git
```

`bin/nxtgo.js` resolves `nxtgo-<platform>-<arch>/bin/nxtgo[.exe]`, runs it with inherited stdio, and forwards the exit code and signals. Without a matching package it prints the package name and the `go install` fallback. Package versions in the repository are `0.0.0`; `scripts/npm-publish.sh <version> <dist> [--dry-run]` sets them.

## Release steps

Run by Franco, never by the agent:

1. Reserve the name: `npm login`, then publish `0.0.1` of `nxtgo` (see The name).
2. Publish `0.1.0` once from your machine: `scripts/npm-publish.sh v0.1.0 <dist>`. The script skips any version already on the registry.
3. Link each of the six packages to the release workflow for trusted publishing: `npm trust github <package> --file release.yml --repository francogalfre/nxtgo --allow-publish --yes`.
4. Merge to `main` with `CHANGELOG.md` up to date.
5. Tag `v0.1.0` and push the tag (`git tag v0.1.0`, then `git push origin v0.1.0`). The release workflow builds, creates the GitHub release and publishes to npm through trusted publishing (OIDC, no token).
