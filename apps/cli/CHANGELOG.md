# Changelog

Version 0.x until `route.go` stops being experimental in Next.js. Changing the names of generated types is a breaking change.

## [0.2.2](https://github.com/francogalfre/nxtgo/compare/v0.2.1...v0.2.2) (2026-12-11)


### Bug Fixes

* **commands:** save flags after a successful run and report them ([#31](https://github.com/francogalfre/nxtgo/issues/31)) ([8fc4bc9](https://github.com/francogalfre/nxtgo/commit/8fc4bc9e90a0424f4745742592a0d180ab51e997))
* **loader:** support a go command newer than the build ([#30](https://github.com/francogalfre/nxtgo/issues/30)) ([87e429e](https://github.com/francogalfre/nxtgo/commit/87e429e6a7631f784ae19edfcbde482ab494a95a))
* **semantics:** add empty string to enums only when serialized ([#32](https://github.com/francogalfre/nxtgo/issues/32)) ([534e012](https://github.com/francogalfre/nxtgo/commit/534e0124a9f6923c40e0cdc185e9bafe2b668526))

## [0.2.1](https://github.com/francogalfre/nxtgo/compare/v0.2.0...v0.2.1) (2026-12-11)


### Bug Fixes

* **npm:** copy the readme from the repository root ([#28](https://github.com/francogalfre/nxtgo/issues/28)) ([5a8d1a9](https://github.com/francogalfre/nxtgo/commit/5a8d1a906a40fcd267e718938e0f970e54ecf71b))

## [0.2.0](https://github.com/francogalfre/nxtgo/compare/v0.1.1...v0.2.0) (2026-12-11)


### Features

* **web:** redesign the landing page and add the onboarding video ([#16](https://github.com/francogalfre/nxtgo/issues/16)) ([6735380](https://github.com/francogalfre/nxtgo/commit/673538042629492e99fc3ddb79063d9ae99e7dfc))


### Bug Fixes

* **analyzer:** type untyped response writes as unknown ([#25](https://github.com/francogalfre/nxtgo/issues/25)) ([2867508](https://github.com/francogalfre/nxtgo/commit/28675087dc419240e7ff11bfd40de9286cf67d28))
* **client:** read error bodies by the kind of each status ([#20](https://github.com/francogalfre/nxtgo/issues/20)) ([5d74639](https://github.com/francogalfre/nxtgo/commit/5d74639f73b70b05a280a77649d2020e1428cc13))
* **commands:** save explicit zod and all flags to package.json ([#26](https://github.com/francogalfre/nxtgo/issues/26)) ([ef6eec0](https://github.com/francogalfre/nxtgo/commit/ef6eec035e6441fd89c9afd0b21de58ae98f9f86))
* **configuration:** run nxtgo through npx in scripts ([#22](https://github.com/francogalfre/nxtgo/issues/22)) ([3047a95](https://github.com/francogalfre/nxtgo/commit/3047a95ec23e3340604e2d9eb55c657575a728ad))
* **loader:** skip routes that fail to load ([#18](https://github.com/francogalfre/nxtgo/issues/18)) ([ac491b1](https://github.com/francogalfre/nxtgo/commit/ac491b1ecd68596ee87a5510b6004f646b5d6efa))
* **loader:** warn about handlers declared as variables ([#19](https://github.com/francogalfre/nxtgo/issues/19)) ([1022dbf](https://github.com/francogalfre/nxtgo/commit/1022dbf8bf4c2906bb8b9bb1789ad16caca279f7))
* **names:** drop route segments that repeat the type name ([#21](https://github.com/francogalfre/nxtgo/issues/21)) ([03414aa](https://github.com/francogalfre/nxtgo/commit/03414aa955e9b5600cadb4e2bd70987e8d01eb19))
* **watch:** count only changed files and prefix time ([#27](https://github.com/francogalfre/nxtgo/issues/27)) ([7746d77](https://github.com/francogalfre/nxtgo/commit/7746d773e5ab6bad999ead815fa2a0e52fe29f9c))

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
