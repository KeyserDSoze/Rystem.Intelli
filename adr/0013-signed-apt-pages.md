# 0013 — Signed APT channel on GitHub Pages

Status: experimental, accepted for v0.0.13 (#27, parent #6; checkpoint 50277962088).

Reuse the published, checksum-verified DEBs rather than rebuilding the CLI.
Keep numeric experimental releases from v0.0.13 onward and per-architecture
indexes; sign Release/InRelease with a dedicated owner-provided key. The
private key and passphrase are scoped to the signing step; only public
artifacts are uploaded. Require native APT smoke on the generated tree and
public HTTPS APT smokes on native AMD64 and ARM64 after an explicit Pages
deployment. The same reusable workflow follows successful releases;
ordinary main pushes do not publish. Refresh signed metadata weekly.
The archive is experimental, no license or stable channel is inferred.
RPM publication and standalone installer contracts remain unchanged.
