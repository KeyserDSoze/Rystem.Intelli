#!/usr/bin/env bash
# Install a pinned, checksum-verified official llama.cpp CPU release as the current user.
set -euo pipefail
[[ "$(id -u)" != 0 ]] || { echo "Run as a normal user" >&2; exit 1; }
[[ "$(uname -s)" == Linux ]] || { echo "Linux only" >&2; exit 1; }
for cmd in curl sha256sum tar find readlink install; do command -v "$cmd" >/dev/null || { echo "Missing $cmd" >&2; exit 1; }; done
export PATH="$HOME/.local/bin:$PATH"
if command -v llama-server >/dev/null; then
  echo "Existing llama-server found; leaving it unchanged."
  llama-server --version
  exit
fi
tag=b13335
case "$(uname -m)" in
  x86_64) arch=x64; digest=68014731fa55d175a907b4ece891da0523ac4cc6e323e90bd3d442076c5d2a1c ;;
  aarch64|arm64) arch=arm64; digest=c882dce6b98380fbcb271d067f107c28abcdd62ba8db6b2e9b119cf12a2b90c5 ;;
  *) echo "Unsupported CPU architecture" >&2; exit 1 ;;
esac
root="${XDG_DATA_HOME:-$HOME/.local/share}/intelli/runtime"
[[ "$root" == /* ]] || { echo "Runtime data path must be absolute" >&2; exit 1; }
install -d -m 0755 "$root" "$HOME/.local/bin"
runtime="$root/$tag-$arch"
lock="$root/.install.lock"
mkdir -m 0700 "$lock" || { echo "Runtime install already running (or stale lock)" >&2; exit 1; }
tmp=""
trap 'if [[ -n "$tmp" ]]; then rm -rf -- "$tmp"; fi; rmdir -- "$lock" || true' EXIT
if [[ ! -e "$runtime" ]]; then
  tmp="$(mktemp -d "$root/.stage.XXXXXX")"
  asset="llama-$tag-bin-ubuntu-$arch.tar.gz"
  curl -fL --retry 2 --max-time 300 --proto '=https' --proto-redir '=https' "https://github.com/ggml-org/llama.cpp/releases/download/$tag/$asset" -o "$tmp/runtime.tar.gz"
  printf '%s  %s\n' "$digest" "$tmp/runtime.tar.gz" | sha256sum -c -
  mkdir "$tmp/payload"
  tar --no-same-owner --no-same-permissions -xzf "$tmp/runtime.tar.gz" -C "$tmp/payload"
  bin="$(find "$tmp/payload" -type f -name llama-server -print -quit)"
  [[ -n "$bin" && -x "$bin" ]] || { echo "Runtime archive missing executable" >&2; exit 1; }
  printf '%s\n' "${bin#"$tmp/payload/"}" > "$tmp/payload/.intelli-server-path"
  cat > "$tmp/payload/.intelli-launch" <<'LAUNCHER'
#!/usr/bin/env bash
set -euo pipefail
base="$(dirname "$(readlink -f "$0")")"
IFS= read -r relative < "$base/.intelli-server-path"
bin="$base/$relative"
dir="$(dirname "$bin")"
export LD_LIBRARY_PATH="$dir${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
exec "$bin" "$@"
LAUNCHER
  chmod 0755 "$tmp/payload/.intelli-launch"
  "$tmp/payload/.intelli-launch" --version
  mv -T -- "$tmp/payload" "$runtime"
fi
"$runtime/.intelli-launch" --version
link="$HOME/.local/bin/llama-server"
if [[ -L "$link" ]]; then
  # Replace only a stale link into Intelli's runtime directory (for example a removed version).
  case "$(readlink -- "$link")" in
    "$root"/*) rm -f -- "$link" ;;
    *) echo "Existing $link is not managed by Intelli; leaving it unchanged" >&2; exit 1 ;;
  esac
elif [[ -e "$link" ]]; then
  echo "Existing $link is not managed by Intelli; leaving it unchanged" >&2; exit 1
fi
ln -s -- "$runtime/.intelli-launch" "$link"
echo "Installed llama.cpp $tag ($arch) in $runtime"
