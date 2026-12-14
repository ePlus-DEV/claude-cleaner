"use strict";

const platforms = { linux: "linux", darwin: "darwin", win32: "windows" };
const architectures = { x64: "amd64", arm64: "arm64" };
function targetFor(platform, architecture) {
  if (!Object.hasOwn(platforms, platform) || !Object.hasOwn(architectures, architecture)) return null;
  const goos = platforms[platform];
  const goarch = architectures[architecture];
  return { goos, goarch, dir: `${goos}-${goarch}`, binary: goos === "windows" ? "claude-cleaner.exe" : "claude-cleaner" };
}
const allTargets = Object.keys(platforms).flatMap(platform =>
  Object.keys(architectures).map(arch => targetFor(platform, arch))
);
module.exports = { targetFor, allTargets };
