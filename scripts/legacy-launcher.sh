#!/bin/sh
# Compatibility path used by pre-1.4.0 npm installations when restarting.
# Native binaries remain bundled; this launcher never downloads anything.
set -eu
case "$(uname -s)" in
  Darwin) os=darwin ;;
  Linux) os=linux ;;
  *) echo "claude-cleaner: unsupported legacy launcher platform" >&2; exit 1 ;;
esac
case "$(uname -m)" in
  x86_64|amd64) arch=amd64 ;;
  arm64|aarch64) arch=arm64 ;;
  *) echo "claude-cleaner: unsupported legacy launcher architecture" >&2; exit 1 ;;
esac
exec "$(dirname "$0")/$os-$arch/claude-cleaner" "$@"
