#!/usr/bin/env bash
# Disposable containers only. Never install packages into a developer's host.
set -euo pipefail
cd "$(dirname "$0")/.."
version="${1:-}"
[[ $# == 1 && "$version" =~ ^0\.0\.(0|[1-9][0-9]{0,8})$ ]] || { echo "Usage: bash scripts/smoke-package-install.sh 0.0.N" >&2; exit 2; }
case "$(uname -m)" in x86_64) debarch=amd64; rpmarch=x86_64 ;; aarch64|arm64) debarch=arm64; rpmarch=aarch64 ;; *) exit 1 ;; esac
# The packages have already been checked by smoke-packages.sh. A local file is
# used rather than configuring an unsigned repository or bypassing verification.
docker run --rm -v "$PWD/dist:/packages:ro" -e PACKAGE_VERSION="$version" -e PACKAGE_ARCH="$debarch" ubuntu:24.04 bash -euc '
  apt-get update -q
  apt-get install -y "/packages/rystem-intelli_${PACKAGE_VERSION}-1_${PACKAGE_ARCH}.deb"
  test "$(stat -c %u /usr/bin/intelli)" = 0
  test "$(runuser -u nobody -- /usr/bin/intelli --version)" = "$PACKAGE_VERSION"
  test "$(runuser -u nobody -- /usr/bin/rystem --version)" = "$PACKAGE_VERSION"
  test -x /usr/bin/intelli-setup-runtime
  apt-get remove -y rystem-intelli
  test ! -e /usr/bin/intelli && test ! -L /usr/bin/rystem && test ! -e /usr/bin/intelli-setup-runtime
'
docker run --rm -v "$PWD/dist:/packages:ro" -e PACKAGE_VERSION="$version" -e PACKAGE_ARCH="$rpmarch" fedora:44 bash -euc '
  # runuser is a test-only dependency missing from the minimal Fedora image.
  dnf install -y util-linux
  dnf install -y "/packages/rystem-intelli-${PACKAGE_VERSION}-1.${PACKAGE_ARCH}.rpm"
  test "$(stat -c %u /usr/bin/intelli)" = 0
  test "$(runuser -u nobody -- /usr/bin/intelli --version)" = "$PACKAGE_VERSION"
  test "$(runuser -u nobody -- /usr/bin/rystem --version)" = "$PACKAGE_VERSION"
  test -x /usr/bin/intelli-setup-runtime
  dnf remove -y rystem-intelli
  test ! -e /usr/bin/intelli && test ! -L /usr/bin/rystem && test ! -e /usr/bin/intelli-setup-runtime
'
echo 'Native Debian/RPM install, both commands and removal verified in disposable containers.'
