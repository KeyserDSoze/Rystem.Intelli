# Architecture

Applications -> Business -> Domains. Infrastructures implements domain ports. A local llama-server process exposes an authenticated loopback HTTP endpoint. Setup selects the model and warms the Hugging Face cache. The runtime is currently an external prerequisite.

Agent loop: inspect -> propose independent steps -> validate -> report -> optionally approve (--steps) -> execute -> verify -> optionally confirm goal; failures feed bounded output into the next proposal. A separate read-only manual lookup, optional Brave search, and fixed-host official-documentation fetch supply context. The agent can request up to three research calls independently of execution retries; outbound calls require exact query or URL approval. This prototype does not sandbox arbitrary shell scripts. Use a disposable VM; shell syntax checks cannot guarantee safety.

Ubuntu first; Fedora, Arch, openSUSE and Alpine are future acceptance targets.

## Machine context

The Business agent requires a MachineInspector port and calls it before every model proposal, including research and repair. The Infrastructure implementation samples /proc, /etc/os-release and root statfs, reads package database summaries through fixed package-manager executables, and checks tool availability without executing arbitrary tools. Goal-relevant package names and a short baseline list are selected under a 2400-byte snapshot budget. A separate bounded history and research budget preserves context space for the actual goal and generation. Missing metrics are unknown, not zero. CPU usage is a short aggregate sample, not a per-process measurement; container/cgroup limits are not yet incorporated. All machine data remains in the local inference path; optional external requests require review.

## Self-update

The CLI handles update before model initialization. Business compares numeric versions; Infrastructure enumerates published GitHub releases (including prereleases), validates exact archive/checksum names, downloads bounded HTTPS responses, checks SHA-256 and ELF architecture, and atomically renames a staged user-owned executable. Models, cache and settings are untouched. No root escalation or external shell scripts. The release checksum and binary share the same trust root.

## Execution modes

Automatic is the default from v0.0.4; no step approval callbacks. Guided mode requires short explanations and exact script approvals, including a separate repair decision after model diagnosis. Failure output is retained independently from research/history. Each plan contains up to eight independent Bash steps, followed by goal-specific verification; each step launches a fresh shell. A failed step stops remaining steps, triggers a fresh snapshot and bounded replan. Repeated plans, cancellation, denial and retry exhaustion stop execution; earlier changes may remain. Legacy script proposals are accepted in automatic mode, but guided mode requires explanations. External queries retain their explicit approval boundary. Automatic mode is not sandboxed and sudo credentials may be cached; use isolated systems. A generated verification is not independent proof.

## Reliability boundary (v0.0.5)

Automatic execution is unattended only for an exact, small read-only command allowlist. Other scripts, including privilege escalation and generated shell verification, require review even without --steps. Typed host checks validate executable presence, installed native packages, active services and regular files without running arbitrary shell. Their selection remains model-driven, so goal coverage is not guaranteed. Local model responses use constrained JSON schema, reject truncated generations, and use an 8192-token single-slot context. Detached commands receive process-group cancellation; interactive terminal scripts retain native sudo behavior and may leave descendants. The shell is not a sandbox.

The model-acceptance workflow pins the CPU runtime archive b13335 and checks its SHA-256; it exercises actual inference in dry-run mode only. No generated command is executed by this workflow.

## Operations and recovery

See ADR 0006. Private XDG state, bounded session context, managed-file revision backup, optional bubblewrap isolation and bounded diagnostic/research tools are separate infrastructure paths. No arbitrary rollback or network search in isolated mode. The sandbox is not a VM; runtime and inventory are outside it.

Named sessions and detailed history are opt-in private local storage. Offline runtime mode uses the cached model and disallows external research; host shell scripts are not network-isolated unless sandbox is enabled.

Plan preflight checks syntax of all scripts before executing any, rejects narrow known invalid patterns, supplies local official OpenChamber facts and checks explicit local-only service plans. Host checks include user systemd service, Node minimum version and loopback HTTP; their scope remains condition-based, not proof of full goal completion.

## Fixed recipes

ADR 0007: explicit model-independent recipe catalog and runner; whole-plan syntax preflight, exact approval, bounded shell execution, pinned private Node and npm package, user-service readiness and listener checks. No implicit routing from arbitrary natural language; no general rollback or model-generated commands in recipe runner. User systemd bus uses the owned /run/user/UID runtime directory.

Fixed recipe runs use metadata history by default, while dry-runs have no side effects; service readiness validates a 2xx response and listener ownership by the service main process or same cgroup.

