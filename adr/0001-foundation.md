# 0001 — Local-first Linux agent

Status: accepted for prototype (#1–#7).

Use Go for a portable CLI and llama.cpp as a separate user-space runtime. Keep model weights outside Git. NL2SH 1.5B is default, Qwen2.5-Coder 0.5B is the experimental low-memory option. Both must be benchmarked; neither is assumed reliable for agentic planning. Support distro-specific context rather than silently treating all Linux systems as Ubuntu.

The model proposes a script and a separate verification script. Only the application can report success, after both exit successfully and the user confirms the observed goal. Exact scripts are displayed and approved individually; repairs are new approvals. Internet search is optional and user-approved, with untrusted results. No autonomous root mode.

Execution approval and success semantics are superseded by ADR 0004 from v0.0.4.
