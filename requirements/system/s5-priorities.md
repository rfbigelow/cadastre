# S5: Priorities

## Priority Levels

| Priority | Meaning |
|----------|---------|
| **Must** | System is not viable without this. Required for first usable version. |
| **Should** | Important and expected, but the system is usable without it. |
| **Could** | Desirable if time permits. |
| **Won't (deferred)** | Explicitly deferred to a future iteration. |

## Requirements by Priority

### Must

- S2.1 (domain model: estates, parcels, partition)
- S2.2 (register and recording with provenance)
- S2.3 (pure reconciliation engine)
- S2.4 (conformance drift) — the day-one signal
- S2.8 (multi-valued conformance evaluation)
- S2.9 (atomic findings)
- S2.10 (adjudication and decision lifecycle)
- S2.11 (evidence fingerprint / reopen-on-change)
- S2.14 (core query/command API)
- S2.15 (CAI survey)
- S2.17 (coverage recording)
- S2.18 (observation behind surveyor port)
- S2.19 (change-log fact storage)
- S2.20 (append-only decision log)
- S2.21 (materialized projection storage)
- S2.23, S2.24, S2.25 (CLI query, adjudication, output formats)
- S2.30, S2.31 (binary composition root and sync mode)

### Should

- S2.5 (classification drift) — depends on adjudicated/stale records existing
- S2.6 (projection disagreement)
- S2.12 (coverage/conformance/waiver scoring)
- S2.13 (rebuild and snapshot/compaction)
- S2.16 (enrichment surveys: Monitoring, Billing)
- S2.26, S2.27, S2.28, S2.29 (TUI navigation, freshness, adjudication, on-demand
  survey)
- S2.32 (concurrency via Postgres)

### Could

- S2.7 (existence drift) — mostly meaningful once the model asserts desired
  existence; low value while the model is still being induced
- S2.22 (retention prune/downsample) — a learning/discipline exercise; not
  needed at personal scale initially

### Deferred

- Estate-to-estate dependency layer (tenancy/easement) — G6.5
- Sub-CAI surveyors (Kubernetes API, Cloud SQL admin API) — G6.4
- MCP server projection — G6.2
- Web UI — G6.3
- Any provisioning/control plane — G6.1

## Ordering Constraints

- S2.3 (engine) and S2.2 (register) underpin all detectors (S2.4–S2.8) and
  scoring (S2.12); build them first.
- S2.5 (classification drift) is only non-degenerate once adjudication (S2.10)
  and provenance (S2.2) exist, so it follows them.
- S2.12 (scoring) depends on S2.8 (evaluation) and the change-log history
  (S2.19).
- S2.13 (rebuild) presupposes the ground-truth streams (S2.19, S2.20) and is a
  prerequisite for S2.22 (retention).
- The TUI (S2.26–S2.29) depends on the CLI-validated core API (S2.14, S2.23,
  S2.24) — CLI first, then TUI, proving the projection-interchangeability of
  G3.4.
- Enrichment surveys (S2.16) are required before conformance rules that depend on
  Monitoring/Billing facts can return anything but `unknown`.
