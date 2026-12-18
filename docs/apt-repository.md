# Signed public APT repository (experimental)

The APT channel is hosted at https://keyserdsoze.github.io/Rystem.Intelli/apt/
and distributes the same DEBs as GitHub Releases (AMD64 and ARM64). It is
not an Ubuntu PPA, a stable channel or a certification of local inference.
See the [deployment workflow](https://github.com/KeyserDSoze/Rystem.Intelli/actions/workflows/apt-pages.yml)
The initial [deployment and both live architecture checks](https://github.com/KeyserDSoze/Rystem.Intelli/actions/runs/50277962088) succeeded for v0.0.13.

## Enroll once on Ubuntu or Debian

Install curl, CA certificates and GnuPG:

```bash
sudo apt update
sudo apt install -y curl ca-certificates gnupg
curl -fsSLo rystem-intelli.asc https://keyserdsoze.github.io/Rystem.Intelli/apt/public-key.asc
gpg --show-keys --with-fingerprint rystem-intelli.asc
```

The initial deployment verified this public signing fingerprint:

`0D81D2CD4FC87C7E8350641097666B767B93B805`

Compare the full displayed fingerprint with this value and the maintainer's independently
confirmed fingerprint before trusting this key. The site's fingerprint.txt
is a convenience, not an independent trust channel. Do not install a key if
it does not match. After verification:

```bash
sudo install -d -m 0755 /etc/apt/keyrings
sudo install -m 0644 rystem-intelli.asc /etc/apt/keyrings/rystem-intelli.asc
sudo tee /etc/apt/sources.list.d/rystem-intelli.sources >/dev/null <<EOF
Types: deb
URIs: https://keyserdsoze.github.io/Rystem.Intelli/apt/
Suites: experimental
Components: main
Architectures: $(dpkg --print-architecture)
Signed-By: /etc/apt/keyrings/rystem-intelli.asc
EOF
sudo apt update
sudo apt install rystem-intelli
intelli --version
rystem --version
```

Only amd64 and arm64 are supported by this archive. Never bypass signature
verification or use trusted=yes. APT verifies signed release metadata, the
index hashes and the DEB hashes; individual DEBs are not separately signed.
See [APT archive authentication](https://manpages.debian.org/testing/apt/apt-secure.8.en.html).

## Upgrade and remove

```bash
sudo apt update
sudo apt install --only-upgrade rystem-intelli
```

Regular `apt upgrade` also handles the package. Use the package manager,
not `intelli update`. For older user-owned installs, check `type -a intelli rystem`
as described in [native packages](linux-packages.md). Remove using
`sudo apt remove rystem-intelli`. To stop following this channel, remove
only /etc/apt/sources.list.d/rystem-intelli.sources and
/etc/apt/keyrings/rystem-intelli.asc, then run apt update.

For Ubuntu 24.04 runtime setup, as a normal user except APT:

```bash
sudo apt install libgomp1 libssl3t64
intelli-setup-runtime
export PATH="$PATH:$HOME/.local/bin"
intelli setup
```

## Maintenance

In Settings > Pages select GitHub Actions. Restrict the github-pages
deployment environment to main. Store the dedicated armored private key
and its passphrase as repository secrets APT_GPG_PRIVATE_KEY and
APT_GPG_PASSPHRASE. Never paste either into logs, chat or commits.
Optionally set repository variable APT_GPG_FINGERPRINT to the full
independently verified uppercase primary key fingerprint to reject
accidental key changes. Save an offline backup and revocation certificate.
The workflow exports only the public key in its Pages artifact, uses a
temporary isolated GPG home and passes the passphrase by stdin. An expired
or unusable key fails publication; renew or plan a coordinated rotation
before expiry, and have clients explicitly verify and install the new key.

Run Actions > Publish signed APT repository on main, or explicitly change
.github/apt-checkpoint.txt. The release workflow calls this same workflow
only after successful publication. It enumerates numeric published releases
from v0.0.13 onward (including prereleases, excluding drafts), verifies each
DEB against SHA256SUMS.packages and checks package name/version/architecture.
All historical packages in that range are retained; missing assets or a
size budget breach fail the build rather than silently dropping packages.
Never replace release assets in place. The archive is rebuilt and deployed
as a complete static Pages artifact. GitHub Pages has storage and traffic
limits; plan migration before the 850 MB internal budget. Transient CDN
metadata mismatch during deployment may require a later apt update.
The workflow refreshes 30-day signed metadata weekly (scheduled Actions
can be delayed or disabled on inactive repositories). If metadata expires,
run the workflow again rather than disabling expiry verification.
Direct RPM downloads remain available; no DNF repository is configured.

The local signed APT install smoke is a gate before deployment. Post-deploy
jobs use actual public HTTPS on native AMD64 and ARM64 Ubuntu 24.04 runners.
Test results do not certify every Debian version, WSL or model inference.
