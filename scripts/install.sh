#!/usr/bin/env bash
set -euo pipefail
if [[ "$(id -u)" == 0 ]]; then echo "Install as a normal user" >&2; exit 1; fi
cd "$(dirname "$0")"
[[ $# -le 1 && ( $# == 0 || "$1" == --with-runtime ) ]] || { echo "Usage: bash install.sh [--with-runtime]" >&2; exit 1; }
if [[ "${1:-}" == --with-runtime ]]; then bash setup-runtime.sh; fi
install -d "$HOME/.local/bin"
install -m 0755 intelli "$HOME/.local/bin/intelli"
# rystem is a second name for the same executable; an unrelated file is never replaced.
alias_path="$HOME/.local/bin/rystem"
if [[ -L "$alias_path" && "$(readlink -- "$alias_path")" == intelli ]]; then :
elif [[ -e "$alias_path" || -L "$alias_path" ]]; then echo "Leaving existing $alias_path unchanged; the rystem command was not created" >&2
else ln -s -- intelli "$alias_path"; fi
echo 'Ensure ~/.local/bin is on PATH. Use intelli or rystem. Then run intelli setup (macOS and Windows install the AI runtime there; on Linux you can also run bash setup-runtime.sh).'
