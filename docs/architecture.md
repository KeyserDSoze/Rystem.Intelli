# Architecture

Applications -> Business -> Domains. Infrastructures implements domain ports. A local llama-server process exposes an authenticated loopback HTTP endpoint. Setup selects the model and warms the Hugging Face cache. The runtime is currently an external prerequisite.

Agent loop: inspect -> propose -> validate -> approve -> execute -> approve verification -> verify -> user checks goal; failures feed bounded output into the next proposal. A separate read-only manual lookup, optional Brave search, and fixed-host official-documentation fetch supply context. The agent can request up to three research calls independently of execution retries; outbound calls require exact query or URL approval. This prototype does not sandbox arbitrary shell scripts. Use a disposable VM; shell syntax checks cannot guarantee safety.

Ubuntu first; Fedora, Arch, openSUSE and Alpine are future acceptance targets.

## Machine context

The Business agent requires a MachineInspector port and calls it before every model proposal, including research and repair. The Infrastructure implementation samples /proc, /etc/os-release and root statfs, reads package database summaries through fixed package-manager executables, and checks tool availability without executing arbitrary tools. Goal-relevant package names and a short baseline list are selected under a 2400-byte snapshot budget. A separate bounded history and research budget preserves context space for the actual goal and generation. Missing metrics are unknown, not zero. CPU usage is a short aggregate sample, not a per-process measurement; container/cgroup limits are not yet incorporated. All machine data remains in the local inference path; optional external requests require review.

## Self-update

The CLI handles update before model initialization. Business compares numeric versions; Infrastructure enumerates published GitHub releases (including prereleases), validates exact archive/checksum names, downloads bounded HTTPS responses, checks SHA-256 and ELF architecture, and atomically renames a staged user-owned executable. Models, cache and settings are untouched. No root escalation or external shell scripts. The release checksum and binary share the same trust root.
