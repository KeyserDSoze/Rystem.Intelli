[object Object]

## npm and Snap packages (#28)

Every Linux release also creates a versioned `rystem-intelli-0.0.N.tgz` npm package archive. The npm package exposes `intelli` and `rystem`, and downloads the exact matching verified Linux archive on install. Its first publication must be done once by the package owner from a logged-in npm client; after that, configure npm Trusted Publishing for `.github/workflows/publish-npm.yml` and publish later releases from Actions. See [npm and Snap distribution](npm-snap.md).

The separate Snap workflow builds AMD64 and ARM64 packages for a selected published release. The Snap package uses classic confinement, so Canonical Store approval is required before upload. Once approved, add the restricted `SNAPCRAFT_STORE_CREDENTIALS` repository secret to publish to `edge`. These workflows do not block the existing release or APT publishing.

Release candidates also exercise the self-updater against a real previously published release in a temporary directory, before publishing the next tag.

Release archives include setup-runtime.sh. The optional install.sh --with-runtime downloads the pinned CPU runtime; bootstrap.sh VERSION --with-runtime does the same from the checkout. install.sh, bootstrap.sh and get-intelli.sh also create the `rystem` alias without replacing a foreign file, and `intelli update` (v0.0.11+) ensures it after updating. Runtime weights and models remain separate from the CLI archive.

Standalone scripts/get-intelli.sh installs the latest numeric published release or an explicit tag (v0.0.5+), verifies checksums, and invokes the packaged runtime installer. Optional --deps and --setup are explicit. Existing installations use intelli update.

Fixed recipes pin application versions independently of the CLI. Update pins deliberately with upstream verification and rerun the recipe acceptance workflow.

Windows ZIPs (WSL launcher only, #29) are built by scripts/build.sh and
published beside the Linux archives. The `Build or publish Chocolatey package`
workflow builds a package from a published release; `publish` defaults to false
and `CHOCOLATEY_API_KEY` is read only in that step. WinGet manifests come from
scripts/generate-winget-manifest.ps1 and need an explicit, approved license
value; no PR to microsoft/winget-pkgs before real Windows+WSL acceptance.
