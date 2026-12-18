#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
version="${VERSION_OVERRIDE:-$(cat VERSION)}"
mkdir -p dist
for arch in amd64 arm64; do
  dir="$(mktemp -d)"
  CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -ldflags "-s -w -X main.version=$version" -o "$dir/intelli" ./src/Applications/Intelli.Cli
  cp scripts/install.sh scripts/setup-runtime.sh "$dir/"
  cp README.md "$dir/README.md"
  tar -C "$dir" -czf "dist/intelli-${version}-linux-${arch}.tar.gz" intelli install.sh setup-runtime.sh README.md
  rm -rf "$dir"
  dir="$(mktemp -d)"
  CGO_ENABLED=0 GOOS=windows GOARCH="$arch" go build -trimpath -ldflags "-s -w" -o "$dir/intelli.exe" ./src/Applications/Intelli.WSL
  cp "$dir/intelli.exe" "$dir/rystem.exe"
  go run ./scripts/zip-files.go "$dir" "dist/intelli-${version}-windows-${arch}.zip"
  rm -rf "$dir"
  # Native macOS CLI (unsigned beyond Go's ad-hoc arm64 signature) and native Windows CLI.
  dir="$(mktemp -d)"
  CGO_ENABLED=0 GOOS=darwin GOARCH="$arch" go build -trimpath -ldflags "-s -w -X main.version=$version" -o "$dir/intelli" ./src/Applications/Intelli.Cli
  cp scripts/install.sh "$dir/install.sh"
  cp README.md "$dir/README.md"
  tar -C "$dir" -czf "dist/intelli-${version}-darwin-${arch}.tar.gz" intelli install.sh README.md
  rm -rf "$dir"
  dir="$(mktemp -d)"
  CGO_ENABLED=0 GOOS=windows GOARCH="$arch" go build -trimpath -ldflags "-s -w -X main.version=$version" -o "$dir/intelli.exe" ./src/Applications/Intelli.Cli
  cp "$dir/intelli.exe" "$dir/rystem.exe"
  cp README.md "$dir/README.md"
  go run ./scripts/zip-files.go "$dir" "dist/intelli-${version}-windows-native-${arch}.zip"
  rm -rf "$dir"
done
(cd dist && sha256sum intelli-"$version"-linux-*.tar.gz intelli-"$version"-darwin-*.tar.gz intelli-"$version"-windows-*.zip > SHA256SUMS)
