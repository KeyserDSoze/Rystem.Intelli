# Native Linux packages (experimental)

The release workflow builds `rystem-intelli` DEB and RPM packages for amd64/x86_64 and arm64/aarch64 from the same binaries in the versioned release archives. Packages install `/usr/bin/intelli`, `/usr/bin/rystem` (alias), `/usr/bin/intelli-setup-runtime` and the README. No maintainer scripts, network downloads, services, model weights, or home-directory changes during package installation. Do not run Intelli or the runtime installer with sudo.

## Install a package from GitHub Releases

1. Open [GitHub Releases](https://github.com/KeyserDSoze/Rystem.Intelli/releases) and choose a release containing native packages (older releases only have tarballs).
2. Download `SHA256SUMS.packages` and the matching file from that same release:
   - Ubuntu/Debian: `rystem-intelli_VERSION-1_ARCH.deb` (e.g. `rystem-intelli_0.0.13-1_amd64.deb`; architectures: `amd64`, `arm64`).
   - Fedora/RPM-based systems: `rystem-intelli-VERSION-1.ARCH.rpm` (`x86_64`, `aarch64`). Fedora CLI/package smoke checks are distinct from inference support; RHEL/openSUSE are not certified.
3. In the directory containing the downloaded files, verify the checksums:

   ```bash
   sha256sum --ignore-missing --strict -c SHA256SUMS.packages
   ```

   Check that the selected package is reported OK. This is integrity verification against the same GitHub release, not independent package signing.
4. Install the exact downloaded filename. Example paths for version 0.0.13 (replace with your actual published version and architecture):

   ```bash
   # Ubuntu/Debian
   sudo apt install ./rystem-intelli_0.0.13-1_amd64.deb

   # Fedora
   sudo dnf install ./rystem-intelli-0.0.13-1.x86_64.rpm
   ```

   Run the appropriate command for your distribution, then as a normal user:

   ```bash
   intelli --version
   rystem --version
   intelli doctor
   ```

## Optional local inference

The CLI can run model-free diagnostics without llama.cpp. Ubuntu 24.04 is the validated starting point for the pinned CPU runtime. Install the required shared libraries explicitly, run the packaged installer **as a normal user**, and add the user bin directory to PATH if needed:

```bash
sudo apt install libgomp1 libssl3t64
intelli-setup-runtime
export PATH="$PATH:$HOME/.local/bin"
intelli setup
intelli --dry-run "Show me the available disk space"
```

The runtime helper keeps the same pinned upstream archive and checksum as the standalone installer, refuses root, and preserves existing llama-server installations. Models are downloaded only after the user selects/confirms one. On RPM-based or other Linux distributions, supply a compatible llama.cpp CPU build in PATH; the upstream Ubuntu runtime archive may not work. The native package alone does not certify local inference on Fedora, RHEL, Debian, or WSL.

## Updates and removal

Native packages own `/usr/bin/intelli` and `/usr/bin/rystem`. Do not use `intelli update` for these installations (the current updater refuses non-user-owned executables). Download the newer package, verify its checksum, and use the same local `apt install ./...deb` or `dnf install ./...rpm` command. Remove using `sudo apt remove rystem-intelli` or `sudo dnf remove rystem-intelli`. User settings, caches, downloaded models and runtimes remain untouched by the package manager.

If switching from the standalone installer, check `type -a intelli rystem` and `command -v intelli`. A previous `~/.local/bin/intelli` or alias may take precedence. Review and remove or move only the earlier user-owned Intelli CLI/alias if desired; do not delete the runtime/model directories. Use `/usr/bin/intelli --version` to check the packaged binary directly. The package does not touch the previous installation.

## Future public APT repository

A `.deb` attached to a GitHub Release is a local installable file, not an APT repository. To make `sudo apt install rystem-intelli` and normal `apt upgrade` work after one-time enrollment, host the packages plus architecture-specific `Packages` indexes and signed `Release`/`InRelease` metadata on a public HTTPS endpoint (e.g. GitHub Pages or object storage). Use a dedicated signing key and distribute its public key with a verified fingerprint. Users add a deb822 `.sources` entry pointing at the endpoint with `Signed-By` scoped to that key, then run `sudo apt update` and `sudo apt install rystem-intelli`. Never use `trusted=yes` or disable apt-secure.

A repository can publish only versions selected for a channel, e.g. experimental versus stable. Keep signing keys in a protected GitHub environment secret or external signing service; don't commit private keys. Build and verify the four packages before updating any repository. Preserve prior package/index integrity and publish metadata atomically. See [APT archive authentication](https://manpages.debian.org/testing/apt/apt-secure.8.en.html). No public APT or DNF repository is configured by this change; native packages are downloadable release assets.

The source repository currently has no declared license. The RPM metadata uses `NOASSERTION`, not an invented open-source license. The owner should choose and add an explicit license before wider redistribution or submission to distribution archives.
