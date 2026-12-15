# 0003 — Self-update from GitHub Releases

Status: accepted (#9).

Use an explicit CLI command, no model or arbitrary shell. Select the greatest numeric published version, including prereleases but not drafts, because this project publishes experimental versions. Never downgrade. Match the fixed official archive and SHA256SUMS naming, allow only HTTPS GitHub download redirects, enforce bounded downloads/expansion, verify SHA-256 and ELF architecture, and stage only intelli in the installed executable directory before atomic rename. Require a user-owned executable, no sudo. Preserve models/settings. Checksum is integrity against corruption, not an independent publisher signature. Network failure leaves the existing binary unchanged. A lock avoids concurrent replacement; stale lock recovery is manual. Actual release download tests complement mocked tests.
