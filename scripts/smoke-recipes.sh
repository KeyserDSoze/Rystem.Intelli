#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/intelli" ./src/Applications/Intelli.Cli
export HOME="$tmp/home" XDG_STATE_HOME="$tmp/state"
mkdir -p "$HOME"
"$tmp/intelli" recipe list | grep -q '^openchamber-service$'
"$tmp/intelli" recipe --dry-run openchamber-service > "$tmp/plan"
grep -q '127.0.0.1' "$tmp/plan"
grep -q '24.24.0' "$tmp/plan"
test ! -e "$HOME/.local"
if printf 'n\n' | "$tmp/intelli" recipe node; then echo 'denial ignored'; exit 1; fi
test ! -e "$HOME/.local"
