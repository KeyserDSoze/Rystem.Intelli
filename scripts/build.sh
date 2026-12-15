#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
version="${VERSION_OVERRIDE:-$(cat VERSION)}"
mkdir -p dist
for arch in amd64 arm64; do
  dir="$(mktemp -d)"
  CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -ldflags "-s -w -X main.version=$version" -o "$dir/intelli" ./src/Applications/Intelli.Cli
  cp scripts/install.sh "$dir/install.sh"
  cp README.md "$dir/README.md"
  tar -C "$dir" -czf "dist/intelli-${version}-linux-${arch}.tar.gz" intelli install.sh README.md
  rm -rf "$dir"
done
(cd dist && sha256sum intelli-"$version"-linux-*.tar.gz > SHA256SUMS)
