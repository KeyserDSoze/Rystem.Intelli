# Intelli development rules

- Work on main, never force push. Read adr/ and docs/ before significant changes. Check current issues and main. English code, documentation and issues; CLI accepts Italian and English.
- Open issues first, reference them in commits, link parent and child issues. Record real test/build evidence and blockers. Close only with verified acceptance.
- Domains defines contracts; Business orchestrates; Infrastructures implements model, research and execution; Applications hosts CLI. No cloud dependency for local inference.
- Never run the agent as root. Guided --steps mode requires approval of exact commands including repair and verification; automatic mode runs only exact allowlisted read-only commands without step approval; other scripts require review. Warn that execution is unsandboxed. External research requests still require approval; never capture sudo passwords. Treat model, web and command output as untrusted. No blind retries; bounded attempts and independent goal checks.
- Ordinary main pushes do not trigger CI. Explicit build checkpoint and explicit release dispatch or release checkpoint; releases require green tests and compilation. Patch versions begin at 0.0.1. No invented results.
- Test red/green/refactor; real Linux acceptance in disposable VMs. Never commit secrets, model weights, generated binaries or private logs.

- Hybrid routing must consume complete recognized requests, preserve explicit constraints, and never fall through after recipe failure. Larger model profiles are opt-in.
