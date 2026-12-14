#!/usr/bin/env node
"use strict";

const { spawnSync } = require("node:child_process");
const fs = require("node:fs");
const path = require("node:path");
const { targetFor } = require("./targets");

const target = targetFor(process.platform, process.arch);
if (!target) {
  console.error(`claude-cleaner: unsupported platform ${process.platform}/${process.arch}. See https://github.com/ePlus-DEV/claude-cleaner/releases`);
  process.exit(1);
}
const binaryPath = path.join(__dirname, "..", "bin", target.dir, target.binary);
if (!fs.existsSync(binaryPath)) {
  console.error("claude-cleaner: bundled binary missing. Install the official npm release or download the matching GitHub release archive.");
  console.error("Source checkout: npm run build:npm-binaries -- --current");
  process.exit(1);
}
const result = spawnSync(binaryPath, process.argv.slice(2), {
  stdio: "inherit",
  windowsHide: false,
});
if (result.error) {
  console.error(`claude-cleaner: unable to start binary: ${result.error.message}`);
}
process.exit(result.status ?? 1);
