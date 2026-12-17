#!/usr/bin/env bash
# Real HTTPS update in a disposable directory; never replace the runner's installed CLI.
set -euo pipefail
cd "$(dirname "$0")/.."
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
export XDG_CONFIG_HOME="$tmp/config"
mkdir -p "$XDG_CONFIG_HOME/intelli"
printf 'lite\n' > "$XDG_CONFIG_HOME/intelli/model"
CGO_ENABLED=0 go build -trimpath -ldflags "-X main.version=0.0.0" -o "$tmp/intelli" ./src/Applications/Intelli.Cli
before="$(sha256sum "$tmp/intelli")"
check="$("$tmp/intelli" update --check)"
printf '%s\n' "$check"
grep -q 'Update available' <<< "$check"
[[ "$(sha256sum "$tmp/intelli")" == "$before" ]]
# --check is read-only: no rystem alias yet.
[[ ! -e "$tmp/rystem" && ! -L "$tmp/rystem" ]]
output="$("$tmp/intelli" update)"
printf '%s\n' "$output"
expected="$(sed -n 's/^Latest published version: //p' <<< "$output")"
[[ "$expected" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]
[[ "$("$tmp/intelli" --version)" == "$expected" ]]
# The updating binary links rystem to the replaced executable.
[[ "$(readlink "$tmp/rystem")" == intelli ]]
[[ "$("$tmp/rystem" --version)" == "$expected" ]]
[[ "$(cat "$XDG_CONFIG_HOME/intelli/model")" == lite ]]
[[ ! -e "$tmp/intelli.update.lock" ]]
