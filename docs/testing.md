# Testing

Run go test ./... and go vet ./... from repository root. Tests use fake model and executor; no real machine modification. Run scripts/build.sh for both Linux architectures. Full model and Ubuntu acceptance (#7) is separate: disposable Ubuntu 22.04/24.04, actual Node/OpenChamber install and service health, intentional errors, denied approval, interruption, ARM64, and clean uninstall. Record commands, versions, exit codes and commit SHA in issues; do not claim support until tested.

Machine inventory tests cover fixture parsing, CPU deltas, memory semantics, package selection, bounded output and fresh snapshots after failures and research. CI also runs the no-model doctor command on Linux. Host/container resource differences and alternative package databases require real distro acceptance.

Updater tests cover numeric versions, published prereleases/drafts, incomplete releases, HTTP errors, checksum errors, invalid/missing or wrong-architecture executable entries, and atomic replacement preserving configuration. Network tests use a fake transport; actual GitHub download/installation on a user machine remains separate acceptance.

The release workflow also runs scripts/smoke-update.sh on a disposable directory. It builds the current updater with an artificial old version 0.0.0, checks availability without modifying its hash, installs an actual published GitHub release, executes the new binary to confirm its version, and verifies that the local model selection is untouched. No model is downloaded or started. This requires at least one previous release and live GitHub access.

The real update smoke uses the workflow's short-lived GitHub token for release listing to avoid shared-runner anonymous API limits. The token is not sent to asset downloads; unit tests verify this distinction.

## Windows WSL 2 acceptance

The README documents a manual trial on Ubuntu 24.04 under WSL 2. Verify the steps on an actual Windows host: bootstrap, PATH across terminal restarts, CPU runtime build with HTTPS, model setup, doctor, dry-run, approved read-only execution and self-update. Record WSL version and distribution name; verify systemd only where enabled. Do not claim WSL certification until evidence is recorded in #7 / #10.

Execution mode tests exercise independent steps, approvals in guided mode, diagnosis/repair consent, automatic repair without callbacks, stop on failed step/denial/cancellation, verification failures, repeated plans and dry-run. Real local model output quality and privileged shell behavior remain acceptance tasks.

Reliability tests cover fail-closed automatic policy, deterministic check failure and repair, real file checks, strict model response parsing, and real non-root shell success/failure/timeout. Model inference acceptance is still separate from fake-model regression tests.

Real model dry-run acceptance is an explicit separate workflow (Actions > Real model dry-run acceptance or .github/model-checkpoint.txt), pinned to upstream CPU runtime b13335 with verified archive SHA-256. It tests both available GGUF models on actual English and Italian diagnostics, using the production agent and schema, without ever executing generated scripts. It is not a full installation, repair or privileged acceptance test. Standard CI skips TestRealModelDryRun unless INTELLI_REAL_MODEL is set.

The runtime installer is exercised on Ubuntu AMD64 in the real-model workflow, using the same pinned runtime and checksums as bootstrap --with-runtime. ARM64 and WSL installation acceptance remain outstanding. Use bash -n for all shipped shell scripts in standard CI.

Operations tests exercise private state, undo conflict detection, bounded history, keyless HTML fixtures, sandbox fail-closed behavior, diagnostics and strict duplicate-key rejection. Actual sandbox support depends on kernel/user namespace policy and requires a separate integration test.

The platform-acceptance workflow explicitly checks the static Linux binary in Ubuntu, Debian, Fedora, Arch, Alpine and openSUSE containers and exercises actual bubblewrap isolation separately on Ubuntu. Container checks are limited to doctor and managed file operations; they are not full native distribution or model acceptance. Standard CI executes scripts/smoke-operations.sh on an actual non-root CLI with a temporary state directory.

Real repair and application acceptance is separate (Actions > Real repair and application acceptance): an intentional real shell failure is fed to each local model, and only exact fixed disk-diagnostic commands are permitted by an independent test executor. OpenChamber planning is tested without executing generated installation commands. A separate fixed fixture installs Node 24.14.0 and @openchamber/web 2.10.1 and checks loopback HTTP readiness, not systemd boot persistence or agent-generated installation. A standalone installer smoke uses the previous release, and a real keyless search may fail due to the external provider. These are experimental acceptance checks, not release claims until green. See https://docs.openchamber.dev/install/ and https://github.com/openchamber/openchamber/tree/main/packages/web for fixture prerequisites.

Opt-in detailed history and named sessions are tested for private permissions, bounds and traversal rejection. The cached-model acceptance test starts llama.cpp with --offline after warming the cache and validates a real response. Offline mode restricts the runtime and research path, not network access of approved host shell scripts.

The first real OpenChamber planning check failed for both models (#15), although the fixed Node/OpenChamber fixture and restricted real model repair passed. v0.0.7 rejects known invalid plans before any shell step, tests preflight of all steps, loopback HTTP status without redirects and local-only service plan requirements. Complex model quality remains a separate acceptance gate. Sandbox runner failure is tracked in #16.

Fixed recipe unit tests and CLI dry-run/denial smoke are standard release gates. Separate recipe-acceptance workflow exercises actual installation and rerun plus user service on disposable Ubuntu runner. Do not equate fixed recipe success with the unconstrained model planning benchmark. WSL/ARM64 runtime and bubblewrap acceptance remain separate.

Fixed service acceptance additionally requires service-owned listener and HTTP 2xx, and modifies its own test unit to ensure a differing unit is rejected without overwrite or startup. Dry-run works even with nondefault XDG_CONFIG_HOME and writes no run metadata; actual service installation requires the default path.

Hybrid tests cover complete English/Italian intents, compound goals, rejection of qualifiers/negation, offline download refusal, no-model CLI dry-run and denial, and lazy chat startup. Model profiles are optional and larger models require separate acceptance.

Knowledge tests cover private permissions, bounds, traversal, explicit overwrite refusal and completed-run evidence. Benchmark tests score exact diagnostic scripts and reject extra commands. The separate Model benchmark workflow runs four actual model profiles twice, with complex planning enabled; failures remain visible and are not release gates.

Model-assisted catalog selection tests cover unknown/declined recipes, offline and sandbox restrictions and refusal after partial execution. Managed monitor tests cover healthy/unhealthy, bounded restart, cancellation and denial; the real recipe workflow exercises natural-language installation and actual stopped-service recovery. Native ARM64 acceptance uses ubuntu-24.04-arm and verifies runtime, inference and private Node install. WSL acceptance script must be run on an actual WSL 2 instance, not inferred from Linux CI.

## v0.0.9 acceptance evidence

All standard release gates green: build 49611950308, release 49611949984. Recipe acceptance 49611950112 passed both package and service jobs, including Italian natural-language request, repeat installation, HTTP/service ownership, intentional service stop and approved restart, and foreign unit refusal. ARM64 acceptance 49611950030 passed native test suite, llama.cpp b13335 install, actual Qwen lite and cached offline inference, and Node v24.24.0 installation. Native ARM64 OpenChamber service, actual WSL, and successful bubblewrap isolation are not certified. Benchmark 49611477280 evaluates exact diagnostic scripts and narrow complex-plan structural criteria, not full execution or goal satisfaction.

## v0.0.10 candidate (#19)

Standard build/release checks include smoke-procedures.sh: real non-root CLI
catalog add/list/show/dry-run/run, reuse from verified recipe history, denial,
whole-sequence offline preflight and invalid/system/managed restart refusal.
Unit tests cover bounds, invalid names, private permissions, symlink rejection,
incomplete/failed history and restart eligibility. Generic service acceptance
(.github/service-checkpoint.txt) uses a disposable real Ubuntu user systemd
service to inspect metadata/config, monitor active state, stop the fixture,
deny restart, approve restart and independently verify active state; missing
unit must not offer repair. Journal availability depends on host permissions.
WSL, generic model planning, system-service mutation and sandbox success are
not certified by this test.

Final historical v0.0.9 model benchmark (49611477280): lite 6/8, NL2SH 4/8,
coder3 7/8 (4m36s), coder7 6/8 (12m37s). All four jobs failed the full
benchmark; the 3B and 7B both matched the two complex structural cases, not
actual installation. These scores are not new v0.0.10 model measurements.

Candidate `fba950b` passed [build checkpoint 49751567464](https://github.com/KeyserDSoze/Rystem.Intelli/actions/runs/49751567464) (shell syntax, go vet, go test, all CLI smokes, Linux AMD64/ARM64 compilation and doctor) and [generic service acceptance 49751567401](https://github.com/KeyserDSoze/Rystem.Intelli/actions/runs/49751567401) (actual user service config/metadata, active/inactive check, denial, approved restart and missing-unit refusal). Journal output was not exercised by that fixture. Release publication and repeated application acceptance are separate.

Published [v0.0.10](https://github.com/KeyserDSoze/Rystem.Intelli/releases/tag/v0.0.10) at `6846af1` (experimental): [release 49751793802](https://github.com/KeyserDSoze/Rystem.Intelli/actions/runs/49751793802) green including live updater and both architecture archives/checksums. [Repeated actual recipe acceptance 49751793736](https://github.com/KeyserDSoze/Rystem.Intelli/actions/runs/49751793736) green for both package and service jobs, including natural-language installation, rerun, managed recovery and foreign-unit refusal. Journal retrieval on real user/system managers, actual WSL, ARM64 OpenChamber and successful isolation are not certified; no new model benchmark run.

## v0.0.11 candidate (#20)

Standard gates add `scripts/smoke-install.sh` (install.sh into a disposable
HOME creates the `rystem` alias, both names report the same version,
reinstall is idempotent, a foreign `rystem` survives; setup-runtime.sh
replaces a dangling Intelli runtime link and refuses a foreign one, without
downloads) and `scripts/smoke-prompts.sh` (piped empty line and EOF decline,
`yes` accepts, trailing flags are rejected, and under a real pseudo-terminal
via `script` Enter accepts while an Enter typed before the prompt is
discarded). Both must run as a non-root user. The release gate's
`smoke-update.sh` additionally asserts that `update --check` creates no alias
and that a real `update` from a published release links `rystem` to the
replaced executable (verified locally against v0.0.10). Unit tests cover answer parsing,
bounded re-prompts, cancellation, type-ahead ordering, alias safety, HTML
extraction on hostile/malformed fixtures, redirect and content-type policy,
Markdown, keyless Lite fallback, snippets, excerpts and research provenance.

`TestLiveDocumentationResearch` (opt-in `INTELLI_LIVE_DOCS=1`, run by the
integration workflow's keyless job) fetches real OpenChamber, Docker,
ArchWiki and Node.js pages through the production fetcher and checks the
excerpts for the expected facts, then runs one real keyless search. Providers
can throttle or change markup; failures there are evidence, not release gates.
Real-model research acceptance remains manual (#23): record model, goal,
approvals and whether the model requested `docs`/`web` itself.

Real-model research verification (local, 2026-12-17, non-root, Ubuntu 26.04,
llama.cpp b13335, dry-run only): `lite` and `coder3` planned "Read the
official Docker documentation and plan the Docker Engine installation on
Ubuntu" without requesting research. Raw proposals showed `{"tool":"docs"}`
without a query; a direct runtime probe confirmed the cause: with the
alphabetical schema the 3B model returned `{"tool":"docs"}` even when told the
URL, and `{"tool":"docs","query":"https://docs.docker.com/..."}` once `tool`
preceded `query`. After the ordered schema and the documentation-request
instruction, coder3 requested the official Docker URL itself, the fetched
Markdown excerpt (1456 bytes) reached the prompt, and the plan followed the
documented `docker.asc` key, deb822 `docker.sources` repository and
`docker-ce` packages with typed service checks. `TestProposalSchemaPropertyOrder`
and `TestDocumentationRequestAsksForResearchFirst` guard both changes.

Schema-order and prompt regression checks (local dry-run `intelli benchmark
--offline --complex`, nothing executed; each prompt embeds a live machine
snapshot, so single runs vary by about one case):
- A broader reorder (tool first, steps before checks, verify before its
  explanation) scored lite 1/4 and coder3 0/4 against 3/4 and 3/4 for v0.0.10
  and was rejected.
- Naming example documentation hosts in every prompt halved nl2sh with
  `--repeat 3` (3/12 against 6/12 for v0.0.10; old schema plus hint 1/12; CI
  run 50028045852 also showed nl2sh 2/8), while lite (9/12) and coder3 (10/12)
  matched v0.0.10. The hint was removed: default prompts are byte-identical to
  v0.0.10 and only `query` moved after `tool`.
- Final local check: nl2sh 5/12 with `--repeat 3` (v0.0.10 6/12; misses move
  between rounds), lite 3/4 and coder3 3/4. With an explicit documentation
  request, coder3 still fetched the official Docker page and planned from it.

Excerpt ranking uses word-prefix matching (install matches installation, not
uninstall), ignores request words such as "read the official documentation",
and doubles relevant command blocks; the Docker excerpt now contains the
documented key/repository setup and the docker-ce install command instead of
navigation.

Final v0.0.11 candidate `c0ba77d` (checkpoint commit `ab4ce15`): build
checkpoint 50035229108 green (vet, tests, all smokes including install and
prompts, both architectures); real model dry-run acceptance 50035229525 green
(nl2sh and lite, English/Italian, cached offline); Model benchmark 50035229434
(repeat 2, complex): coder3 7/8, coder7 6/8, nl2sh 5/8, lite 5/8 (last recorded
49611477280: 7/8, 6/8, 4/8, 6/8; lite missed `uname -r` in one round only).
Integration 50035229441: keyless and live documentation research, application
and installer green; the OpenChamber planning check still fails for both small
models (#15) and nl2sh's real repair failed with "missing valid verification",
the same failure class as pre-change run 49608617249 (nl2sh repair passed in 3
of 5 integration runs). Earlier candidate runs: ARM64 50019410598 green
(install and prompt smokes, terminal flush on aarch64, quiet runtime).

Published [v0.0.11](https://github.com/KeyserDSoze/Rystem.Intelli/releases/tag/v0.0.11)
at `ed42869` (experimental prerelease): release 50063046429 green (vet,
tests, all smokes including install and prompts, real updater from v0.0.10
with the alias assertions, both architecture archives and checksums).
Post-release, as a non-root user against the published assets: v0.0.10
`intelli update` installed 0.0.11 without an alias (old updater), a second
`intelli update` reported up to date and created `rystem`; the v0.0.11 archive
`install.sh` created `rystem -> intelli`; `get-intelli.sh --version v0.0.11`
from main installed 0.0.11, the alias and runtime b13335. Actual WSL, ARM64
OpenChamber service and sandbox success remain uncertified.

## Streamed summary (#25)

Unit tests cover the stream parser (role-only deltas, keep-alives, DONE,
malformed and oversized events, 4 KB output bound), the runtime request
(`stream: true`, no JSON schema, bearer key), and the agent (summary only after
a verified, executed run; never for dry runs, failures, declined runs or without
a Stream sink; summary errors never fail the run; only the final attempt's
bounded observations reach the prompt). `TestRealModelSummary` (opt-in, in the
model acceptance workflow) requires several streamed chunks that contain the
observed value for prose models and `ErrSummaryUnsupported` for nl2sh, which
answered the summary prompt with the command `df -h /` in CI run 50081474665. Local real-model check with lite (0.5B, b13335, non-root):
chunks arrived about every 12 ms after a 0.4 s first token; the first prompt
variant restated the goal in English, a worked example was copied verbatim, and
the shipped rules-plus-trailing-instruction prompt answered Italian goals in
Italian with the real values (kernel version, 466G/77G disk).

Published [v0.0.12](https://github.com/KeyserDSoze/Rystem.Intelli/releases/tag/v0.0.12) at `4753bb9`
(experimental): release 50115299415 green (vet, tests, all smokes, real updater, both architectures);
model acceptance on the same commit green for nl2sh and lite (including `TestRealModelSummary`: several
streamed chunks for lite, `ErrSummaryUnsupported` for nl2sh). Post-release on the published binaries:
update from v0.0.11 -> 0.0.12 with `rystem` created in the same run; from v0.0.10 -> 0.0.12, `rystem`
after a second update; the 124-line help includes ANSWERS and `--no-summary`. The full four-profile
benchmark and the integration workflow were not re-run for v0.0.12 (they are not release gates; the
last recorded results are from v0.0.11).

## Native Linux packages (#26)

Use the explicit Linux package checkpoint (or update .github/package-checkpoint.txt)
to verify DEB and RPM artifacts without publishing; native runners exercise
both amd64 and arm64. scripts/package-linux.sh consumes verified tarballs
and the existing release version, with nFPM v2.49.2.
scripts/smoke-packages.sh verifies both architectures, metadata, exact
payloads, absence of maintainer scripts, alias and checksums, and executes
the native binary version. scripts/smoke-package-install.sh uses disposable
Ubuntu 24.04 and Fedora 44 containers to install, invoke both commands as
a normal user, and remove the package. The release workflow repeats these
checks (native AMD64) before publishing. No runtime/model downloads or
generated commands are part of package tests. Record actual runs and
limitations in #26 before claiming acceptance.

Candidate `814d1e2` first checkpoint [50260231971](https://github.com/KeyserDSoze/Rystem.Intelli/actions/runs/50260231971): both architectures built all four packages, passed metadata/payload/checksum checks and Ubuntu install/version/alias/removal. Fedora installed RPMs but the container smoke failed because the minimal image lacked runuser. Test-only prerequisite corrected in `e0dc951`.
Checkpoint [50260569038](https://github.com/KeyserDSoze/Rystem.Intelli/actions/runs/50260569038) on `e0dc951`: green native AMD64 and ARM64, Go vet/tests, both formats and both architectures, exact archive payloads, checksums and successful install/version/alias/removal in Ubuntu 24.04 and Fedora 44 containers. No inference or Windows acceptance claimed. Native packages still require separate runtime and model setup for inference.

## Signed public APT repository (#27)

[Checkpoint 50277962088](https://github.com/KeyserDSoze/Rystem.Intelli/actions/runs/50277962088) on 8927093 succeeded. Both published v0.0.13 DEBs passed SHA256SUMS.packages and metadata checks. The build generated per-architecture indexes, signed and verified Release.gpg and InRelease using the dedicated public signing fingerprint 0D81D2CD4FC87C7E8350641097666B767B93B805, and passed a local signed APT container install/version/alias/removal smoke. Pages deployment succeeded. Both native AMD64 and ARM64 Ubuntu 24.04 runners fetched InRelease, their respective Packages index and rystem-intelli 0.0.13-1 from the public HTTPS URL, installed via APT with Signed-By, executed both aliases as a normal user, and removed the package. Local syntax/YAML checks passed, and a two-version fixture rejected a corrupted DEB. Initial run 50277678244 failed before deployment on malformed pasted ASCII armor; the normalization fix passed. Real upgrade between successive DEB releases, scheduled refresh, key rotation, WSL and model inference are not certified by this checkpoint.

## Windows launcher and environment detection (#29, #31)

Unit tests cover safe argument forwarding (user input stays out of shell
source), alias selection, missing WSL and invalid distro names, shell detection
(override, parent, login shell, defaults, hostile override values) and that the
Linux prompt is unchanged. The Windows CI job builds both architectures and
runs the Chocolatey pack/install/upgrade/uninstall lifecycle. None of this is
real WSL or native Windows acceptance; record evidence on a disposable host
before claiming support.

## Native Windows and macOS acceptance (#30-#36)

The `native-acceptance` workflow runs on real GitHub-hosted macOS (`macos-latest`) and Windows (`windows-latest`) hosts. Run [50318961303](https://github.com/KeyserDSoze/Rystem.Intelli/actions/runs/50318961303) on 1690aac succeeded on both.

- macOS: `go vet`, all tests, `intelli doctor`, `intelli setup lite` (pinned runtime plus model) and real-model tests with generated commands never executed.
- Windows: the runner is an elevated Administrator, which Intelli refuses, so `scripts/ci-windows-standard-user.ps1` runs everything as a temporary standard user: `--version`, `doctor`, a not-elevated check, unit tests (real PowerShell, updater swap of a running executable, alias refresh), `setup` and real-model tests.
- Per-model planner benchmarks for PowerShell are recorded as evidence, not a gate. The 0.5B `lite` and 3B `coder3` models score well below 100% there (exact-match cases), so no default model changes without more data.

Not covered yet: macOS Intel (no pinned prebuilt runtime), cmd planning benchmarks, Windows 11 ARM64 hardware, real WSL launcher acceptance.

## First-run setup (`--setup`, missing runtime)

`intelli --setup` is an alias of `intelli setup` and now also installs the pinned llama.cpp runtime on Linux when it is missing (previously only macOS and Windows). When a goal needs the model and no runtime is found, a terminal session is offered: install everything, show manual steps, or cancel; without a terminal the command fails with the exact `setup` instruction. Checked on this Linux host as a normal user: the non-terminal message, menu options 2 and 3, and the real runtime download with SHA-256 verification and extraction. The full path through the model download was not completed locally (the scratch disk filled up); it is exercised by the native acceptance workflow with `intelli setup lite`.

## Model download progress and start-up status

`intelli setup` and the first use of a model now show what is happening: starting the runtime, downloading the model (bytes so far, an approximate total, speed) and loading it into memory. The status comes from watching llama.cpp's cache (the Hugging Face hub cache or `LLAMA_CACHE`), since llama.cpp itself prints nothing during the download. The fixed 15-minute start-up limit is replaced by "no download progress for 15 minutes", so a multi-GB download over a slow link (the reported 7B failure on Windows: `model startup: context deadline exceeded`) is no longer cut off. An interrupted download resumes. Real run on Linux with the 0.5B model: the download line advanced from 0 to 33% over three minutes, then "Loading the model into memory" and "Model ready". A model that never started on the machine now asks before its first download. Windows and macOS are exercised by the native acceptance run.
