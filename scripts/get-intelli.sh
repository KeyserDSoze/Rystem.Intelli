#!/usr/bin/env bash
# Standalone first installation from the official release archive. No git checkout required.
set -euo pipefail
[[ "$(id -u)" != 0 ]] || { echo "Run as a normal user" >&2; exit 1; }
case "$(uname -s)" in Linux) os=linux ;; Darwin) os=darwin ;; *) echo "Run on Linux or macOS (Windows: scripts/install.ps1)" >&2; exit 1 ;; esac
tag="";setup=0;deps=0
while (($#)); do
  case "$1" in
    --version) [[ $# -ge 2 ]] || exit 2; tag="$2"; shift ;;
    --setup) setup=1 ;;
    --deps) deps=1 ;;
    *) echo "Usage: bash get-intelli.sh [--deps] [--version v0.0.N] [--setup]" >&2; exit 2 ;;
  esac
  shift
done
if ((deps)); then
  [[ "$os" == linux ]] && command -v apt-get >/dev/null || { echo "--deps currently supports Ubuntu/Debian only" >&2; exit 1; }
  sudo apt-get update
  sudo apt-get install -y curl ca-certificates jq libgomp1
  if apt-cache show libssl3t64 >/dev/null 2>&1; then sudo apt-get install -y libssl3t64; else sudo apt-get install -y libssl3; fi
fi
if command -v sha256sum >/dev/null; then sha256check() { sha256sum --strict -c "$1"; }; elif command -v shasum >/dev/null; then sha256check() { shasum -a 256 -c "$1"; }; else echo "Missing sha256sum or shasum" >&2; exit 1; fi
for cmd in curl tar install awk jq; do command -v "$cmd" >/dev/null || { echo "Missing $cmd; on Ubuntu run with --deps, on macOS install it with Homebrew" >&2; exit 1; }; done
case "$(uname -m)" in x86_64) arch=amd64 ;; aarch64|arm64) arch=arm64 ;; *) echo "Unsupported CPU architecture" >&2; exit 1 ;; esac
if [[ -e "$HOME/.local/bin/intelli" || -L "$HOME/.local/bin/intelli" ]]; then
  echo "Intelli already installed; run intelli update or use the explicit bootstrap installer." >&2; exit 1
fi
tmp="$(mktemp -d)"
trap 'rm -rf -- "$tmp"' EXIT
curl_args=(--fail --location --silent --show-error --max-time 120 --proto '=https' --proto-redir '=https')
if [[ -z "$tag" ]]; then
  # The latest endpoint excludes experimental prereleases. Enumerate and sort numeric patches.
  auth=()
  if [[ -n "${INTELLI_GITHUB_TOKEN:-}" ]]; then auth=(-H "Authorization: Bearer $INTELLI_GITHUB_TOKEN"); fi
  : > "$tmp/tags"
  for page in {1..10}; do
    # No redirect on API calls: never forward the optional token.
    curl --fail --silent --show-error --max-time 30 --proto '=https' "${auth[@]}" -H 'Accept: application/vnd.github+json' "https://api.github.com/repos/KeyserDSoze/Rystem.Intelli/releases?per_page=100&page=$page" -o "$tmp/releases.json" || { echo "Cannot list releases; retry or use --version v0.0.N" >&2; exit 1; }
    jq -er 'if type=="array" then length else error("invalid release listing") end' "$tmp/releases.json" > "$tmp/count"
    jq -r '.[] | select(.draft == false and .published_at != null) | .tag_name | select(test("^v0\\.0\\.(0|[1-9][0-9]{0,8})$"))' "$tmp/releases.json" >> "$tmp/tags"
    if [[ "$(cat "$tmp/count")" -lt 100 ]]; then break; fi
    [[ "$page" != 10 ]] || { echo "Release listing exceeds limit" >&2; exit 1; }
  done
  tag="$(sort -V "$tmp/tags" | tail -1)"
fi
[[ "$tag" =~ ^v0\.0\.(0|[1-9][0-9]{0,8})$ ]] || { echo "No valid release tag" >&2; exit 1; }
[[ "${tag##*.}" -ge 5 ]] || { echo "Standalone installer requires v0.0.5 or later" >&2; exit 1; }
asset="intelli-${tag#v}-$os-$arch.tar.gz"
base="https://github.com/KeyserDSoze/Rystem.Intelli/releases/download/$tag"
curl "${curl_args[@]}" "$base/$asset" -o "$tmp/$asset"
curl "${curl_args[@]}" "$base/SHA256SUMS" -o "$tmp/SHA256SUMS"
awk -v asset="$asset" '$2 == asset {print}' "$tmp/SHA256SUMS" > "$tmp/selected.sha256"
[[ "$(wc -l < "$tmp/selected.sha256")" == 1 ]] || { echo "Missing or ambiguous checksum" >&2; exit 1; }
(cd "$tmp" && sha256check selected.sha256)
if [[ "$os" == linux ]]; then
  tar -xzf "$tmp/$asset" -C "$tmp" intelli install.sh setup-runtime.sh
  (cd "$tmp" && bash install.sh --with-runtime)
else
  # macOS installs the AI runtime from `intelli setup`.
  tar -xzf "$tmp/$asset" -C "$tmp" intelli install.sh
  (cd "$tmp" && bash install.sh)
fi
# Archives before v0.0.11 do not create the rystem command; add it the same safe way.
alias_path="$HOME/.local/bin/rystem"
if [[ -L "$alias_path" && "$(readlink -- "$alias_path")" == intelli ]]; then :
elif [[ -e "$alias_path" || -L "$alias_path" ]]; then echo "Leaving existing $alias_path unchanged; the rystem command was not created" >&2
else ln -s -- intelli "$alias_path"; fi
export PATH="$HOME/.local/bin:$PATH"
"$HOME/.local/bin/intelli" --version
if [[ -t 0 ]]; then
  grep -qxF 'export PATH="$HOME/.local/bin:$PATH"' "$HOME/.bashrc" 2>/dev/null || echo 'export PATH="$HOME/.local/bin:$PATH"' >> "$HOME/.bashrc"
fi
echo 'In your current terminal: export PATH="$HOME/.local/bin:$PATH"'
if ((setup)); then "$HOME/.local/bin/intelli" setup; else echo 'Next: intelli setup'; fi
