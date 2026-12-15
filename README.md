# Rystem.Intelli

Experimental local-first Linux administration agent. Ubuntu first; other distributions are planned. Do not run on production systems until real acceptance tests pass.

## Usage

Install a CPU build of [llama.cpp](https://github.com/ggml-org/llama.cpp) exposing llama-server on PATH. Download the matching release archive and SHA256SUMS, verify the archive, extract it, run bash install.sh, and ensure ~/.local/bin is on PATH. Alternatively, review and run scripts/bootstrap.sh v0.0.3 to download and verify the experimental release archive. From source use go build -o intelli ./src/Applications/Intelli.Cli.

    intelli update --check
    intelli update
    intelli doctor
    intelli doctor "Install Node.js"
    intelli setup
    intelli --dry-run "Install Node.js and configure an OpenChamber service"
    intelli "Install Node.js and configure an OpenChamber service"
    intelli --man systemctl "Diagnose my service"
    intelli --web "Ubuntu OpenChamber official installation" "Install OpenChamber"

Setup offers NL2SH 1.5B and experimental Qwen2.5-Coder 0.5B. Model files are cached by llama.cpp. No cloud inference. Initial model download needs Internet; search is optional (BRAVE_SEARCH_API_KEY) and requires explicit query approval. The agent can request local manuals, approved Brave searches, and approved HTTPS fetches from a fixed official-documentation host allowlist during planning and repair (three research calls max). Search supplies snippets, and HTML retrieval extracts bounded plain text; these are not guaranteed complete or accurate.

Every proposal (including research and repair turns) receives a fresh local machine summary: OS/kernel/architecture, sampled CPU usage/load, RAM/swap, root disk, package managers, installed package count and goal-relevant versions, and executable availability. The summary is bounded and not a complete inventory. Unknown metrics stay unknown; CPU/memory may reflect the host in containers. `intelli doctor [goal]` displays the same context without starting a model. No hostnames, user names, environment dumps, or private paths are collected. External searches still require explicit query approval.

Every generated execution and verification script requires user review. The shell is not sandboxed. Never run Intelli as root; sudo prompts are native. Repair attempts are bounded; partial changes may remain. An OK requires the execution and verification exit codes plus explicit user confirmation. Neither a small model nor syntax checks can guarantee safety.

## Development

Follow AGENTS.md, adr/ and docs/. Work directly on main, tracked by [issues](https://github.com/KeyserDSoze/Rystem.Intelli/issues). Go 1.23+. Run go test ./... and go vet ./.... Use scripts/build.sh to produce Linux amd64/arm64 archives. See docs/testing.md for acceptance requirements.

## Updates

From v0.0.3, `intelli update` upgrades the running user-owned executable from the highest numeric published GitHub release, including experimental prereleases. `intelli update --check` only checks availability. It does not load AI or alter models and settings. HTTPS downloads are restricted to official GitHub endpoints; the archive SHA-256 is checked against the release checksum and its executable architecture is validated before same-directory atomic replacement. Checksums are not independent signatures. No sudo or downgrade. For v0.0.1/v0.0.2, or a root-owned installation, use the appropriate installer instead. If a crashed update leaves an update-lock directory, remove it only after confirming no update is running. Internet access is necessary for update commands.

The update command normally needs no GitHub account or token. If GitHub's anonymous API limit or access policy returns HTTP 403/429, retry later or set an optional read-only `INTELLI_GITHUB_TOKEN` for the release-list request. It is not sent to archive download endpoints or the model.
