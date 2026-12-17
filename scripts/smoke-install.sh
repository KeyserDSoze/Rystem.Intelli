#!/usr/bin/env bash
# Installer alias and runtime-link recovery in a disposable HOME; no downloads.
set -euo pipefail
cd "$(dirname "$0")/.."
tmp="$(mktemp -d)"
trap 'rm -rf -- "$tmp"' EXIT
export HOME="$tmp/home" XDG_DATA_HOME="$tmp/data" XDG_STATE_HOME="$tmp/state"
mkdir -p "$HOME" "$tmp/archive"
CGO_ENABLED=0 go build -o "$tmp/archive/intelli" ./src/Applications/Intelli.Cli
cp scripts/install.sh scripts/setup-runtime.sh "$tmp/archive/"
bin="$HOME/.local/bin"

# Both command names run the same executable; reinstalling is idempotent.
bash "$tmp/archive/install.sh"
test "$(readlink "$bin/rystem")" = intelli
test "$("$bin/rystem" --version)" = "$("$bin/intelli" --version)"
"$bin/rystem" --help > "$tmp/help"
grep -q 'rystem \[flags\] "goal"' "$tmp/help"
grep -q -- '--steps' "$tmp/help"
"$bin/rystem" recipe list | grep -qx disk
bash "$tmp/archive/install.sh"
test "$(readlink "$bin/rystem")" = intelli

# An unrelated rystem command is left untouched.
rm "$bin/rystem"
printf '#!/bin/sh\necho foreign\n' > "$bin/rystem"
chmod 755 "$bin/rystem"
bash "$tmp/archive/install.sh" 2> "$tmp/warning"
grep -q 'rystem command was not created' "$tmp/warning"
test "$("$bin/rystem")" = foreign

# A dangling link from a removed Intelli runtime is replaced; a foreign link is kept.
case "$(uname -m)" in x86_64) arch=x64 ;; aarch64|arm64) arch=arm64 ;; *) exit 1 ;; esac
runtime="$XDG_DATA_HOME/intelli/runtime/b13335-$arch"
mkdir -p "$runtime"
printf '#!/usr/bin/env bash\necho "version: fixture"\n' > "$runtime/.intelli-launch"
chmod 755 "$runtime/.intelli-launch"
ln -s "$XDG_DATA_HOME/intelli/runtime/removed/.intelli-launch" "$bin/llama-server"
PATH=/usr/bin:/bin bash scripts/setup-runtime.sh
test "$(readlink "$bin/llama-server")" = "$runtime/.intelli-launch"
rm "$bin/llama-server"
ln -s /nonexistent/llama-server "$bin/llama-server"
if PATH=/usr/bin:/bin bash scripts/setup-runtime.sh 2> "$tmp/foreign"; then echo 'foreign runtime link replaced'; exit 1; fi
grep -q 'not managed by Intelli' "$tmp/foreign"
test "$(readlink "$bin/llama-server")" = /nonexistent/llama-server
echo 'install smoke passed'
