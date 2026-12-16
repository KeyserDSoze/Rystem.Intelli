#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/intelli" ./src/Applications/Intelli.Cli
export XDG_STATE_HOME="$tmp/state"
i="$tmp/intelli"
printf 'y\n' | "$i" procedure add health disk memory
"$i" procedure show health | grep -q 'health: disk -> memory'
"$i" procedure --dry-run run health > "$tmp/preview"
grep -q 'Subgoal 2/2: memory' "$tmp/preview"
test -z "$("$i" history)"
"$i" procedure run health > "$tmp/run"
grep -q 'Subgoal 2/2: memory' "$tmp/run"
runid="$("$i" history | awk '/recipe-disk completed/ {print $1; exit}')"
test -n "$runid"
printf 'y\n' | "$i" procedure remember prior "$runid"
"$i" procedure show prior | grep -q 'prior: disk'
"$i" procedure --no-history run prior | grep -q 'fixed recipe verification passed'
if printf 'y\n' | "$i" procedure add evil 'echo unsafe'; then exit 1; fi
if printf 'n\n' | "$i" procedure --steps run health > "$tmp/denied"; then exit 1; fi
! grep -q 'Subgoal 2/2' "$tmp/denied"
printf 'y\n' | "$i" procedure add offline disk node
if "$i" procedure --offline run offline > "$tmp/offline"; then exit 1; fi
! grep -q 'Subgoal 1/2' "$tmp/offline"
if "$i" monitor --repair --count 1 demo.service; then exit 1; fi
if "$i" monitor --user --repair --count 1 intelli-openchamber.service; then exit 1; fi
if "$i" inspect service --user 'x*.service'; then exit 1; fi
printf 'y\n' | "$i" procedure remove prior
if "$i" procedure show prior; then exit 1; fi
