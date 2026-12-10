#!/usr/bin/env node
"use strict";

const { spawnSync } = require("node:child_process");

const packageName = `nxtgo-${process.platform}-${process.arch}`;
const binaryName = process.platform === "win32" ? "nxtgo.exe" : "nxtgo";

function resolveBinary() {
  try {
    return require.resolve(`${packageName}/bin/${binaryName}`);
  } catch {
    return null;
  }
}

const binary = resolveBinary();
if (!binary) {
  console.error(
    [
      `nxtgo: no binary for ${process.platform} ${process.arch}.`,
      `The package ${packageName} is not installed. It is an optional dependency,`,
      `so it is skipped when npm runs with --no-optional or --omit=optional.`,
      `Reinstall without that flag, or install the Go binary instead:`,
      `  go install github.com/francogalfre/nxtgo/cmd/nxtgo@latest`,
    ].join("\n"),
  );
  process.exit(1);
}

const result = spawnSync(binary, process.argv.slice(2), { stdio: "inherit" });
if (result.error) {
  console.error(`nxtgo: could not run ${binary}: ${result.error.message}`);
  process.exit(1);
}

if (result.signal) {
  process.kill(process.pid, result.signal);
} else {
  process.exit(result.status === null ? 1 : result.status);
}
