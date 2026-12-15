# 0005 — Reliability boundary

Status: accepted (#12).

Automatic execution must distinguish a known read-only command from arbitrary shell. The host permits a narrow exact allowlist without confirmation; everything else requires explicit review, preserving guided mode and native sudo. No shell parsing claim or sandbox. Prefer model-selected typed host checks, using fixed command paths and argument vectors; they establish only the selected conditions. A generated shell verification remains an explicitly reviewed fallback. Constrain JSON to known proposal fields and reject incomplete responses. Increase single-slot context to 8192 tokens and cap readiness probes. Detached execution kills its process group on timeout/cancellation; terminal-attached scripts preserve sudo behavior and have weaker descendant cancellation. Actual model benchmarks and sandbox isolation remain separate.
