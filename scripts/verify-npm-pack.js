#!/usr/bin/env node
"use strict";

const { allTargets, targetFor } = require("./targets");
const fs = require("node:fs");
const path = require("node:path");
const pkg = require("../package.json");
const targets = process.argv.includes("--current") ? [targetFor(process.platform, process.arch)] : allTargets;
if (pkg.scripts.postinstall || pkg.scripts.install || pkg.scripts.preinstall) {
  throw new Error("npm package must not depend on lifecycle install scripts");
}
const manifest = JSON.parse(fs.readFileSync(0, "utf8"))[0];
const files = new Set(manifest.files.map(file => file.path));
for (const target of targets) {
  const binary = path.posix.join("bin", target.dir, target.binary);
  if (!files.has(binary)) throw new Error(`Missing packed binary: ${binary}`);
}
for (const file of ["scripts/run.js", "scripts/targets.js", "bin/claude-cleaner"]) {
  if (!files.has(file)) throw new Error(`Missing launcher file: ${file}`);
}
console.log("Verified npm package contains required executables and no install hook.");
