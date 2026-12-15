#!/usr/bin/env bash
set -euo pipefail
if [[ "$(id -u)" == 0 ]]; then echo "Install as a normal user" >&2; exit 1; fi
cd "$(dirname "$0")"
install -d "$HOME/.local/bin"
install -m 0755 intelli "$HOME/.local/bin/intelli"
echo 'Ensure ~/.local/bin is on PATH. Install llama-server separately from official llama.cpp releases, then run intelli setup.'
