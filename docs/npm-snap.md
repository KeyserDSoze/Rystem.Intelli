# npm and Snap distribution

These channels wrap the existing Linux release binaries. They do not bundle the local llama.cpp runtime or model weights. Both AMD64 and ARM64 are supported; Windows and macOS are not.

## npm

The `rystem-intelli` package exposes both `intelli` and `rystem` commands. It downloads the matching GitHub release archive on install and checks its SHA-256 against the release manifest.

Each GitHub release includes `rystem-intelli-0.0.N.tgz`. For the first publication, download that asset and publish it from a machine where the package owner is logged into npm:

```sh
npm publish rystem-intelli-0.0.N.tgz --access public
```

npm requires the package to exist before its trusted publisher can be configured. After that first publish, configure npm's trusted publisher for the exact workflow `.github/workflows/publish-npm.yml` in this repository. Then use Actions > Publish npm package and enter a published version. The workflow uses GitHub OIDC; no long-lived npm token is stored in GitHub. Run it within two days of setting up the publisher, since npm expires an unvalidated publisher configuration.

## Snap Store

The Snap package is named `rystem-intelli` and defines the `intelli` and `rystem` commands. Its confinement is `classic`, because the CLI needs to inspect and administer arbitrary host files and run reviewed host shell commands. Canonical must approve classic confinement for this snap before the Store will accept publication.

The workflow can build and save AMD64 and ARM64 snap artifacts without Store credentials. After the classic approval, create a restricted Store login for this package and the `edge` channel:

```sh
snapcraft export-login --snaps=rystem-intelli --channels=edge --acls package_access,package_push,package_update,package_release snapcraft-login.txt
```

Add the contents of `snapcraft-login.txt` as the GitHub Actions repository secret `SNAPCRAFT_STORE_CREDENTIALS`, then run Actions > Build and publish Snap with a published version. With the secret configured, the workflow uploads each architecture to the Store's `edge` channel. Test it there before promoting a revision to `candidate` or `stable`.

## Release flow

The release workflow creates the npm tarball alongside the existing Linux release assets. npm publication and Snap Store upload are separate manual workflows so an account setup or Store review cannot fail or block the existing GitHub, DEB/RPM and APT release. Snap workflows always build artifacts; Store publication is skipped when the Store credential secret is absent.

## Windows and macOS channels

- **Homebrew (macOS):** tap `KeyserDSoze/homebrew-tap`, formula generated from the published darwin archives by `scripts/generate-homebrew-formula.sh`. Live for 0.0.15 and checked on a real Mac in CI.
- **Windows script:** `scripts/install.ps1` installs the native zip for the current user and checks SHA-256. Checked on real Windows in CI for 0.0.15 (standard user, no Administrator).
- **WinGet:** PR microsoft/winget-pkgs#510736 is awaiting moderator review. Not available until merged.
- **Chocolatey:** package `rystem-intelli` 0.0.15 is in community moderation. Not installable until approved.

## npm status

`npm view rystem-intelli versions` lists 0.0.14 as the latest published version. 0.0.15 is not published yet: the publish workflow only stages it (`npm stage publish`), so the owner must approve it on npmjs.com. The npm package supports Linux, macOS and Windows: the installer downloads the matching release archive and checks its SHA-256. This was added after 0.0.15 was staged, so it ships with the next package version; the staged 0.0.15 is Linux-only. Verified on real runners against the published 0.0.15 archives (run 51085374381).

`publish-npm.yml` runs `npm stage publish`. Direct `npm publish` was tried and npm rejected it (403: *Direct trusted publishing cannot publish a dual-use security package*), because `package.json` declares `contentPolicy.class: dual-use`. Each version therefore waits in Staged Packages on npmjs.com until the owner approves it (2FA).
