#!/usr/bin/env bash
# Real CLI confirmations: piped replies stay explicit, Enter accepts on a terminal,
# and keystrokes typed before a prompt cannot answer it.
set -euo pipefail
cd "$(dirname "$0")/.."
tmp="$(mktemp -d)"
trap 'rm -rf -- "$tmp"' EXIT
export XDG_STATE_HOME="$tmp/state"
go build -o "$tmp/intelli" ./src/Applications/Intelli.Cli
i="$tmp/intelli"
printf 'local note\n' > "$tmp/note"

# Piped input: an empty line or EOF declines; y and yes accept.
if printf '\n' | "$i" knowledge add piped "$tmp/note" > "$tmp/piped"; then echo 'empty piped reply accepted'; exit 1; fi
grep -q '\[y/N\]' "$tmp/piped"
if "$i" knowledge add piped "$tmp/note" < /dev/null; then echo 'EOF accepted'; exit 1; fi
test -z "$("$i" knowledge list)"
printf 'yes\n' | "$i" knowledge add piped "$tmp/note"
"$i" knowledge list | grep -qx piped

# Flags after the goal are rejected instead of silently becoming goal text.
if "$i" --no-history "Show disk space" --dry-run 2> "$tmp/err"; then echo 'trailing flag ignored'; exit 1; fi
grep -q 'must be placed before the goal' "$tmp/err"
"$i" --help | grep -q 'Enter accepts'

# Pseudo-terminal: Enter typed after the prompt accepts. Input stays open briefly
# after the last answer so script(1) never forwards EOF before the program exits.
(sleep 3; printf '\n'; sleep 2) | script -qec "$i knowledge add tty $tmp/note" /dev/null > "$tmp/tty"
grep -q '\[Y/n\]' "$tmp/tty"
"$i" knowledge list | grep -qx tty
# An Enter typed before the prompt is discarded; the later n declines.
(printf '\n'; sleep 3; printf 'n\n'; sleep 2) | script -qec "bash -c 'sleep 1; exec $i knowledge remove tty'" /dev/null > "$tmp/typeahead" || true
grep -q '\[Y/n\]' "$tmp/typeahead"
"$i" knowledge list | grep -qx tty
echo 'prompt smoke passed'
