# Rystem.Intelli

Experimental local-first Linux administration agent. Turn natural-language requests into automatically executed or interactively reviewed Bash scripts, use local machine context and research tools, and verify or repair the result. No cloud inference or GPU is required.

> **Native Windows and macOS (preview, unreleased):** the source tree builds native CLIs for Windows (PowerShell, cmd) and macOS (Zsh, Bash). `intelli setup` installs a pinned llama.cpp build and the model on those systems. These builds are not yet published in a release; see [ADR 0014](adr/0014-cross-platform.md) and [testing](docs/testing.md). Recipes, procedures and the sandbox remain Linux-only.

> **Experimental:** Ubuntu is the first target; Windows through Ubuntu on WSL 2 is a documented trial environment, not yet an end-to-end certified platform. Do not run generated scripts on production systems. Native Windows executables are not provided.

## Quick start

- [Ubuntu (native Linux)](#ubuntu-native-linux)
- [Windows (Ubuntu on WSL 2)](#windows-ubuntu-on-wsl-2)
- [Install the local AI runtime](#install-the-local-ai-runtime)
- [Choose a model and test Intelli](#choose-a-model-and-test-intelli)
- [Updates](#updates)
- [Troubleshooting](#troubleshooting)

### Requirements

Linux AMD64 (x86_64) or ARM64 (aarch64), a normal user account, Bash, Internet access for the initial download, and a CPU build of llama.cpp. Ubuntu 24.04 LTS is recommended for the first trial. A dedicated GPU, Python, Go and an API subscription are not required to run the released CLI. Allow several GB of free disk space for the runtime, build files and model; 4 GB of available RAM is a practical starting point, not a measured minimum. The runtime installer downloads a pinned official CPU build; the runtime and model weights are not embedded in the Intelli release.

## Native Linux packages (experimental)

Releases containing native packages offer DEB and RPM for both Linux
architectures. The package name is `rystem-intelli`; it provides both
`intelli` and `rystem`. Download the matching release asset and
`SHA256SUMS.packages`, verify the checksum, and install the local file
with APT or DNF. The packaged `intelli-setup-runtime` helper is run
separately as a normal user before `intelli setup` on Ubuntu 24.04.
Use package-manager upgrades instead of `intelli update` for these
system-owned installations. See [native Linux packages](docs/linux-packages.md)
for exact commands, migration, scope and limitations. Ubuntu/Debian users
can enroll the [signed experimental APT repository](docs/apt-repository.md)
after its successful deployment, then install and upgrade with APT.

## Install on Windows and macOS (native, experimental)

**Windows** (normal PowerShell, not Administrator; installs for the current user only):

```powershell
irm https://raw.githubusercontent.com/KeyserDSoze/Rystem.Intelli/main/scripts/install.ps1 | iex
```

Or, to choose the release and add the folder to PATH, download `scripts/install.ps1` and run `.\install.ps1 -Version 0.0.15 -AddToPath`. The script verifies the SHA-256 of the release archive before installing. Then run `intelli --version` and `intelli setup`.

**Windows (WinGet and Chocolatey):** submitted, not yet available. See [distribution status](docs/npm-snap.md#windows-and-macos-channels).

**macOS** (Homebrew):

```bash
brew install KeyserDSoze/tap/intelli
intelli --version
```

Both Windows and macOS builds are tested on real hosts in CI, but they are experimental. Recipes, procedures and the sandbox are Linux-only.

## Install with npm or Snap (experimental)

npm works on Linux, macOS and Windows (AMD64 or ARM64; Snap is Linux-only), once the package version you need is published on npm (`npm view rystem-intelli version` shows the latest one):

```bash
npm install --global rystem-intelli
intelli --version
```

Or install from the Snap Store:

```bash
sudo snap install rystem-intelli --classic --channel=edge
intelli --version
```

Both packages provide `intelli` and `rystem`; set up the local runtime and model separately with `intelli setup`. See [npm and Snap distribution](docs/npm-snap.md) for publication status and limitations.

## Quick installer (Ubuntu 24.04 / WSL 2)

Review and run the standalone installer, which chooses the highest numeric published release (including prereleases), verifies the checksum and installs the pinned CPU runtime. No clone is required. The optional --deps explicitly installs Ubuntu/Debian prerequisites via APT; --setup starts interactive model selection. Existing Intelli binaries are not overwritten.

```bash
sudo apt update && sudo apt install -y curl ca-certificates
curl -fsSLo get-intelli.sh https://raw.githubusercontent.com/KeyserDSoze/Rystem.Intelli/main/scripts/get-intelli.sh
bash get-intelli.sh --deps --setup
export PATH="$HOME/.local/bin:$PATH"
intelli --version
```

If the anonymous GitHub API refuses the release list, pass --version v0.0.12 (or another published release) to the installer. Read the script before running it. The model download requires network access.

`rystem` is a second name for the same program: the installers create `~/.local/bin/rystem -> intelli`, so `rystem "goal"`, `rystem setup` or `rystem update` behave exactly like the `intelli` equivalents. An unrelated existing `rystem` file is never replaced.

## Ubuntu (native Linux)

Run the following commands in an Ubuntu Bash terminal as a normal user. Only APT needs sudo.

### 1. Install prerequisites

```bash
sudo apt update
sudo apt install -y git curl ca-certificates libgomp1 libssl3t64
```

### 2. Install Intelli from GitHub Releases

See [published releases](https://github.com/KeyserDSoze/Rystem.Intelli/releases) for available versions. The following example installs v0.0.12 (which also creates the `rystem` command); run intelli update to obtain the most recent published version. The bootstrap script detects AMD64/ARM64, downloads the matching archive, verifies its SHA-256 checksum and installs the binary in your user's home directory.

```bash
cd ~
git clone https://github.com/KeyserDSoze/Rystem.Intelli.git
cd Rystem.Intelli
bash scripts/bootstrap.sh v0.0.12 --with-runtime

export PATH="$HOME/.local/bin:$PATH"
grep -qxF 'export PATH="$HOME/.local/bin:$PATH"' ~/.bashrc 2>/dev/null || \
  echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc

intelli --version
intelli update
intelli doctor
```

If you already cloned the repository, enter the existing checkout and use `git pull --ff-only` instead of cloning again. Before updating, the example version is `0.0.12`; after updating, use `intelli --version` (or `rystem --version`) to see the current release. The doctor command does not need the AI runtime.

The --with-runtime option installs the pinned CPU runtime if no existing llama-server is available. Continue with [Choose a model and test Intelli](#choose-a-model-and-test-intelli); see [Install the local AI runtime](#install-the-local-ai-runtime) if runtime installation failed.

## Windows (Ubuntu on WSL 2)

### 1. Enable WSL and install Ubuntu

On Windows 11 (or a supported Windows 10 version), open **PowerShell as Administrator**. List distributions if necessary and install Ubuntu 24.04:

```powershell
wsl --list --online
wsl --install -d Ubuntu-24.04
```

Restart Windows if prompted. Launch Ubuntu from the Start menu and complete the initial Linux username/password setup. If Ubuntu is already installed, do not reinstall it. Check the installed distribution name and WSL version in PowerShell:

```powershell
wsl --list --verbose
```

The Ubuntu distribution should report version 2. If it reports version 1, use `wsl --set-version Ubuntu-24.04 2` with the exact installed distribution name. To open Ubuntu from PowerShell:

```powershell
wsl -d Ubuntu-24.04
```

### 2. Install Intelli inside Ubuntu

**From this point, run Bash commands in the Ubuntu terminal, not PowerShell.** Follow [Ubuntu steps 1–2](#ubuntu-native-linux), then [Choose a model and test Intelli](#choose-a-model-and-test-intelli). The Linux binary and model run inside WSL; there is no separate Windows installer. Keep the source, runtime and model in the Linux home directory.

Once installed, you can invoke Intelli from PowerShell without opening a separate terminal:

```powershell
wsl -d Ubuntu-24.04 -- bash -lc '~/.local/bin/intelli doctor'
```

Use the actual distribution name from `wsl --list --verbose` if it differs.

### 3. WSL-specific considerations

- Intelli sees Linux/WSL resources rather than the full Windows host; WSL memory and CPU limits can affect inference.
- Before requesting a systemd service, check `ps -p 1 -o comm=` inside Ubuntu. If it is not systemd, follow [Microsoft's systemd configuration guide](https://learn.microsoft.com/windows/wsl/systemd) and restart WSL. Services do not automatically keep a WSL instance alive, and Linux service startup is not equivalent to Windows boot startup.
- WSL is not a security sandbox: scripts can access mounted Windows files such as `/mnt/c`. Use --steps to review generated scripts, and prefer an isolated test distro or VM.
- Official reference: [Install WSL](https://learn.microsoft.com/windows/wsl/install).

## Install the local AI runtime

The bootstrap --with-runtime option runs the pinned installer. To install it separately from the repository checkout:

```bash
bash scripts/setup-runtime.sh
export PATH="$HOME/.local/bin:$PATH"
llama-server --version
```

This installs official llama.cpp b13335 CPU archives for AMD64 or ARM64, verifies upstream SHA-256, preserves shared libraries and validates the executable before activating it. Existing llama-server installations are not overwritten. If the prebuilt binary is incompatible with your distribution, use the manual source-build fallback below. Ubuntu 24.04 AMD64 and ARM64 have passed runtime and basic inference acceptance; WSL and ARM64 OpenChamber service acceptance remain open.

For the source-build fallback (not needed for the prebuilt installer):

```bash
sudo apt install -y build-essential cmake pkg-config libssl-dev libcurl4-openssl-dev
cd ~
git clone --depth 1 https://github.com/ggml-org/llama.cpp.git
cd llama.cpp

cmake -B build -DCMAKE_BUILD_TYPE=Release -DBUILD_SHARED_LIBS=OFF -DLLAMA_OPENSSL=ON
cmake --build build --config Release --target llama-server -j 2

mkdir -p "$HOME/.local/bin"
install -m 755 build/bin/llama-server "$HOME/.local/bin/llama-server"
export PATH="$HOME/.local/bin:$PATH"

command -v llama-server
llama-server --version
```

The OpenSSL development package enables HTTPS support in current upstream builds. Older llama.cpp versions may use a different HTTP backend. See the [official CPU build instructions](https://github.com/ggml-org/llama.cpp/blob/master/docs/build.md#cpu-build). Upstream also publishes [prebuilt binaries](https://github.com/ggml-org/llama.cpp/releases); select a Linux CPU archive matching your architecture and retain any required shared libraries. The source-build example follows upstream and is not pinned to a validated runtime revision yet.

## Choose a model and test Intelli

```bash
intelli setup
```

Choose `1` for NL2SH 1.5B (default), `2` for Qwen2.5-Coder 0.5B (lower-memory), `3` for Qwen2.5-Coder 3B or `4` for Qwen2.5-Coder 7B (larger experimental profiles). Press Enter to confirm (`y` also works; `n` declines). The first run downloads GGUF weights through llama.cpp and caches them locally. Full generic-agent quality acceptance remains open. The 4 GB RAM starting point applies to small models, not the larger profiles.

Start with a read-only diagnostic and a dry run (the --steps flag is available from v0.0.4):

```bash
intelli doctor
intelli doctor "Install Node.js"
intelli --dry-run "Show me the available disk space"
intelli --steps "Show me the available disk space"
```

In guided mode, review each exact execution and verification script, and press Enter (or type `y`) to approve only if it matches the request; type `n` to decline. The final confirmation checks whether the observed result actually satisfies the goal. After this works, try a more involved request on a disposable test system:

```bash
intelli --dry-run "Install Node.js and configure an OpenChamber service"
intelli --steps "Install Node.js and verify its version"
```

## Execution modes (v0.0.4 and later)

```bash
intelli "Install Node.js and verify its version"
intelli --steps "Install Node.js and configure OpenChamber"
intelli --dry-run "Install Node.js and configure OpenChamber"
```

Automatic mode prints planned scripts, executes a small allowlist of read-only commands without per-step approval, asks before any other script, feeds failures back into the model, refreshes the machine state and runs generated verification. Guided mode explains each step in one short sentence, shows exact commands, asks before executing them, explains failures, asks whether to attempt repair, and approves each repair and verification separately. A declined step stops the run; earlier changes are not rolled back. Dry-run never executes generated shell scripts. External tool queries still require approval; native sudo may prompt (cached credentials may not). From v0.0.5 unrecognized or privileged scripts require exact approval even in automatic mode. This is a conservative allowlist, not a sandbox. Use --steps or --dry-run for untrusted or important systems. Prefer host-interpreted typed checks (command, package, service, user_service, file, nonempty_file, http_loopback, node_version); a generated shell verification exit of zero is not proof of actual success. Even typed checks only prove the selected conditions, not complete goal coverage. Releases through v0.0.3 use the previous always-confirm behavior.

## Local operations (v0.0.6)

```bash
intelli chat --steps
intelli chat --steps --session my-session
intelli history
intelli --record-details --steps "Show disk space"
intelli history RUN_ID
intelli --offline --dry-run "Show disk space"
intelli --no-history --dry-run "Show disk space"
intelli inspect processes
intelli inspect services
intelli inspect ports
intelli inspect containers
intelli inspect disks
intelli file write example.conf ./example.conf
intelli undo REVISION_ID
intelli --sandbox --steps "Try a shell command without host writes"
```

Chat retains a small previous-goal/status context in memory by default; --session NAME persists this bounded context locally, and /reset clears it. Each turn is a fresh goal and earlier context is not authorization. History stores private run metadata by default; --record-details opts in to local goal, executed commands and bounded output, which may contain secrets. Inspect with intelli history RUN_ID. Use --no-history to disable run logging. Named sessions and file backups are separate local storage. File revisions contain the previous managed file content and should be treated as sensitive. Managed-file writes are limited to Intelli's private XDG state directory; undo checks that the file has not changed since the revision. It cannot undo arbitrary shell operations, installations or systemd changes. Install bubblewrap separately (Ubuntu: sudo apt install bubblewrap) for experimental sandbox mode; a failed isolation probe stops execution, not a fallback. The sandbox has no host home or network, cannot install host packages, and is not a full security guarantee. Local inference and machine inspection still run outside it. --offline uses the cached model and disables the agent's external research tools; it does not prevent approved host Bash scripts from using the network. Sandbox also requires a cached model.

## Usage

```bash
intelli "Diagnose why nginx is not starting"
intelli --man systemctl "Diagnose my service"
intelli --web "Ubuntu OpenChamber official installation" "Install OpenChamber"
intelli --attempts 5 "Fix my application service"
```

Setup offers NL2SH 1.5B and Qwen2.5-Coder 0.5B, 3B and 7B. Model files are cached by llama.cpp. No cloud inference. Initial model download needs Internet; search is optional and requires explicit query approval. Brave is used when BRAVE_SEARCH_API_KEY is set; otherwise the best-effort DuckDuckGo HTML search returns public links and snippets, retrying the same approved query once on DuckDuckGo Lite when throttled, and may still fail if blocked or changed. The agent can request local manuals, approved searches, and approved HTTPS fetches from a fixed official-documentation host allowlist during planning and repair (three research calls max); search results mark the links it can fetch. Retrieved text is reduced to goal-relevant excerpts that keep their source line; it is not guaranteed complete or accurate. Flags must precede the goal (`intelli --dry-run "goal"`); a flag after the goal is rejected.

Every proposal (including research and repair turns) receives a fresh local machine summary: OS/kernel/architecture, sampled CPU usage/load, RAM/swap, root disk, package managers, installed package count and goal-relevant versions, and executable availability. The summary is bounded and not a complete inventory. Unknown metrics stay unknown; CPU/memory may reflect the host in containers; current cgroup v2 limits are included when available. `intelli doctor [goal]` displays the same context without starting a model. No hostnames, user names, environment dumps, or private paths are collected. External searches still require explicit query approval.

Guided mode requires user review of each execution and verification script. Automatic mode approves non-allowlisted scripts; the shell is not sandboxed. Never run Intelli as root; sudo prompts are native. Repair attempts are bounded; partial changes may remain. Automatic OK reports host checks passed; generated shell verification alone reports completion without independent proof. Guided mode additionally asks the user to confirm the goal. Selected conditions do not establish complete goal coverage. Neither a small model nor syntax checks can guarantee safety.

## Updates

From v0.0.3, `intelli update` upgrades the running user-owned executable from the highest numeric published GitHub release, including experimental prereleases. `intelli update --check` only checks availability. It does not load AI or alter models and settings. HTTPS downloads are restricted to official GitHub endpoints; the archive SHA-256 is checked against the release checksum and its executable architecture is validated before same-directory atomic replacement. Checksums are not independent signatures. No sudo or downgrade. For v0.0.1/v0.0.2, or a root-owned installation, use the appropriate installer instead. If a crashed update leaves an update-lock directory, remove it only after confirming no update is running. Internet access is necessary for update commands.

The update command normally needs no GitHub account or token. If GitHub's anonymous API limit or access policy returns HTTP 403/429, retry later or set an optional read-only `INTELLI_GITHUB_TOKEN` for the release-list request. It is not sent to archive download endpoints or the model.

```bash
intelli update --check
intelli update
intelli --version
```

## Troubleshooting

| Symptom | What to check |
| --- | --- |
| `intelli: command not found` | `export PATH="$HOME/.local/bin:$PATH"`; check `ls -l ~/.local/bin/intelli`. |
| `rystem: command not found` | Run `intelli update` (v0.0.11+ adds the alias) or `ln -s intelli ~/.local/bin/rystem` if that name is free. |
| `llama-server` missing | Install the Linux AI runtime and check `command -v llama-server`. |
| Model download or HTTPS error | Check network access, disk space, CA certificates and runtime HTTPS support. Retry `intelli setup`. |
| Runtime startup fails or is killed | Run `intelli doctor`; check available memory and try model 2. |
| Invalid AI response | Try a simpler prompt with `--dry-run` or switch models using `intelli setup`. |
| WSL systemd unavailable | Check PID 1 and follow the Microsoft systemd guide above. |
| Update API HTTP 403/429 | Retry later; see the optional token guidance above. |

Report reproducible errors through [GitHub Issues](https://github.com/KeyserDSoze/Rystem.Intelli/issues). Include Intelli and llama.cpp versions, Linux distro, architecture, selected model, and sanitized error output. Do not publish passwords, private logs, tokens or keys.

## Development

Follow AGENTS.md, adr/ and docs/. Work directly on main, tracked by [issues](https://github.com/KeyserDSoze/Rystem.Intelli/issues). Go 1.23+. Run go test ./... and go vet ./.... Use scripts/build.sh to produce Linux amd64/arm64 archives. See docs/testing.md for acceptance requirements. To build the CLI from source: `go build -o intelli ./src/Applications/Intelli.Cli` (add the second name with `ln -s intelli rystem` in the same directory).


### Plan preflight (v0.0.7)

Before running any step, Intelli checks the Bash syntax of the whole plan and rejects some known bad patterns, including direct download-to-shell pipelines and scoped npm packages passed to APT. Local-only OpenChamber service goals additionally require an explicit loopback bind, npm package installation and user-unit commands. These checks are deliberately narrow and not a shell security parser. Static application hints use the official documentation; the small models may still fail complex planning and Intelli stops rather than pretending success. Typed checks can verify a user service, minimum Node.js version and loopback HTTP status.

## Fixed application recipes (v0.0.8)

```bash
intelli recipe list
intelli recipe --dry-run openchamber-service
intelli recipe --steps openchamber-service
intelli recipe node
```

Explicit recipes do not load a model. They show the entire fixed plan; mutating recipes require one approval (or per-step approval with --steps), while the fixed diagnostic recipes may run unattended. Node 24.24.0 uses official pinned SHA-256 archives in a private directory; OpenChamber 2.10.1 is installed with npm in a separate private prefix. No system Node is overwritten. The service recipe requires a working user systemd manager, a free loopback port 3000 (or its existing service), curl/ss/tar/xz, default XDG_CONFIG_HOME and Linux glibc AMD64/ARM64. It creates intelli-openchamber.service without overwriting a differing unit, verifies active service, 2xx loopback HTTP and service-owned listener; no sudo, no network exposure intended. WSL must have systemd and user manager configured; no automatic linger on users' machines. Stop on failure; rerun after fixing the reported problem. No general rollback or arbitrary AI repair in fixed recipes. The managed service has a separate reviewed restart recipe. Recipe runs are recorded in metadata history by default; --no-history disables it. Dry-run creates no run record. Private Node is not added to PATH automatically; the node recipe prints the export command. Versions are pinned, not automatically updated by intelli update. Local users can reach a loopback service; configure OpenChamber authentication as appropriate. These recipes are distinct from unrestricted natural-language model planning, which remains experimental.

Sources: https://nodejs.org/en/blog/release/v24.24.0 and https://docs.openchamber.dev/install/ .

## Hybrid routing (v0.0.9)

Recognized complete English/Italian requests use fixed procedures without loading the local model. Example: `intelli --steps "mi servirebbe installare nodejs e mettere su un servizio openchamber"`. The full matched request is consumed; unsupported qualifiers or extra applications fall back to reviewed generic AI planning. Up to four exact intents can be joined with `and then` or `e poi`; execution stops on failure, never silently falls back to arbitrary scripts. Install recipes require approval; fixed diagnostics may run unattended. `--no-recipes` forces generic model planning; sandbox and explicit research also bypass routing. `--offline` refuses download-capable recipes (dry-run allowed). Chat lazily loads the model only for non-recipe turns.

`intelli models` lists profiles; `intelli setup coder3` or `intelli setup coder7` selects optional Qwen 3B/7B models after download confirmation. `--model lite` overrides the selection for generic inference. Larger profiles need more disk/RAM and are experimental; no model is downloaded merely to execute a matched recipe. Official GGUF sources: https://huggingface.co/Qwen/Qwen2.5-Coder-3B-Instruct-GGUF and https://huggingface.co/Qwen/Qwen2.5-Coder-7B-Instruct-GGUF.

## Local knowledge and benchmark

```bash
intelli knowledge add node-notes ./notes.txt
intelli knowledge search node
intelli --knowledge --steps "Diagnose Node.js"
intelli --record-details --steps "Fix my application"
intelli knowledge remember RUN_ID my-fix
intelli knowledge remove my-fix
intelli benchmark --model coder3 --repeat 2 --complex
intelli completion bash > ~/.intelli-completion.bash
```

Notes are private (100 notes, 4 KiB each), explicitly saved, searchable by token overlap and opt-in for inference via --knowledge. Completed detailed runs can be remembered only after preview/approval; notes may contain secrets, remain untrusted and never replay commands or authorize actions. Benchmark bypasses recipe routing and never executes model-generated commands; it scores actual script matching, not full task success. Larger model benchmark is experimental. Bash completion is static, source the generated file if desired.

### Model-assisted selection and managed monitoring

If exact routing does not match, the model can propose a catalog recipe, but the user must confirm that it covers the entire goal before reviewing the fixed procedure. No model selection after any shell execution; no fallback if declined or failed. `--no-recipes` disables both routes. Monitor runs in the foreground only: `intelli monitor --count 10 --interval 30s openchamber` or add `--repair` to offer at most one approved restart of the exact managed service. It refuses modified units/drop-ins and checks loopback listener ownership; it does not install missing applications or monitor arbitrary services. `intelli recipe openchamber-repair` is the same reviewed restart independently. Native ARM64 acceptance passed for the CLI, runtime, Qwen lite inference/cache and private Node install. Actual WSL requires a Windows host: in a disposable WSL Ubuntu instance with Intelli installed, run `bash scripts/accept-wsl.sh`, optionally with `--model` (cached model required) or `--service` (requires working systemd and approval).

## Verified acceptance (v0.0.9)

- [Build](https://github.com/KeyserDSoze/Rystem.Intelli/actions/runs/49611950308) and [release](https://github.com/KeyserDSoze/Rystem.Intelli/actions/runs/49611949984): green, both Linux architectures, CLI/update smoke.
- [Actual recipe/service](https://github.com/KeyserDSoze/Rystem.Intelli/actions/runs/49611950112): Italian natural-language installation, re-run, active loopback service, stopped-service recovery, refusal of modified unit.
- [Native ARM64](https://github.com/KeyserDSoze/Rystem.Intelli/actions/runs/49611950030): green, runtime and lite online/offline inference, private Node 24.24.0 installation. Not ARM64 OpenChamber service certification.
- [Model benchmark](https://github.com/KeyserDSoze/Rystem.Intelli/actions/runs/49611477280): generic planning only; not a release gate. Scores are matching criteria, not full successful installation. See run results for all four profiles.
- Actual WSL 2 and successful bubblewrap namespace isolation remain outstanding (#7, #16).

## Local procedures and generic systemd operations (v0.0.10)

Compose a private, named sequence of up to four distinct built-in recipes,
without writing Bash or starting a model:

```bash
intelli recipe list
intelli procedure add health disk memory
intelli procedure list
intelli procedure show health
intelli procedure --dry-run run health
intelli procedure run health
intelli history
intelli procedure remember disk-check RUN_ID
intelli procedure run disk-check
intelli procedure remove disk-check
```

All subgoals are resolved and preflighted before any execution, verified in
order and stopped on first failure or denial. Use `--steps` for individual
approval and `--offline` to refuse download-capable procedures; flags precede
`run`. Mutating recipes always require review. The catalog contains only
built-in IDs, up to 100 private entries; remove before replacing. Recall
requires a completed fixed-recipe history record with successful verification,
not arbitrary model output. Each reuse resolves the current recipe and
rechecks the machine; it never reuses prior approval. A preview loads local
state but does not execute recipes or record runs.

```bash
intelli inspect service ssh.service
intelli inspect service --user --config --logs my-app.service
intelli monitor --count 3 ssh.service
intelli monitor --user --count 3 --repair my-app.service
```

The service name must be literal and end in `.service`. System services are
read-only; generic recovery is restricted to an exact loaded inactive/failed
user service, with one explicitly approved restart and fresh status checks.
Configuration and journal output are bounded and may contain secrets; they
are not added to model context or history. Monitoring is foreground/bounded
and checks systemd active state only, not application readiness. No sudo,
daemon installation or automatic retry; unit-defined commands and dependent
services may run during restart. Concurrent unit modification is not prevented.
Use `intelli monitor --repair openchamber` for the separately guarded managed
OpenChamber service.

Generic model benchmark remains independent: v0.0.9 coder3 7/8, coder7 6/8,
lite 6/8, NL2SH 4/8; all four missed at least one case. Complex matches are
structural dry-run checks, not verified installations. See #15 and #19.

## rystem command, Enter confirmations and documentation research (v0.0.11)

```bash
rystem --help
rystem --steps "Mostrami lo spazio disponibile sul disco"
rystem --dry-run --web "Install Docker Engine on Ubuntu official documentation" "Install Docker Engine on Ubuntu"
rystem --dry-run --docs https://docs.docker.com/engine/install/ubuntu/ "Install Docker Engine on Ubuntu"
```

`rystem` and `intelli` are the same executable (see ADR 0010). New installs get
both names; existing installations get `rystem` by running `intelli update`
once they run v0.0.11 or later (the update from v0.0.10 itself is performed by
the older updater, so run `intelli update` again or create the link manually).

On an interactive terminal every confirmation shows `[Y/n]`: press Enter (or
`y`, `yes`) to accept and `n` to decline; an unclear answer is asked
again at most three times and then declines. Anything typed before a prompt
appears is discarded, so a stray Enter pressed while the model is thinking
cannot approve a command you have not seen. Piped or scripted input is
unchanged and fail-closed: `[y/N]`, only an explicit `y`/`yes` accepts, an
empty line or end of input declines. Commands remain unsandboxed; read each one
before pressing Enter.

Documentation fetches follow redirects only within the HTTPS official-host
allowlist (for example `docs.openchamber.dev/install` -> `/install/`), prefer
Markdown when a site offers it, and extract main content and code blocks from
HTML instead of navigation or scripts. The model receives goal-relevant
excerpts (Italian goals are matched against English documentation terms) with
the source URL kept. A response-schema ordering bug that silently dropped the
URL from every model research request (`{"tool":"docs"}` without `query`) is
fixed, so the model can now actually ask for a page. Allowed hosts
include the previous list plus ubuntu.com, wiki.ubuntu.com, wiki.debian.org,
learn.microsoft.com, docs.npmjs.com, systemd.io, docs.podman.io, nginx.org,
httpd.apache.org, caddyserver.com, www.postgresql.org, dev.mysql.com,
redis.io, docs.python.org, go.dev, git-scm.com, snapcraft.io and
docs.flatpak.org. `--docs URL` reads one official page (validated before
the approval prompt) and shows the excerpt the model receives.

Local models rarely decide to research on their own. For reliable grounding,
pass `--docs URL` or `--web QUERY`, or ask explicitly: when a goal asks to
consult documentation ("documentation", "docs", "documentazione", "official
guide", "guida ufficiale"...), the model is asked to request research first,
and declining that research stops the run. Other prompts are unchanged from
v0.0.10, because extra hints measurably changed small-model plans. Rejected
model requests (for example a research request without a URL) are now shown
instead of silently using up attempts. Local `man` research keeps the
beginning of the page and the relevant sections instead of its footer. Agent
runs print one status line while the local model starts instead of llama.cpp
request logs; `setup` still shows the runtime output. Research evidence is
recorded in #23.

Published [v0.0.11](https://github.com/KeyserDSoze/Rystem.Intelli/releases/tag/v0.0.11)
(experimental): [release 50063046429](https://github.com/KeyserDSoze/Rystem.Intelli/actions/runs/50063046429)
green, including the install, prompt and real updater smokes. Verified against
the published assets as a non-root user: upgrading from v0.0.10 (`intelli
update`, then `intelli update` again creates `rystem`), a fresh archive
install and the standalone `get-intelli.sh --version v0.0.11` all provide
both commands at 0.0.11.

After a verified run the local model writes a short answer from the observed output
(what was done and the values you asked for), streamed word by word (a "Writing the answer..." line shows on a terminal until it starts) and labelled as
model-written; it is never executed. Use `--no-summary` to skip it (one fewer model call).
Dry runs and fixed recipes have no summary, because recipes start no model. The default model nl2sh only translates requests into shell commands and cannot write one, so choose `lite`, `coder3` or `coder7` (`intelli setup lite`, or `--model lite`) to get summaries.

`intelli --help` (also `rystem --help`) is generated from the real flag definitions and
catalogs and describes every command, flag, mode, recipe, model, environment variable and the
safety model. The answers `s`/`si`/`sì` are no longer accepted; requests (goals) can still be
written in Italian.

Published [v0.0.12](https://github.com/KeyserDSoze/Rystem.Intelli/releases/tag/v0.0.12)
(experimental, release [50115299415](https://github.com/KeyserDSoze/Rystem.Intelli/actions/runs/50115299415)):
complete generated `--help`, English-only confirmations, streamed summary and the waiting line (#25).
Verified on the published assets as a non-root user: `intelli update` from v0.0.11 installs 0.0.12 and
creates `rystem` in one step; from v0.0.10 the first update installs 0.0.12 and a second one creates it.

## License

[The Unlicense](LICENSE): public domain, use it for any purpose. SPDX: `Unlicense`.
