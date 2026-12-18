#!/usr/bin/env bash
# Only this step receives the signing secrets. Never trace it or persist GNUPGHOME.
set -euo pipefail
umask 077
site="$(realpath "$1")"
: "${APT_GPG_PRIVATE_KEY:?Missing APT_GPG_PRIVATE_KEY}"
: "${APT_GPG_PASSPHRASE:?Missing APT_GPG_PASSPHRASE}"
export GNUPGHOME
GNUPGHOME="$(mktemp -d)"
trap 'gpgconf --kill gpg-agent || true; rm -rf "$GNUPGHOME"' EXIT
printf '%s\n' "$APT_GPG_PRIVATE_KEY" | gpg --batch --import >/dev/null
unset APT_GPG_PRIVATE_KEY
fingerprint="$(gpg --batch --with-colons --list-secret-keys | awk -F: '$1=="sec"{primary=1;next} primary && $1=="fpr"{print $10;primary=0}')"
[[ "$fingerprint" =~ ^[0-9A-F]{40}$ ]]
if [[ -n "${APT_GPG_FINGERPRINT:-}" && "$fingerprint" != "$APT_GPG_FINGERPRINT" ]]; then
  echo 'Signing key differs from configured fingerprint; refusing publication.' >&2
  exit 1
fi
cd "$site/apt"
gpg --batch --armor --export "$fingerprint" > public-key.asc
gpg --batch --export "$fingerprint" > "$GNUPGHOME/public.gpg"
printf '%s\n' "$fingerprint" > fingerprint.txt
cd dists/experimental
printf '%s\n' "$APT_GPG_PASSPHRASE" | gpg --batch --yes --pinentry-mode loopback --passphrase-fd 0 \
  --local-user "$fingerprint" --digest-algo SHA256 --armor --detach-sign --output Release.gpg Release
printf '%s\n' "$APT_GPG_PASSPHRASE" | gpg --batch --yes --pinentry-mode loopback --passphrase-fd 0 \
  --local-user "$fingerprint" --digest-algo SHA256 --clearsign --output InRelease Release
unset APT_GPG_PASSPHRASE
gpgv --keyring "$GNUPGHOME/public.gpg" Release.gpg Release
gpgv --keyring "$GNUPGHOME/public.gpg" InRelease
chmod a+r "$site/apt/public-key.asc" "$site/apt/fingerprint.txt" Release.gpg InRelease
echo "Verified both signatures with public key $fingerprint"
