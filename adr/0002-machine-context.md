# 0002 — Fresh bounded machine context

Status: accepted (#8).

Every model proposal requires a fresh local snapshot, not merely os-release. A domain port lets Business enforce freshness and Infrastructure own Linux probes. Collect capacity and sampled utilization, package inventory count and selected versions, and availability of common tools. Use read-only probes without sudo. Prefer goal matches over baseline packages; absence from the summary is not proof of absence. Do not collect environment dumps, host identity or secrets. Do not automatically send snapshots to search providers. Bound the snapshot, history and research separately to fit small models; actual tokenization/model quality still needs evaluation. Expose doctor for inspection without inference. Host-wide proc metrics are not guaranteed to represent container quotas.
