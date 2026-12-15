# 0007 — Fixed application recipes

Status: accepted (#17).

Small-model complex planning is not reliable. Explicit recipe names select checked, versioned plans rather than letting arbitrary user text interpolate into shell. Review complete plan or each step; dry-run validates syntax without execution. Store Node and OpenChamber in private versioned directories, use pinned official Node checksums, do not overwrite foreign services, verify local user service and loopback readiness. Stop rather than blindly retry failures. No implicit natural-language routing, no root escalation, no automatic general rollback. Keep real-model and isolation acceptance independent.
