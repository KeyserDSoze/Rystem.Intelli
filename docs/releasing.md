# Releasing

Use Actions > Build checkpoint for an explicit build, or update .github/build-checkpoint.txt on main. Use Actions > Publish versioned release on main, or explicitly update .github/release-checkpoint.txt, to test, compile and publish Linux amd64/arm64 archives and SHA256SUMS. The workflow derives the next patch from the highest v0.0.N tag, initially v0.0.1, and injects it into the executable. Ordinary main pushes do not publish. The VERSION file is the development baseline, not the release counter. Releases are marked experimental until real Ubuntu/model acceptance is recorded. An existing tag consumes its number; inspect failed releases before rerunning. The runtime and model are not bundled.

Users of v0.0.3 or later can use intelli update. Earlier releases require one manual bootstrap upgrade. Release selection is numeric and includes published prereleases because GitHub's latest endpoint excludes them. Do not remove historical assets needed by clients; maintain archive and checksum names.

Release candidates also exercise the self-updater against a real previously published release in a temporary directory, before publishing the next tag.

Release archives include setup-runtime.sh. The optional install.sh --with-runtime downloads the pinned CPU runtime; bootstrap.sh VERSION --with-runtime does the same from the checkout. install.sh, bootstrap.sh and get-intelli.sh also create the `rystem` alias without replacing a foreign file, and `intelli update` (v0.0.11+) ensures it after updating. Runtime weights and models remain separate from the CLI archive.

Standalone scripts/get-intelli.sh installs the latest numeric published release or an explicit tag (v0.0.5+), verifies checksums, and invokes the packaged runtime installer. Optional --deps and --setup are explicit. Existing installations use intelli update.

Fixed recipes pin application versions independently of the CLI. Update pins deliberately with upstream verification and rerun the recipe acceptance workflow.
