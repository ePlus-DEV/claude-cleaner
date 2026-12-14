#!/usr/bin/env node
"use strict";

const { spawnSync } = require("node:child_process");
const fs = require("node:fs");
const path = require("node:path");
const { targetFor, allTargets } = require("./targets");
const { version } = require("../package.json");
const root = path.resolve(__dirname, "..");
const current = process.argv.includes("--current");
const targets = current ? [targetFor(process.platform, process.arch)] : allTargets;
if (targets.some(target => !target)) throw new Error("Unsupported build platform");
for (const target of targets) {
  const dir = path.join(root, "bin", target.dir);
  fs.mkdirSync(dir, { recursive: true });
  const binary = path.join(dir, target.binary);
  const result = spawnSync("go", ["build", "-trimpath", "-ldflags", `-s -w -X main.version=${version}`, "-o", binary, "."], {
    cwd: root,
    stdio: "inherit",
    env: { ...process.env, CGO_ENABLED: "0", GOOS: target.goos, GOARCH: target.goarch },
  });
  if (result.error) throw result.error;
  if (result.status !== 0) throw new Error(`Build failed for ${target.dir}`);
  if (process.platform !== "win32") fs.chmodSync(binary, 0o755);
}

// Keep the old Unix executable path for in-place updates from v1.3.0.
const legacyPath = path.join(root, "bin", "claude-cleaner");
fs.copyFileSync(path.join(__dirname, "legacy-launcher.sh"), legacyPath);
if (process.platform !== "win32") fs.chmodSync(legacyPath, 0o755);
