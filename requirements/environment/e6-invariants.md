# E6: Invariants

### E6.1: Cloud state is never mutated

**Must always be true:** Cadastre performs no create/update/delete operation
against any GCP resource, under any mode or adjudication outcome.
**Rationale:** v1 is read-side only (G6.1) and access is read-only (E3.1). The
owner's estate must be unaffected by the act of observing or adjudicating it.

### E6.2: Membership is a partition

**Must always be true:** Every *parcel* belongs to exactly one *estate*
(the *commons* by default) — no overlaps, no gaps.
**Rationale:** Keeps conformance attribution unambiguous and membership
adjudicable; sharing is deferred to a future dependency layer (G6.5). A modeling
invariant the engine must preserve.

### E6.3: Decisions are append-only and never lost

**Must always be true:** A *decision* (adjudication) is never deleted or
overwritten — only superseded by a later decision — and is never pruned by
retention.
**Rationale:** Decisions are the third source of truth and the record of the
owner's judgment; the register and findings are rebuildable, but decisions are
not. See E6.4.

### E6.4: Ground truth is reconstructible

**Must always be true:** The materialized projections (register, findings,
scores) are at all times derivable by replaying the ground-truth streams
(observations + decisions) through the engine, optionally from the latest
snapshot forward.
**Rationale:** The event-sourced design depends on this; it is what makes the
register safe to rebuild and the engine safe to evolve. Pruning must never
violate it (only observations *behind a snapshot* may be downsampled).

### E6.5: "Not observed" is distinguishable from "observed absent"

**Must always be true:** Every survey records its coverage, so the absence of a
fact due to a survey not covering it is never conflated with the fact being
genuinely absent.
**Rationale:** Prevents partial surveys from manufacturing false existence drift
(E3.3).

### E6.6: Adjudicated records are defended

**Must always be true:** Re-induction never silently overwrites a *pinned*
(adjudicated) *record*; divergence from a pin surfaces as a *finding* instead.
**Rationale:** This is what lets the model "earn authority" rather than be washed
away by the next survey.
