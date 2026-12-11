#!/usr/bin/env bash
# Usage: scripts/npm-publish.sh <version> <goreleaser-dist-dir> [--dry-run]
set -euo pipefail

if [ "$#" -lt 2 ]; then
  echo "usage: $0 <version> <dist-dir> [--dry-run]" >&2
  exit 2
fi

version="${1#v}"
dist="$2"
dry_run=()
if [ "${3:-}" = "--dry-run" ]; then
  dry_run=(--dry-run)
fi

provenance=()
if [ "${GITHUB_ACTIONS:-}" = "true" ]; then
  provenance=(--provenance)
fi

root="$(cd "$(dirname "$0")/.." && pwd)"
repo_root="$(cd "$(dirname "$0")/../../.." && pwd)"

# platform package, goreleaser dist folder prefix, binary name
targets=(
  "nxtgo-darwin-arm64 nxtgo_darwin_arm64 nxtgo"
  "nxtgo-darwin-x64 nxtgo_darwin_amd64 nxtgo"
  "nxtgo-linux-x64 nxtgo_linux_amd64 nxtgo"
  "nxtgo-linux-arm64 nxtgo_linux_arm64 nxtgo"
  "nxtgo-win32-x64 nxtgo_windows_amd64 nxtgo.exe"
)

set_version() {
  VERSION="$version" node -e '
    const fs = require("node:fs");
    const file = process.argv[1];
    const manifest = JSON.parse(fs.readFileSync(file, "utf8"));
    manifest.version = process.env.VERSION;
    for (const name of Object.keys(manifest.optionalDependencies || {})) {
      manifest.optionalDependencies[name] = process.env.VERSION;
    }
    fs.writeFileSync(file, JSON.stringify(manifest, null, 2) + "\n");
  ' "$1"
}

for target in "${targets[@]}"; do
  read -r package folder binary <<<"$target"
  directory="$root/npm/platforms/$package"
  source="$(find "$dist" -path "*/${folder}*/${binary}" -type f | head -n 1)"
  if [ -z "$source" ]; then
    echo "no $binary found for $package under $dist" >&2
    exit 1
  fi
  mkdir -p "$directory/bin"
  cp "$source" "$directory/bin/$binary"
  chmod +x "$directory/bin/$binary"
  set_version "$directory/package.json"
done

set_version "$root/npm/nxtgo/package.json"
cp "$repo_root/README.md" "$root/npm/nxtgo/README.md"

publish_package() {
  local directory="$1" name
  name="$(node -p "require('$directory/package.json').name")"
  if npm view "$name@$version" version >/dev/null 2>&1; then
    echo "skip $name@$version, already published"
    return
  fi
  (cd "$directory" && npm publish --access public "${provenance[@]}" "${dry_run[@]}")
}

for target in "${targets[@]}"; do
  read -r package _ _ <<<"$target"
  publish_package "$root/npm/platforms/$package"
done

publish_package "$root/npm/nxtgo"
