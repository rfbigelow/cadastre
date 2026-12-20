# S4: Detailed Usage Scenarios

## S4.1: Periodic survey with a partial-coverage failure

**Elaborates:** G5.1
**Preconditions:** Cadastre is configured with ADC (read-only) and a Postgres
connection; at least one prior survey may or may not exist.
**Actor:** The scheduled sync mode (S2.31).

**Main flow:**

1. The sync mode begins a survey (S2.17) and records the start time.
2. The CAI surveyor (S2.15) reads the estate and emits observations; coverage is
   marked for CAI.
3. Enrichment surveyors (S2.16) run where rules require them.
4. The engine (S2.3) reconciles: induces/updates the register (S2.2), runs the
   four detectors (S2.4–S2.7) and rule evaluation (S2.8), emits findings (S2.9),
   and recomputes scores (S2.12).
5. Materialized projections are stored (S2.21); the survey is finished.

**Alternate flows:**

- **First-ever survey (unaligned estate):** nearly everything is induced; most
  parcels land in the commons; conformance drift dominates and the conformance/
  coverage scores start low — useful day one (G3 success criteria).

**Error cases:**

- **Billing API unavailable:** the Billing source is marked failed in coverage
  (S2.17). Budget rules evaluate to `unknown` (S2.8), counted as a coverage gap,
  not a failure. No false existence drift is produced for unscanned scopes
  (E6.5).

## S4.2: Adjudicate classification drift on a pinned record

**Elaborates:** G5.3
**Preconditions:** A parcel's membership was previously adjudicated (pinned); a
new survey observes a label suggesting a different estate.
**Actor:** Owner-operator.

**Main flow:**

1. Reconciliation detects that the pinned register value diverges from the new
   observation and raises a classification-drift finding (S2.5); the pinned
   record is not overwritten (E6.6).
2. The owner views the finding (CLI S2.23 or TUI S2.26), seeing the register
   claim, the observed claim, and the provenance.
3. The owner adjudicates (S2.10): either accept-reality (re-record membership
   from the label) or accept-model (raise a standing divergence to fix the label
   later).
4. A decision is recorded (S2.20), bound to the evidence fingerprint (S2.11).

**Alternate flows:**

- **Accept-reality cascade:** re-recording membership may open a new finding next
  survey (register now disagrees with a different projection) — expected
  iterative convergence (S2.9).

**Error cases:**

- **Same evidence re-observed later:** the decision's fingerprint matches, so the
  finding is not re-raised (S2.11) — no nag.
- **Materially changed evidence later:** the finding reopens (S2.11).

## S4.3: Classify a commons parcel

**Elaborates:** G5.4
**Preconditions:** A resource appears in the commons with title = orphan.
**Actor:** Owner-operator.

**Main flow:**

1. The owner lists commons parcels (S2.23 / S2.26).
2. They assign the parcel to an estate and/or set its title (S2.24 / S2.28).
3. The determination is recorded as adjudicated (S2.2) and defended on future
   surveys (E6.6).

**Alternate flows:**

- **Many parcels at once:** the owner selects commons parcels by filter (for
  example, every parcel of one asset type) and/or names them, and classifies
  the selection in one command (S2.24). Each selected parcel gets its own
  adjudicated record; if any part is rejected, nothing is recorded.

**Error cases:**

- **Assigning to a non-existent estate:** rejected; the owner must declare the
  estate first (S2.1).

## S4.4: Rebuild projections after a rule change

**Elaborates:** (engine/persistence behavior)
**Preconditions:** The owner changed a conformance rule (in code) and rebuilt the
binary.
**Actor:** Owner-operator.

**Main flow:**

1. The owner runs the rebuild command (S2.13).
2. The engine replays observations + decisions (optionally from the latest
   snapshot) and recomputes the register, findings, and scores (S2.3).
3. The result equals what a continuous computation would have produced (E6.4).

**Error cases:**

- **Adjudicated records:** remain pinned across the rebuild; only induced facts
  are recomputed (E6.6).

## S4.5: Track alignment over time

**Elaborates:** G5.5
**Preconditions:** Several surveys exist.
**Actor:** Owner-operator.

**Main flow:**

1. The owner queries coverage and conformance (S2.23).
2. They compare across surveys using retained history (S2.12, S2.19).
3. Waived items are shown as a separate bucket, not folded into conformance
   (S2.12).
