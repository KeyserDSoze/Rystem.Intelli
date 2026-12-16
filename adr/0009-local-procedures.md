# 0009 — Local procedures and generic service operations

Status: accepted for experimental implementation (#19).

Allow explicit user-defined catalog entries made of one to four unique
built-in recipe IDs. Resolve and preflight every subgoal before executing
any, then execute and verify in order, stopping on first failure or denial.
Do not accept arbitrary shell, model-written procedures, nested aliases or
implicit intent matching. Store definitions in private local state, not Git.
A completed fixed-recipe history record with all expected commands successful
can be explicitly recalled as a single recipe procedure; reuse resolves the
current recipe and repeats its normal review and checks. No learned privileges,
script replay, automatic rollback or guarantee that past success is current.

Expose bounded systemd metadata, optional unit files and recent journal via
fixed argument vectors. Logs/config can contain secrets and are explicit local
CLI output only. Generic foreground monitoring observes systemd active state,
not application readiness. One explicitly approved restart is possible only
for an exact loaded inactive/failed user unit; reject unavailable managers,
aliases, system scope, transitioning units, and the managed OpenChamber unit.
Re-read status before mutation, verify independently after restart, never
retry blindly. systemd can execute the unit's own commands and dependencies;
the restart is not sandboxed and a concurrent unit change is not prevented.
Managed OpenChamber keeps its stricter existing checks.
