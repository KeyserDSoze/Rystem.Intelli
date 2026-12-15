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
