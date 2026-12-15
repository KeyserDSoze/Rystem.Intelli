#!/usr/bin/env bash
# Install an explicit GitHub release version without root privileges.
set -euo pipefail
[[ "$(id -u)" != 0 ]] || { echo "Run as a normal user" >&2; exit 1; }
[[ "$(uname -s)" == Linux ]] || { echo "Linux only" >&2; exit 1; }
tag="${1:-}"
[[ "$tag" =~ ^v0\.0\.[0-9]+$ ]] || { echo "Usage: bash bootstrap.sh v0.0.1" >&2; exit 1; }
case "$(uname -m)" in
  x86_64) arch=amd64 ;;
  aarch64|arm64) arch=arm64 ;;
  *) echo "Unsupported CPU architecture" >&2; exit 1 ;;
esac
for cmd in curl sha256sum tar install; do command -v "$cmd" >/dev/null || { echo "Missing $cmd" >&2; exit 1; }; done
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
asset="intelli-${tag#v}-linux-$arch.tar.gz"
base="https://github.com/KeyserDSoze/Rystem.Intelli/releases/download/$tag"
curl --fail --location --silent --show-error --proto '=https' --proto-redir '=https' "$base/$asset" -o "$asset"
curl --fail --location --silent --show-error --proto '=https' --proto-redir '=https' "$base/SHA256SUMS" -o SHA256SUMS
awk -v asset="$asset" '$2 == asset {print}' SHA256SUMS > selected.sha256
[[ "$(wc -l < selected.sha256)" == 1 ]] || { echo "Missing or ambiguous checksum" >&2; exit 1; }
sha256sum --strict -c selected.sha256
tar -xzf "$asset" intelli
install -d "$HOME/.local/bin"
install -m 0755 intelli "$HOME/.local/bin/intelli"
"$HOME/.local/bin/intelli" --version
echo "Ensure ~/.local/bin is on PATH. Install llama-server separately, then run intelli setup."
