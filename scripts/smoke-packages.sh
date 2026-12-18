#!/usr/bin/env bash
# Verify metadata and payloads of both architectures without installing anything.
set -euo pipefail
cd "$(dirname "$0")/.."
version="${1:-}"
[[ $# == 1 && "$version" =~ ^0\.0\.(0|[1-9][0-9]{0,8})$ ]] || { echo "Usage: bash scripts/smoke-packages.sh 0.0.N" >&2; exit 2; }
work="$(mktemp -d)"
trap 'rm -rf -- "$work"' EXIT
(cd dist && sha256sum --strict -c SHA256SUMS && sha256sum --strict -c SHA256SUMS.packages)
for arch in amd64 arm64; do
  case "$arch" in amd64) rpmarch=x86_64 ;; arm64) rpmarch=aarch64 ;; esac
  deb="$PWD/dist/rystem-intelli_${version}-1_${arch}.deb"
  rpm="$PWD/dist/rystem-intelli-${version}-1.${rpmarch}.rpm"
  test "$(dpkg-deb -f "$deb" Package)" = rystem-intelli
  test "$(dpkg-deb -f "$deb" Version)" = "$version-1"
  test "$(dpkg-deb -f "$deb" Architecture)" = "$arch"
  test "$(rpm -qp --qf '%{NAME} %{VERSION} %{RELEASE} %{ARCH}' "$rpm")" = "rystem-intelli $version 1 $rpmarch"
  mkdir "$work/$arch" "$work/$arch/archive" "$work/$arch/deb" "$work/$arch/rpm"
  tar -xzf "dist/intelli-$version-linux-$arch.tar.gz" -C "$work/$arch/archive" intelli setup-runtime.sh README.md
  dpkg-deb -x "$deb" "$work/$arch/deb"
  dpkg-deb -e "$deb" "$work/$arch/control"
  for script in preinst postinst prerm postrm; do test ! -e "$work/$arch/control/$script"; done
  test -z "$(rpm -qp --scripts "$rpm")"
  (cd "$work/$arch/rpm" && rpm2cpio "$rpm" | cpio -id --quiet --no-absolute-filenames)
  for format in deb rpm; do
    payload="$work/$arch/$format"
    test -x "$payload/usr/bin/intelli"
    test -x "$payload/usr/bin/intelli-setup-runtime"
    test "$(readlink "$payload/usr/bin/rystem")" = /usr/bin/intelli
    cmp "$payload/usr/bin/intelli" "$work/$arch/archive/intelli"
    cmp "$payload/usr/bin/intelli-setup-runtime" "$work/$arch/archive/setup-runtime.sh"
    cmp "$payload/usr/share/doc/rystem-intelli/README.md" "$work/$arch/archive/README.md"
  done
done
# Only execute the runner architecture; the other payload was compared byte for byte.
case "$(uname -m)" in x86_64) native=amd64 ;; aarch64|arm64) native=arm64 ;; *) exit 1 ;; esac
for format in deb rpm; do
  test "$("$work/$native/$format/usr/bin/intelli" --version)" = "$version"
done
echo 'DEB/RPM metadata, payloads, aliases, checksums and native versions verified.'
