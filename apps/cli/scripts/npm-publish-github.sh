#!/usr/bin/env bash
# Usage: scripts/npm-publish-github.sh <version>
# Publishes the nxtgo wrapper as @<owner>/nxtgo to GitHub Packages so it shows under the repository.
set -euo pipefail

if [ "$#" -lt 1 ]; then
  echo "usage: $0 <version>" >&2
  exit 2
fi

version="${1#v}"
owner="${GITHUB_REPOSITORY_OWNER:-francogalfre}"
root="$(cd "$(dirname "$0")/.." && pwd)"
staging="$(mktemp -d)"
trap 'rm -rf "$staging"' EXIT

cp -r "$root/npm/nxtgo/." "$staging/"
VERSION="$version" OWNER="$owner" node -e '
  const fs = require("node:fs");
  const file = process.argv[1];
  const manifest = JSON.parse(fs.readFileSync(file, "utf8"));
  manifest.name = `@${process.env.OWNER}/nxtgo`;
  manifest.version = process.env.VERSION;
  fs.writeFileSync(file, JSON.stringify(manifest, null, 2) + "\n");
' "$staging/package.json"

# npm expands ${GITHUB_TOKEN} from the environment, so the token is not written to disk.
printf '//npm.pkg.github.com/:_authToken=${GITHUB_TOKEN}\n' > "$staging/.npmrc"

(cd "$staging" && npm publish --registry https://npm.pkg.github.com)
