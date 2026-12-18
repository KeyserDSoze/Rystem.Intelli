[object Object]

## npm and Snap packages (#28)

Every Linux release also creates a versioned `rystem-intelli-0.0.N.tgz` npm package archive. The npm package exposes `intelli` and `rystem`, and downloads the exact matching verified Linux archive on install. Its first publication must be done once by the package owner from a logged-in npm client; after that, configure npm Trusted Publishing for `.github/workflows/publish-npm.yml` and publish later releases from Actions. See [npm and Snap distribution](npm-snap.md).

The separate Snap workflow builds AMD64 and ARM64 packages for a selected published release. The Snap package uses classic confinement, so Canonical Store approval is required before upload. Once approved, add the restricted `SNAPCRAFT_STORE_CREDENTIALS` repository secret to publish to `edge`. These workflows do not block the existing release or APT publishing.
