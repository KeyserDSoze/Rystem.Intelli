#!/usr/bin/env bash
# Real CLI state, diagnostics and recovery, without inference.
set -euo pipefail
cd "$(dirname "$0")/.."
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
export XDG_STATE_HOME="$tmp/state"
CGO_ENABLED=0 go build -o "$tmp/intelli" ./src/Applications/Intelli.Cli
"$tmp/intelli" doctor | grep -q 'RAM:'
"$tmp/intelli" inspect processes > "$tmp/processes"
grep -q PID "$tmp/processes"
printf 'first' > "$tmp/source"
output="$(printf 'y\n' | "$tmp/intelli" file write example.conf "$tmp/source")"
id="$(sed -n 's/.*Revision: //p' <<< "$output")"
test -n "$id"
test "$(cat "$XDG_STATE_HOME/intelli/files/example.conf")" = first
printf 'second' > "$tmp/source"
output="$(printf 'y\n' | "$tmp/intelli" file write example.conf "$tmp/source")"
id2="$(sed -n 's/.*Revision: //p' <<< "$output")"
if printf 'y\n' | "$tmp/intelli" undo "$id"; then echo 'old revision unexpectedly restored'; exit 1; fi
printf 'y\n' | "$tmp/intelli" undo "$id2"
test "$(cat "$XDG_STATE_HOME/intelli/files/example.conf")" = first
printf 'y\n' | "$tmp/intelli" undo "$id"
test ! -e "$XDG_STATE_HOME/intelli/files/example.conf"
"$tmp/intelli" history
