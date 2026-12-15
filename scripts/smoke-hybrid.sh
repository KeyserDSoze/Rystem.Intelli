#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/intelli" ./src/Applications/Intelli.Cli
export HOME="$tmp/home" XDG_CONFIG_HOME="$tmp/config" XDG_STATE_HOME="$tmp/state"
mkdir -p "$HOME"
"$tmp/intelli" --dry-run "mi servirebbe installare nodejs e mettere su un servizio openchamber" > "$tmp/plan"
grep -q 'Fixed plan: openchamber-service' "$tmp/plan"
test ! -e "$HOME/.local"
"$tmp/intelli" --dry-run "Install Node.js and then show disk space" > "$tmp/composite"
grep -q 'Fixed plan: node -> disk' "$tmp/composite"
if printf 'n\n' | "$tmp/intelli" --no-history "Install Node.js"; then exit 1; fi
test ! -e "$HOME/.local"
if "$tmp/intelli" --offline --no-history "Install Node.js"; then exit 1; fi
"$tmp/intelli" --no-history "Show disk space" > "$tmp/disk"
grep -q 'fixed recipe verification passed' "$tmp/disk"
printf '/exit\n' | "$tmp/intelli" chat --no-history
"$tmp/intelli" models | grep -q '^coder7:'

printf 'Node.js local notes\n' > "$tmp/note"
printf 'y\n' | "$tmp/intelli" knowledge add node "$tmp/note"
"$tmp/intelli" knowledge search node | grep -q 'Node.js local notes'
printf 'y\n' | "$tmp/intelli" knowledge remove node
test -z "$("$tmp/intelli" knowledge list)"
"$tmp/intelli" completion bash > "$tmp/complete"
bash -n "$tmp/complete"
