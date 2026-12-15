# 0004 — Automatic and guided execution

Status: accepted (#11).

The user requested automatic by default and guided with --steps. Use a structured plan of independent Bash scripts with short per-step explanations and a separate verification. Model failures feed a bounded replan with fresh machine data and retained error output. Guided mode asks before any generated shell step, before attempting repair after diagnosis, and before verification; deny stops, not rollback. Automatic mode executes without per-step confirmations and warns explicitly that arbitrary Bash is unsandboxed. No autonomous root agent or password capture; native sudo can use cached credentials. Research queries to external services still require user approval in both modes. Generated verification exit status is not independent evidence; guided mode additionally asks the user to confirm the goal. Dry-run never executes generated scripts. Use a disposable VM for evaluation; future constrained execution and independent checks remain open.

The unattended execution boundary is superseded by ADR 0005 from v0.0.5.
