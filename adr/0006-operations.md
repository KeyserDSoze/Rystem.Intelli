# 0006 — Local operations and bounded recovery

Status: accepted (#14).

History records metadata only (run ID, mode, times, status and command counts), in private XDG state. Chat reuses one local model with bounded in-memory previous goal/status context, not persistent conversation. Managed files are restricted to flat names under private state/files; undo restores a recorded revision only if current content matches its post-write hash. No general shell rollback. Optional bubblewrap sandbox exposes read-only system executables/libraries, fresh proc/dev/tmp and no host home or network; probe and fail closed, never fall back to host execution. It is an experiment, not a claim of full isolation or support for system administration inside it. Host checks are unavailable in sandbox. Keyless search uses the public HTML search endpoint with bounded parsing and explicit provider approval; it may fail or be blocked. Diagnostics use fixed commands without sudo. Ordinary arbitrary shell commands still require exact review.

Opt-in --record-details and --session NAME extend private state to bounded command details and prior goal/status context respectively. Sensitive content may be present; defaults remain metadata-only and in-memory. Offline model cache mode disables external research, not arbitrary approved host shell networking.
