# S6: Verification and Acceptance Criteria

## Acceptance Criteria

### S6.1: Engine purity and rebuildability

**Verifies:** S2.3, S2.13; E6.4
**Method:** Test — given fixed observation and decision streams, run the engine
continuously and also rebuild from a snapshot + replay; compare outputs.
**Pass condition:** The register, findings, and scores are identical for
continuous computation and snapshot-plus-replay, for the same inputs.

### S6.2: All flows testable through core with a fake surveyor

**Verifies:** S2.14, S2.18; G3.4
**Method:** Test — drive a complete cycle (survey ingest → reconcile → findings →
adjudicate → re-reconcile) using the fake surveyor and a test persistence
adapter, with no GCP and no presentation.
**Pass condition:** Every user-facing flow can be exercised and asserted through
the core API alone.

### S6.3: Membership is a partition

**Verifies:** S2.1; E6.2
**Method:** Test/analysis — across arbitrary sequences of declare/assign/remove,
check every parcel maps to exactly one estate (commons by default).
**Pass condition:** No parcel is ever in zero or more than one estate.

### S6.4: Pinned records are defended

**Verifies:** S2.2, S2.5; E6.6
**Method:** Test — adjudicate a record, then ingest a survey that disagrees;
observe the result.
**Pass condition:** The pinned value is unchanged and a classification-drift
finding is raised (not a silent overwrite).

### S6.5: Decisions are durable and not re-nagged

**Verifies:** S2.10, S2.11, S2.20; E6.3
**Method:** Test — adjudicate a finding; re-survey with identical normalized
evidence; then re-survey with materially changed evidence.
**Pass condition:** Identical evidence does not re-raise the finding; materially
changed evidence reopens it; no decision is ever deleted (only superseded).

### S6.6: Multi-valued conformance and honest scoring

**Verifies:** S2.8, S2.12
**Method:** Test — construct subjects exercising each result
(not-applicable/pass/fail/waived/unknown), including a missing enrichment
surveyor.
**Pass condition:** `unknown` counts toward a coverage gap, never as a failure;
waivers appear as a separate bucket and never inflate conformance; coverage and
conformance are reported as two distinct axes.

### S6.7: No mutation of cloud state

**Verifies:** E6.1; G6.1
**Method:** Inspection + test — confirm no GCP write client is constructed and no
mutating call path exists; confirm accept-model produces only a standing
divergence item.
**Pass condition:** No code path can create/update/delete a GCP resource;
accept-model yields a tracked flag, not an action.

### S6.8: Coverage distinguishes not-observed from absent

**Verifies:** S2.7, S2.17; E6.5
**Method:** Test — run a survey with a source marked failed and a parcel it would
have covered.
**Pass condition:** No existence-drift finding is produced for the uncovered
scope; the gap is attributed to coverage.

### S6.9: Atomic findings

**Verifies:** S2.9
**Method:** Test — construct a fact where a label, Terraform, and the register all
disagree.
**Pass condition:** Separate findings are produced per pairwise disagreement, not
one bundled finding.

### S6.10: Presentation interchangeability

**Verifies:** G3.4; S2.23–S2.29
**Method:** Demonstration — the same flow performed via CLI and via TUI produces
the same decisions and projections; adding the TUI required no change to core.
**Pass condition:** CLI and TUI are observably thin over the same core API.

### S6.11: Multi-parcel classification is all or nothing

**Verifies:** S2.24; E6.2, E6.3
**Method:** Test — classify a selection of parcels in which one member fails
validation, and separately make the decision log fail partway through
recording; then classify a valid selection.
**Pass condition:** A failed classification leaves the decision log and the
register exactly as before; a valid one records one decision per selected
parcel, and every parcel remains in exactly one estate.

## Non-Functional Verification

- **Determinism (performance-adjacent):** repeated reconciliation over the same
  inputs is idempotent and stable (covered by S6.1).
- **Freshness visibility:** the TUI always displays last-survey time and any
  partial-coverage warning (manual demonstration of S2.27).
- **Read-only safety:** verified structurally in S6.7.
- **Scale:** at personal scale (E4.2) no specific latency target is set for v1;
  sync should complete without exhausting GCP quotas (E3.5).

## Verification Coverage

Every S2 requirement traces to at least one criterion above or is a presentation
behavior demonstrated in S6.10:

- Core: S2.1→S6.3; S2.2→S6.4; S2.3→S6.1; S2.4/S2.8→S6.6; S2.5→S6.4; S2.6→S6.9;
  S2.7→S6.8; S2.9→S6.9; S2.10/S2.11→S6.5; S2.12→S6.6; S2.13→S6.1; S2.14→S6.2.
- Surveyors: S2.15/S2.16/S2.18→S6.2; S2.17→S6.8.
- Persistence: S2.19/S2.21→S6.1; S2.20→S6.5; S2.22→S6.1.
- CLI/TUI: S2.23–S2.29→S6.10 (and S2.27 freshness demonstrated).
- Binary: S2.30/S2.31→S6.2; S2.32→demonstration (concurrent sync + TUI).

Gaps to revisit as the model matures: explicit performance/latency criteria
(deferred at personal scale) and a dedicated criterion for snapshot/compaction
pruning correctness once S2.22 is implemented.
