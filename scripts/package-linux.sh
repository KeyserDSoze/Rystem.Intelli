#!/usr/bin/env bash
# Repackage the exact verified release binaries, without rebuilding or running them.
set -euo pipefail
cd "$(dirname "$0")/.."
version="${1:-}"
[[ $# == 1 && "$version" =~ ^0\.0\.(0|[1-9][0-9]{0,8})$ ]] || { echo "Usage: bash scripts/package-linux.sh 0.0.N" >&2; exit 2; }
for cmd in nfpm sha256sum tar awk; do command -v "$cmd" >/dev/null || { echo "Missing $cmd" >&2; exit 1; }; done
# SHA256SUMS remains the original archive manifest consumed by existing updaters.
(cd dist && sha256sum --strict -c SHA256SUMS)
root="$PWD"
work="$(mktemp -d)"
trap 'rm -rf -- "$work"' EXIT
export PACKAGE_VERSION="$version"
for arch in amd64 arm64; do
  export PACKAGE_ARCH="$arch" PACKAGE_SOURCE="$work/$arch"
  mkdir "$PACKAGE_SOURCE"
  asset="intelli-$version-linux-$arch.tar.gz"
  awk -v asset="$asset" '$2 == asset {print; count++} END {if(count != 1) exit 1}' dist/SHA256SUMS > "$work/$arch.sha256"
  (cd dist && sha256sum --strict -c "$work/$arch.sha256")
  tar -xzf "dist/$asset" -C "$PACKAGE_SOURCE" intelli setup-runtime.sh README.md
  for entry in intelli setup-runtime.sh README.md; do
    [[ -f "$PACKAGE_SOURCE/$entry" && ! -L "$PACKAGE_SOURCE/$entry" ]] || { echo "Invalid archive entry: $entry" >&2; exit 1; }
  done
  case "$arch" in amd64) rpmarch=x86_64 ;; arm64) rpmarch=aarch64 ;; esac
  nfpm package --config "$root/packaging/nfpm.yaml" --packager deb --target "$work/rystem-intelli_${version}-1_${arch}.deb"
  nfpm package --config "$root/packaging/nfpm.yaml" --packager rpm --target "$work/rystem-intelli-${version}-1.${rpmarch}.rpm"
done
# Only publish the generated files after all four builds succeed.
for artifact in "$work"/*.deb "$work"/*.rpm; do mv -- "$artifact" dist/; done
(cd dist && sha256sum "rystem-intelli_${version}-1_amd64.deb" "rystem-intelli_${version}-1_arm64.deb" "rystem-intelli-${version}-1.x86_64.rpm" "rystem-intelli-${version}-1.aarch64.rpm" > SHA256SUMS.packages)
