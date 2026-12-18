# 0012 — Native Linux package distribution

Status: experimental candidate (#26, parent #6), pending CI acceptance.

Keep the Go CLI archives, numeric release version, explicit release checkpoint and existing SHA256SUMS contract. Repackage the exact archive contents with a pinned nFPM tool into DEB/RPM for both Linux architectures; publish their own checksum manifest. The distinct package name is rystem-intelli; both command names remain available. Package files are system-owned, and package managers, not the user-owned self-updater, manage upgrades. No post-install network, sudo escalation, service startup or per-user data writes. Provide the existing user-run pinned runtime installer as intelli-setup-runtime and keep model selection explicit. Distribution package smoke checks are not inference acceptance. A signed APT repository can be added separately; no signing key or license is invented.
