# Architecture

Applications -> Business -> Domains. Infrastructures implements domain ports. A local llama-server process exposes an authenticated loopback HTTP endpoint. Setup selects the model and warms the Hugging Face cache. The runtime is currently an external prerequisite.

Agent loop: inspect -> propose -> validate -> approve -> execute -> approve verification -> verify -> user checks goal; failures feed bounded output into the next proposal. A separate read-only manual lookup, optional Brave search, and fixed-host official-documentation fetch supply context. The agent can request up to three research calls independently of execution retries; outbound calls require exact query or URL approval. This prototype does not sandbox arbitrary shell scripts. Use a disposable VM; shell syntax checks cannot guarantee safety.

Ubuntu first; Fedora, Arch, openSUSE and Alpine are future acceptance targets.
