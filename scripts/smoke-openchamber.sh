#!/usr/bin/env bash
# Fixed, reviewed fixture. Never executes model-generated commands or configures host services.
set -euo pipefail
tmp="$(mktemp -d)"
pid=""
trap 'if [[ -n "$pid" ]]; then kill "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true; fi; rm -rf -- "$tmp"' EXIT
node --version
node -e 'if (Number(process.versions.node.split(".")[0]) < 24) process.exit(1)'
export HOME="$tmp/home" XDG_CONFIG_HOME="$tmp/config" XDG_DATA_HOME="$tmp/data"
mkdir -p "$HOME" "$XDG_CONFIG_HOME" "$XDG_DATA_HOME"
npm install --prefix "$tmp/npm" --no-audit --no-fund @openchamber/web@2.10.1
bin="$tmp/npm/node_modules/.bin/openchamber"
test -x "$bin"
"$bin" --version
port="$(node -e 'const s=require("net").createServer();s.listen(0,"127.0.0.1",()=>{console.log(s.address().port);s.close()})')"
"$bin" serve --host 127.0.0.1 --port "$port" --foreground > "$tmp/service.log" 2>&1 &
pid=$!
for i in {1..60}; do
  if curl --silent --fail --max-time 2 "http://127.0.0.1:$port/" -o "$tmp/index"; then
    test -s "$tmp/index"
    echo "OpenChamber responded on loopback"
    exit 0
  fi
  if ! kill -0 "$pid" 2>/dev/null; then echo "OpenChamber exited before readiness" >&2; exit 1; fi
  sleep 1
done
echo "OpenChamber loopback readiness timed out" >&2
exit 1
