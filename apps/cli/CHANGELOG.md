# Changelog

Version 0.x until `route.go` stops being experimental in Next.js. Changing the names of generated types is a breaking change.

## [0.2.3](https://github.com/francogalfre/nxtgo/compare/v0.2.2...v0.2.3) (2026-12-14)


### Bug Fixes

* **analyzer:** make writes nxtgo cannot read unknown ([0f00fe8](https://github.com/francogalfre/nxtgo/commit/0f00fe869dcbf4b0585319c8e566358934c1e96f))
* **analyzer:** name the route in shared helper warnings ([e2a73e9](https://github.com/francogalfre/nxtgo/commit/e2a73e9c57e29ede163aff3ea1a257da30ff4c30))
* **analyzer:** type a raw request body as unknown ([ddf0184](https://github.com/francogalfre/nxtgo/commit/ddf018455a80aeb67147043432e11865133f394c))
* **analyzer:** type form fields read as lists ([d0b2d81](https://github.com/francogalfre/nxtgo/commit/d0b2d81a7b609be341acbd0b6c57477498f64f9b))
* **analyzer:** warn when a response value changes after it is built ([#41](https://github.com/francogalfre/nxtgo/issues/41)) ([574437f](https://github.com/francogalfre/nxtgo/commit/574437f024fd2ecb4ff5d0fa7b1495e98971ea9f))
* **client:** repeat array keys and avoid empty object types ([d139790](https://github.com/francogalfre/nxtgo/commit/d139790dd1c276d52b8990f8b65954a7bebdb3ce))
* **commands:** announce the new routes folder in watch mode ([1550a26](https://github.com/francogalfre/nxtgo/commit/1550a26a82bc7f0ed8030aac9c487c4f79379fa4))
* **commands:** clearer hint and relative path for skipped routes ([#40](https://github.com/francogalfre/nxtgo/issues/40)) ([770aecf](https://github.com/francogalfre/nxtgo/commit/770aecfd4fe3ff55a3034c955d2c573a62fd4827))
* **commands:** count excluded routes as found ([be25594](https://github.com/francogalfre/nxtgo/commit/be255940c1d625778f103a8159989298a6b503ce))
* **commands:** prelaunch cli fixes ([e96595b](https://github.com/francogalfre/nxtgo/commit/e96595ba0b85c1a7b3c3cbb7a9b3164c31636527))
* **commands:** read the package.json key again while watching ([52530b4](https://github.com/francogalfre/nxtgo/commit/52530b4132b63709d6f914bc18ce152e08b12da2))
* **commands:** save the folders used along with saved flags ([9403113](https://github.com/francogalfre/nxtgo/commit/940311358b05f71064aa828a92a83e2664b3c432))
* **commands:** show project relative paths through a symlink ([6f89998](https://github.com/francogalfre/nxtgo/commit/6f89998cba706285c666761983b304abac05114c))
* **configuration:** keep and warn about unknown nxtgo key fields ([8c5541a](https://github.com/francogalfre/nxtgo/commit/8c5541a85d23bf3e7530486e61b2aa2725d7238c))
* **configuration:** treat empty saved values as the default ([2444019](https://github.com/francogalfre/nxtgo/commit/2444019a32d14b62dcfa21a184428a3ef1a06047))
* **generators:** match validator in zod, print precision warning once ([655775d](https://github.com/francogalfre/nxtgo/commit/655775d2776001c81ec9573ba946b8d69fcc1811))
* **loader:** say go.work is not supported for skipped routes ([104f350](https://github.com/francogalfre/nxtgo/commit/104f3509442557e62b6eb26a2e0478d3c51ad805))
* **loader:** say to install go when it is not on the path ([ef2053b](https://github.com/francogalfre/nxtgo/commit/ef2053b39d23b5864a2730f4bcc716347409eb24))
* **npm:** forward signals from the wrapper to the binary ([7af1491](https://github.com/francogalfre/nxtgo/commit/7af14912a72bc19e9468ee615bffefaa56943324))
* **watcher:** make watch mode reliable ([4ca990b](https://github.com/francogalfre/nxtgo/commit/4ca990bf4e4e7e57e0da7f4e0eef4a7f441eaf19))
* **wizard:** default to src/types/go for src/app routes ([4e5c6b6](https://github.com/francogalfre/nxtgo/commit/4e5c6b6ab8eb8e392e782e7ef513bb528401d8d0))
* **wizard:** typing replaces the default answer ([a46271d](https://github.com/francogalfre/nxtgo/commit/a46271dba51e92ea5ffba4bf0fbc7954b4522708))
* **writer:** ignore line ending differences in check ([004fad7](https://github.com/francogalfre/nxtgo/commit/004fad7c1fd1f4240f833cc4c7bd303730b81c53))
* **writer:** keep other packages out of the stale file cleanup ([53be76b](https://github.com/francogalfre/nxtgo/commit/53be76b0439f3dcea0e084502bf83dc0259b8c00))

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
