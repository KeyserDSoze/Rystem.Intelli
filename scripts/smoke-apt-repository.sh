#!/usr/bin/env bash
# Test exclusively inside a fresh container; no host APT configuration changes.
set -euo pipefail
[[ $# == 3 ]] || { echo 'Usage: smoke-apt-repository.sh SITE_DIRECTORY_OR_HTTPS_URL VERSION FINGERPRINT' >&2; exit 2; }
source="$1"
version="$2"
fingerprint="$3"
[[ "$version" =~ ^0\.0\.[0-9]+$ && "$fingerprint" =~ ^[0-9A-F]{40}$ ]]
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
chmod 755 "$work"
mounts=()
if [[ "$source" == https://* ]]; then
  [[ "$source" == https://keyserdsoze.github.io/Rystem.Intelli/apt/ ]]
  # Allow Pages/CDN propagation, but never accept a different signing key.
  for attempt in 1 2 3 4 5 6; do
    if curl --proto '=https' -fsS --max-time 30 "$source/latest-version.txt" -o "$work/version" &&
       [[ "$(cat "$work/version")" == "$version" ]] &&
       curl --proto '=https' -fsS --max-time 30 "$source/public-key.asc" -o "$work/key.asc"; then
      break
    fi
    [[ "$attempt" != 6 ]] || { echo 'Pages did not serve expected version' >&2; exit 1; }
    sleep 10
  done
else
  source="$(realpath "$source")"
  mounts=(-v "$source/apt:/repo:ro")
  cp "$source/apt/public-key.asc" "$work/key.asc"
  source=file:/repo
fi
actual="$(gpg --batch --show-keys --with-colons "$work/key.asc" | awk -F: '$1=="pub"{primary=1;next} primary && $1=="fpr"{print $10;primary=0}')"
[[ "$actual" == "$fingerprint" ]]
chmod 644 "$work/key.asc"
docker run --rm "${mounts[@]}" -v "$work:/keys:ro" \
  -e APT_REPO="$source" -e PACKAGE_VERSION="$version" ubuntu:24.04 bash -euc '
    apt-get update -q
    apt-get install -y ca-certificates curl
    install -d -m 0755 /etc/apt/keyrings
    install -m 0644 /keys/key.asc /etc/apt/keyrings/rystem-intelli.asc
    printf "Types: deb\nURIs: %s\nSuites: experimental\nComponents: main\nArchitectures: %s\nSigned-By: /etc/apt/keyrings/rystem-intelli.asc\n" "$APT_REPO" "$(dpkg --print-architecture)" > /etc/apt/sources.list.d/rystem-intelli.sources
    apt-get -o APT::Update::Error-Mode=any update
    test "$(apt-cache policy rystem-intelli | awk "/Candidate:/{print \$2}")" = "$PACKAGE_VERSION-1"
    apt-cache policy rystem-intelli
    apt-get install -y rystem-intelli
    test "$(dpkg-query -W -f="\${Version}" rystem-intelli)" = "$PACKAGE_VERSION-1"
    test "$(runuser -u nobody -- /usr/bin/intelli --version)" = "$PACKAGE_VERSION"
    test "$(runuser -u nobody -- /usr/bin/rystem --version)" = "$PACKAGE_VERSION"
    test -x /usr/bin/intelli-setup-runtime
    apt-get remove -y rystem-intelli
    test ! -e /usr/bin/intelli && test ! -L /usr/bin/rystem
  '
echo "Signed APT install, both commands and removal verified for $(uname -m) at $source."