Hybrid routing consumes complete recognized intents only, chooses fixed catalog plans before runtime startup, and validates all names/scripts before execution. Composite requests are bounded and sequential; no fallback after partial execution. Unrecognized requests use the generic agent. Explicit model profiles include optional larger Qwen models. See ADR 0008.

Opt-in knowledge stores bounded private notes and completed recorded-run excerpts; token-overlap retrieval is local and is inserted into the generic prompt as untrusted evidence. It is not fine-tuning, authorization or command replay. The model benchmark bypasses deterministic routing and uses dry-run only.

The generic model may suggest a fixed recipe only before any execution, when enabled; the user explicitly confirms full scope and reviews its fixed actions. No fallback on denial or failure. A foreground managed-service monitor uses fixed health verification and at most one reviewed restart; no daemon, arbitrary-service restart or automatic installation.

The native ARM64 runtime, basic lite inference and private Node installation are now accepted (v0.0.9); the ARM64 application service and real WSL acceptance remain open. Model-assisted recipe suggestions are reviewed before execution, and generic benchmark results remain independent.

## Composable local procedures (#19)

See ADR 0009. The domain procedure contains only a name and ordered
built-in recipe IDs. Business validates the bounded sequence; Infrastructure
persists private definitions and recalls successful fixed-recipe metadata.
The CLI resolves and preflights every subgoal before execution, and verifies
each in sequence. Explicit selection only; no shell replay or automatic
learning. Generic service inspection uses fixed systemd arguments and bounded
output. Generic monitor checks active state; one reviewed user-unit restart
is restricted to loaded exact inactive/failed units. OpenChamber retains its
managed ownership and application-readiness checks.

## Streamed summary (#25)

See ADR 0011. After a verified generic run, Business builds a bounded prompt
from the final attempt's commands and outputs and, if the model implements the
Summarizer port, streams the answer to the CLI, which prints it chunk by
chunk. The result of the run never depends on it. Fixed recipes start no model
and therefore have no summary.

## Command alias, confirmations and research (#20)

See ADR 0010. `rystem` is a symlink to the same executable; Infrastructure
creates it only next to the resolved executable and never over an unrelated
entry, and the CLI uses the invoked name in messages. The CLI owns
confirmation semantics: on a terminal it discards pending input (TCFLSH and
the buffered reader) before printing `[Y/n]`, so Enter accepts only after the
question is visible; non-terminal input keeps `[y/N]` and explicit answers.
Flags after the goal are rejected.

Research flows Infrastructure -> Business -> prompt. Infrastructure fetches
(official HTTPS hosts on every redirect hop, Markdown preferred, bounded body,
text content types only), converts HTML with a linear tokenizer (quoted
attributes, raw-text elements, dropped navigation/scripts/templates/hidden
regions, main/article preference, fenced code lines) and captures manuals and
diagnostics from the head. Business owns the host allowlist and selects
goal-relevant blocks: terms match word prefixes (install, installation; not
uninstall), rare terms weigh more, Italian request words map to English
documentation vocabulary, words about the request itself ("read the official
documentation") are ignored, relevant command blocks rank first, fenced code
stays whole, the source block is always first and omissions are marked. Each research result is at most 1500
bytes and the prompt keeps the newest results within 3000 bytes. Agent model
runtimes log errors only.

The response schema is serialized with an explicit property order because
llama.cpp grammars accept properties only in schema order: checks,
error_explanation, explanation, script, steps (explanation, script), tool,
query, verification_explanation, verify. This is the previously evaluated
alphabetical order with `query` moved after `tool`, so research and recipe
requests can carry their query. Explicit documentation requests in a goal add
a research-first instruction with the full host list until research exists;
otherwise the prompt text is unchanged from v0.0.10, because extra hints
measurably changed small-model plans.

## Cross-platform environment and Windows launcher (#29, #30, #31)

See ADR 0014. `domains.Environment` records OS, architecture, the shell Intelli
was started from and the dialect scripts are executed in (still Bash only).
The model prompt gains an `Environment:` line only outside Linux+Bash, so the
Linux prompt is byte-identical. The Windows ZIP holds a launcher that forwards
to the Linux CLI in an explicitly installed WSL 2 distribution; it is not a
native Windows agent. Native Windows needs the executors, inventory and
file/process ports of #32-#35; the main CLI currently builds for Linux only
(macOS fails only in the terminal ioctl, Windows in several syscall users).
