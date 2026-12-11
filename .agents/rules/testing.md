---
description: Test rules and the handler corpus
paths:
  - "**/*_test.go"
  - "apps/cli/testdata/**"
---

# Testing

Full rules: `apps/cli/documentation/testing.md`.

- Standard `testing` only: table-driven, `t.Run` per case, `t.Helper()` in helpers.
- Golden files live in `apps/cli/testdata/go/`. Changing an expected `.ts` needs a justification in the pull request.
- Every row of the JSON semantics table has a case checked against real `encoding/json` output.
- Every unsupported pattern has a test that asserts `unknown` plus a warning with file, method and reason.
- No network, no module mocking, no hardcoded path separators.
