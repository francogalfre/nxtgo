#!/usr/bin/env node
"use strict";

const { spawn } = require("node:child_process");
const os = require("node:os");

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

const child = spawn(binary, process.argv.slice(2), { stdio: "inherit" });

// Forward signals so Ctrl+C, kill and CI cancellation also stop the Go process.
for (const signal of ["SIGINT", "SIGTERM", "SIGHUP"]) {
  process.on(signal, () => child.kill(signal));
}

child.on("error", (error) => {
  console.error(`nxtgo: could not run ${binary}: ${error.message}`);
  process.exit(1);
});

child.on("exit", (status, signal) => {
  if (signal) {
    process.exit(128 + (os.constants.signals[signal] ?? 0));
  }
  process.exit(status ?? 1);
});
