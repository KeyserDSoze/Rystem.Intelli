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
# Normalize pasted ASCII armor (CRLF, missing separator line, optional
# armor headers) without ever logging its body. GPG still validates packets/CRC.
if ! python3 - <<'PY' | gpg --batch --import > /dev/null 2>"$GNUPGHOME/import.log"
import os, re, sys, base64
value = os.environ["APT_GPG_PRIVATE_KEY"].strip()
if "\\n" in value:
    value = value.replace("\\r\\n", "\n").replace("\\n", "\n")
lines = [line.strip() for line in value.splitlines() if line.strip()]
begin = "-----BEGIN PGP PRIVATE KEY BLOCK-----"
end = "-----END PGP PRIVATE KEY BLOCK-----"
try:
    if lines[0] != begin or lines[-1] != end:
        raise ValueError()
    body = []
    checksum = None
    for line in lines[1:-1]:
        if not body and re.fullmatch(r"(?:Version|Comment|MessageID|Hash|Charset):.*", line):
            continue
        if re.fullmatch(r"=[A-Za-z0-9+/]{4}", line) and body and checksum is None:
            checksum = line
        elif checksum is None and re.fullmatch(r"[A-Za-z0-9+/]+={0,2}", line):
            body.append(line)
        else:
            raise ValueError()
    raw = base64.b64decode("".join(body), validate=True)
    if not raw:
        raise ValueError()
    encoded = base64.b64encode(raw).decode("ascii")
    print(begin + "\n")
    for pos in range(0, len(encoded), 64):
        print(encoded[pos:pos+64])
    if checksum:
        print(checksum)
    print(end)
except (ValueError, IndexError):
    sys.exit("Invalid private key armor; check the repository secret.")
PY
then
  echo 'Could not import the dedicated signing key; check APT_GPG_PRIVATE_KEY.' >&2
  exit 1
fi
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
