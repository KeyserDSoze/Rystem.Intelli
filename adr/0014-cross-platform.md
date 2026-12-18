# 0014 — Cross-platform Intelli and the interim WSL launcher

Status: proposed (#30, #29). Nothing here is a support claim.

Goal: Intelli detects the operating system and the invoking shell (bash/zsh,
PowerShell, cmd), tells the model in the system prompt, and generates,
preflights and runs scripts in that dialect. The local runtime and models are
installed natively on Windows and macOS. Distribution: WinGet, Chocolatey,
Homebrew, plus the existing Linux channels.

Design rules:
- Domains gains a platform/shell contract; Infrastructures implements one
  executor, syntax check, machine inventory and privilege check per platform.
  Business stays platform-neutral and only receives the environment text.
- The shell comes from the parent process, not from the OS alone: a PowerShell
  user gets PowerShell, a cmd user gets cmd, WSL/bash gets bash. The prompt
  states OS, shell, version and elevation.
- The safety policy applies per dialect: exact allowlisted read-only commands
  only for automatic mode, approval for everything else, never run as
  root/Administrator, untrusted output. An allowlist for one shell is not
  reused for another.
- Small models plan worse in PowerShell and cmd; benchmarks are rerun per
  dialect and per model before any default changes.
- Support is claimed only after acceptance on disposable Windows and macOS hosts.

Interim (#29): the Windows ZIP contains a launcher that forwards to the Linux
CLI inside an explicitly installed WSL 2 distribution (`INTELLI_WSL_DISTRO`,
default Ubuntu-24.04). It installs no WSL, distro, CLI, runtime or model, and
must be replaced by the native build when that is accepted. No WinGet PR or
Chocolatey publication happens before a real Windows+WSL acceptance run and
an approved license value.

## Status update

Native acceptance passed on real macOS and Windows hosts (see docs/testing.md). Distribution: archives for darwin and windows-native are built but unreleased; `scripts/generate-homebrew-formula.sh` and `scripts/generate-winget-manifest.ps1` need an approved license value and a published release; Chocolatey publication needs explicit approval. Recipes, procedures and the sandbox stay Linux-only.
