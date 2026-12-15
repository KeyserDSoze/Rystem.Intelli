#!/usr/bin/env bash
set -euo pipefail
if [[ "$(id -u)" == 0 ]]; then echo "Install as a normal user" >&2; exit 1; fi
cd "$(dirname "$0")"
[[ $# -le 1 && ( $# == 0 || "$1" == --with-runtime ) ]] || { echo "Usage: bash install.sh [--with-runtime]" >&2; exit 1; }
if [[ "${1:-}" == --with-runtime ]]; then bash setup-runtime.sh; fi
install -d "$HOME/.local/bin"
install -m 0755 intelli "$HOME/.local/bin/intelli"
echo 'Ensure ~/.local/bin is on PATH. If needed, run bash setup-runtime.sh, then intelli setup.'
