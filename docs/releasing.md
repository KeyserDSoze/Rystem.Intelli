# Releasing

Use Actions > Build checkpoint for an explicit build, or update .github/build-checkpoint.txt on main. Use Actions > Publish versioned release on main, or explicitly update .github/release-checkpoint.txt, to test, compile and publish Linux amd64/arm64 archives and SHA256SUMS. The workflow derives the next patch from the highest v0.0.N tag, initially v0.0.1, and injects it into the executable. Ordinary main pushes do not publish. The VERSION file is the development baseline, not the release counter. Releases are marked experimental until real Ubuntu/model acceptance is recorded. An existing tag consumes its number; inspect failed releases before rerunning. The runtime and model are not bundled.

Users of v0.0.3 or later can use intelli update. Earlier releases require one manual bootstrap upgrade. Release selection is numeric and includes published prereleases because GitHub's latest endpoint excludes them. Do not remove historical assets needed by clients; maintain archive and checksum names.

Release candidates also exercise the self-updater against a real previously published release in a temporary directory, before publishing the next tag.

Release archives include setup-runtime.sh. The optional install.sh --with-runtime downloads the pinned CPU runtime; bootstrap.sh VERSION --with-runtime does the same from the checkout. install.sh, bootstrap.sh and get-intelli.sh also create the `rystem` alias without replacing a foreign file, and `intelli update` (v0.0.11+) ensures it after updating. Runtime weights and models remain separate from the CLI archive.

Standalone scripts/get-intelli.sh installs the latest numeric published release or an explicit tag (v0.0.5+), verifies checksums, and invokes the packaged runtime installer. Optional --deps and --setup are explicit. Existing installations use intelli update.

Fixed recipes pin application versions independently of the CLI. Update pins deliberately with upstream verification and rerun the recipe acceptance workflow.

## Native DEB/RPM assets (#26)

The same release job packages the checked Linux tarballs with nFPM pinned at
v2.49.2 and uploads four system packages plus SHA256SUMS.packages alongside
the unchanged archive assets and SHA256SUMS. Both package formats are checked
for architectures, metadata, exact payloads, executable modes, the alias,
no maintainer scripts and native binary version; a disposable Ubuntu/Fedora
container install/remove smoke runs before publishing on the release runner.
The separate Linux package checkpoint workflow exercises package builds and
install/remove on native amd64 and arm64 runners without publishing.
Dispatch it manually or explicitly change .github/package-checkpoint.txt.
No ordinary push publishes packages. See [native Linux packages](linux-packages.md).

The packages are experimental, including the RPM package; this does not
certify model or runtime support on additional distros. The signed experimental APT Pages workflow (#27) runs after the successful release job, or independently via Actions > Publish signed APT repository / explicit .github/apt-checkpoint.txt. It also refreshes signed metadata weekly. A failed Pages job does not undo a published GitHub release; rerun the APT workflow after fixing the error, rather than consuming another version. See [APT repository maintenance](apt-repository.md).
