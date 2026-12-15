#!/usr/bin/env bash
# Run only on a real disposable WSL 2 Ubuntu instance; not a simulator.
set -euo pipefail
grep -qi 'microsoft.*wsl2' /proc/sys/kernel/osrelease || { echo 'WSL 2 kernel required' >&2; exit 1; }
test "$(id -u)" != 0
command -v intelli
intelli --version
intelli doctor
intelli --no-history --dry-run "Install Node.js and OpenChamber"
intelli --no-history "Show disk space"
if [[ "${1:-}" == --model ]]; then
  intelli --offline --no-recipes --dry-run "Show root filesystem space using df -h /"
fi
if [[ "${1:-}" == --service ]]; then
  intelli recipe --steps openchamber-service
  intelli monitor --count 1 openchamber
fi
echo 'WSL acceptance completed for selected scope; attach sanitized output to issue #7.'
