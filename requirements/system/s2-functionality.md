# S2: Functionality

Organized by the S1 component that drives each behavior. ADT stubs and
command-query tables appear inline under the Core requirements that define the
types. ADTs are at the **stub** stage (signatures and command-query tables, no
axioms yet) — appropriate for this elicitation phase; axioms are written later
when formalization-readiness conditions hold.

---

## Core (S1.1)

### S2.1: Domain model — estates and parcels

**Description:** Core defines the central domain types. An **estate** is a
first-class entity bundling **parcels** and carrying its own environment, title,
and spec/status. A **parcel** is a GCP resource as a domain entity, belonging to
exactly one estate.
**Trigger:** Estates are declared by the owner; parcels arise from surveys and
are classified into estates.
**Inputs:** Owner declarations; survey observations.
**Outputs:** The in-core domain model used by the engine.
**Rules:** Membership is a strict partition (E6.2); unassigned parcels belong to
the *commons*; environment and title are estate facts that parcels inherit with
override; a parcel that is *part of* another existing parcel, and has no
membership of its own, follows it, taking its estate, environment and title;
config is survey-only and never an estate/parcel command (it is observed, not
recorded).
**Relates to:** G3.1; E6.2; *estate*, *parcel*, *partition*, *spec/status* (E1).

```
Types: ESTATE, PARCEL, ENVIRONMENT, TITLE, SPEC, STATUS

Creators:
  declare_estate: NAME → ESTATE

Queries:
  name:         ESTATE → NAME
  environment:  ESTATE → ENVIRONMENT
  title:        ESTATE → TITLE
  spec:         ESTATE → SPEC
  status:       ESTATE → STATUS
  members:      ESTATE → SET[PARCEL]

Commands:
  set_environment:  ESTATE × ENVIRONMENT → ESTATE
  set_title:        ESTATE × TITLE → ESTATE
  set_spec_attr:    ESTATE × ATTR_KEY × ATTR_VALUE → ESTATE
  assign_parcel:    ESTATE × PARCEL → ESTATE
  remove_parcel:    ESTATE × PARCEL → ESTATE
```

Command-query table (ESTATE):

```
                       | name      | environment   | title     | members          | status
-----------------------+-----------+---------------+-----------+------------------+------------------
declare_estate(n)      | n         | unset         | unset     | empty            | derived (empty)
set_environment(e,v)   | —         | v             | —         | —                | recomputed
set_title(e,t)         | —         | —             | t         | —                | recomputed
set_spec_attr(e,k,v)   | —         | —             | —         | —                | recomputed
assign_parcel(e,p)     | —         | —             | —         | adds p (*)       | recomputed
remove_parcel(e,p)     | —         | —             | —         | removes p (*)    | recomputed

(*) and every part that follows p
```

```
Types: PARCEL, ESTATE, ENVIRONMENT, TITLE, IDENTITY

Creators:
  observe_parcel: IDENTITY → PARCEL
  observe_part:   IDENTITY × PARCEL → PARCEL   (a parcel that is part of another)

Queries:
  identity:        PARCEL → IDENTITY
  estate:          PARCEL → ESTATE        (assigned, or followed; else the commons)
  environment:     PARCEL → ENVIRONMENT   (effective: estate default, or override)
  title:           PARCEL → TITLE         (effective: estate default, or override)
  part_of:         PARCEL → PARCEL | none (survey-only; the parcel it is part of)
  config:          PARCEL → SET[OBSERVATION]   (survey-only; read, never set here)

Commands:
  assign_to_estate:    PARCEL × ESTATE → PARCEL
  set_environment_ovr: PARCEL × ENVIRONMENT → PARCEL
  set_title:           PARCEL × TITLE → PARCEL
```

Command-query table (PARCEL):

```
                          | identity | estate    | environment        | title             | part_of | config
--------------------------+----------+-----------+--------------------+-------------------+---------+------------
observe_parcel(id)        | id       | commons   | inherited (unset)  | inherited (orphan)| none    | from survey
observe_part(id,w)        | id       | w's       | w's                | w's               | w       | from survey
assign_to_estate(p,e)     | —        | e         | inherited from e   | inherited from e  | —       | —
set_environment_ovr(p,v)  | —        | —         | v (override)       | —                 | —       | —
set_title(p,t)            | —        | —         | —                  | t (override)      | —       | —
```

### S2.2: Register and recording with provenance

**Description:** Core maintains the **register** of authoritative **records** —
one resolved value per `(subject, fact)` with **provenance** (induced /
adjudicated / stale). Registered facts are membership, environment, and title.
**Trigger:** Induction from observations during reconciliation; adjudication by
the owner.
**Inputs:** Observations, decisions, rules.
**Outputs:** The register projection.
**Rules:** Records are resolved-and-stored, not recomputed on the fly; pinned
(adjudicated) records are defended against re-induction (E6.6); a record carries
enough provenance to distinguish classification drift from projection
disagreement.
**Relates to:** G3.1; E6.4, E6.6; *register*, *record*, *provenance* (E1).

```
Types: REGISTER, RECORD, SUBJECT, FACT, VALUE, PROVENANCE, SOURCE

Creators:
  empty_register → REGISTER

Queries:
  record_for:  REGISTER × SUBJECT × FACT → RECORD
  value:       RECORD → VALUE
  provenance:  RECORD → PROVENANCE

Commands:
  record_induced: REGISTER × SUBJECT × FACT × VALUE × SOURCE → REGISTER
  adjudicate:     REGISTER × SUBJECT × FACT × VALUE → REGISTER
  mark_stale:     REGISTER × SUBJECT × FACT → REGISTER
```

Command-query table (REGISTER / RECORD):

```
                              | record_for(s,f) exists | value      | provenance
------------------------------+------------------------+------------+----------------------
empty_register                | no                     | —          | —
record_induced(r,s,f,v,src)   | yes (if not pinned)    | v          | induced-from-src
adjudicate(r,s,f,v)           | yes                    | v          | adjudicated (pinned)
mark_stale(r,s,f)             | unchanged              | unchanged  | stale
```

### S2.3: Reconciliation engine (pure function)

**Description:** The engine computes `(observations, decisions, rules, specs) →
(register, findings, scores)` as a pure, deterministic function.
**Trigger:** A reconciliation pass (after a survey, after a decision, or on
explicit rebuild).
**Inputs:** The ground-truth streams and the rule/spec definitions.
**Outputs:** The materialized projections.
**Rules:** No side effects beyond returning outputs; same inputs always yield the
same outputs; rebuild from snapshot + replay must equal continuous computation
(E6.4).
**Relates to:** G3.4; E6.4; S1.1.

### S2.4: Drift detection — conformance

**Description:** Detect subjects that violate conformance rules and emit
conformance-drift findings.
**Trigger:** Reconciliation pass.
**Inputs:** Rules, register, observations.
**Outputs:** Conformance findings.
**Rules:** Day-one dominant signal; uses the multi-valued evaluation of S2.8.
**Relates to:** G3.2, G3.3; *conformance drift* (E1).

### S2.5: Drift detection — classification

**Description:** Detect where the register's value for a fact disagrees with a
fresh survey observation, and emit classification-drift findings.
**Trigger:** Reconciliation pass.
**Inputs:** Register, observations.
**Outputs:** Classification findings.
**Rules:** Only non-degenerate when the register value is adjudicated or stale
(otherwise the disagreement is really projection disagreement, S2.6); provenance
distinguishes the two.
**Relates to:** G3.2; *classification drift*, *provenance* (E1).

### S2.6: Drift detection — projection disagreement

**Description:** Detect where two or more projections disagree with each other
about the same fact, independent of the register, and emit
projection-disagreement findings.
**Trigger:** Reconciliation pass.
**Inputs:** Observations from multiple projection sources.
**Outputs:** Projection-disagreement findings.
**Rules:** One finding per pairwise disagreement (atomic; see S2.9).
**Relates to:** G3.2; *projection disagreement* (E1).

### S2.7: Drift detection — existence

**Description:** Detect where the register expects a parcel the survey cannot
find, or a surveyed parcel the register does not expect, and emit existence-drift
findings.
**Trigger:** Reconciliation pass.
**Inputs:** Register, observations, survey coverage.
**Outputs:** Existence findings.
**Rules:** Must consult survey coverage so "not observed" is never mistaken for
"absent" (E6.5); mostly meaningful once the model asserts desired existence.
**Relates to:** G3.2; E6.5; *existence drift* (E1).

### S2.8: Conformance rule evaluation (multi-valued)

**Description:** Evaluate each conformance rule against each applicable subject,
producing one of `not-applicable / pass / fail / waived / unknown`.
**Trigger:** Reconciliation pass.
**Inputs:** Rules (selector + predicate), register (for selectors), observations
(for predicates), waivers.
**Outputs:** Per-rule, per-subject results feeding findings (S2.4) and scoring
(S2.12).
**Rules:** Selector keys on registered facts; predicate reads surveyed facts and
the register; predicates may be scalar or aggregate (e.g., same-region across an
estate's members); `unknown` results from a missing/unavailable surveyor (E3.4)
and counts as a coverage gap, not a failure.
**Relates to:** G3.3; E3.4, E4.5; *conformance rule*, *coverage* (E1).

```
Types: RULE, SUBJECT, RESULT

Creators:
  define_rule: SELECTOR × PREDICATE → RULE

Queries:
  applies_to:  RULE × SUBJECT → BOOLEAN
  evaluate:    RULE × SUBJECT × REGISTER × OBSERVATIONS → RESULT
```

Command-query table (RULE — a read-only/specification type, no commands):

```
                       | applies_to(s)             | evaluate(s, …)
-----------------------+---------------------------+-------------------------------------------
define_rule(sel,pred)  | sel matches s             | not-applicable | pass | fail | waived | unknown
```

(RULE has queries but no commands — intentional: rules are defined in code and
are immutable at runtime, see E4.5/P2.)

### S2.9: Finding generation (atomic)

**Description:** Emit one finding per individual disagreement —
`(subject, fact, type, register-claim, observed-claim, evidence-fingerprint)` —
modeled on compiler diagnostics. Grouping/filtering is left to presentation.
**Trigger:** Reconciliation pass (from S2.4–S2.8).
**Inputs:** Detector outputs.
**Outputs:** Findings with stable identity `(subject, fact, type)`.
**Rules:** Never bundle multiple disagreements into one finding; resolving one
finding may spawn others on the next pass (iterative convergence).
**Relates to:** G3.2; *finding* (E1).

```
Types: FINDING, SUBJECT, FACT, DRIFT_TYPE, CLAIM, FINGERPRINT, STATE

Creators:
  detect: SUBJECT × FACT × DRIFT_TYPE × CLAIM × CLAIM × FINGERPRINT → FINDING

Queries:
  subject:        FINDING → SUBJECT
  fact:           FINDING → FACT
  drift_type:     FINDING → DRIFT_TYPE
  register_claim: FINDING → CLAIM
  observed_claim: FINDING → CLAIM
  fingerprint:    FINDING → FINGERPRINT
  state:          FINDING → STATE     (open | resolved | reopened)

Commands:
  resolve:  FINDING × OUTCOME → FINDING
  reopen:   FINDING → FINDING
```

Command-query table (FINDING):

```
                    | state     | fingerprint | (other queries)
--------------------+-----------+-------------+------------------
detect(s,f,t,rc,oc,fp) | open   | fp          | as supplied
resolve(fnd,outcome)| resolved  | —           | —
reopen(fnd)         | reopened  | —           | —
```

### S2.10: Adjudication and the decision lifecycle

**Description:** Let the owner resolve a finding with one of three outcomes —
**accept-reality** (re-record the register from the observation; provenance
becomes adjudicated), **accept-model** (raise a standing divergence; read-only,
so no remediation), or **waive** (record an acknowledged exception with reason
and optional expiry). Record a durable, append-only **decision**.
**Trigger:** Owner command via CLI/TUI.
**Inputs:** The finding, chosen outcome, optional reason/expiry.
**Outputs:** A decision appended to the decision stream; updated register
(accept-reality) or a standing-divergence item (accept-model) or a waiver
(waive).
**Rules:** Decisions are never deleted, only superseded (E6.3); a decision is
bound to the evidence fingerprint it was made against (S2.11); accept-model
produces a tracked standing divergence, not an action (E3.1, G6.1).
**Relates to:** G3.2; E3.1, E6.3; *adjudication*, *decision*, *standing
divergence*, *waiver* (E1).

```
Types: DECISION, FINDING, OUTCOME, FINGERPRINT, REASON, TIMESTAMP

Creators:
  decide: FINDING × OUTCOME × FINGERPRINT × REASON × TIMESTAMP → DECISION

Queries:
  finding:     DECISION → FINDING
  outcome:     DECISION → OUTCOME        (accept-reality | accept-model | waive)
  fingerprint: DECISION → FINGERPRINT
  reason:      DECISION → REASON
  decided_at:  DECISION → TIMESTAMP
  superseded:  DECISION → BOOLEAN

Commands:
  supersede: DECISION → DECISION
```

Command-query table (DECISION):

```
                          | outcome | fingerprint | superseded
--------------------------+---------+-------------+-----------
decide(fnd,o,fp,r,ts)     | o       | fp          | false
supersede(d)              | —       | —           | true
```

### S2.11: Evidence fingerprint and reopen-on-change

**Description:** Bind each decision to a **normalized** evidence fingerprint. On
a later survey, if the relevant observation's normalized form is unchanged, the
finding stays resolved (no nag); if it materially changes, the finding reopens.
**Trigger:** Reconciliation pass following a survey.
**Inputs:** New observations, prior decisions and their fingerprints.
**Outputs:** Reopened findings where evidence materially changed; suppressed
re-raising otherwise.
**Rules:** "Material" is defined by the fact's normalized form via value objects,
not raw value (so cosmetic churn does not reopen findings).
**Relates to:** G3.2; *evidence fingerprint*, *normalization* (E1).

### S2.12: Scoring — coverage, conformance, waivers

**Description:** Compute, per survey, **coverage** (fraction of facts
adjudicated/known) and **conformance** (fraction of applicable, evaluable,
non-waived rules passing), with **waivers** reported as a separate third bucket.
**Trigger:** Reconciliation pass; on query.
**Inputs:** Register, rule results (S2.8), waivers, survey coverage.
**Outputs:** Score values, retained per survey for trends.
**Rules:** Two separate axes (recall-like / precision-like); `unknown` is a
coverage gap, never a conformance failure; waivers never inflate conformance.
**Relates to:** G3.3; *coverage*, *conformance*, *waiver* (E1).

### S2.13: Rebuild and snapshot/compaction

**Description:** Rebuild the materialized projections by replaying the
ground-truth streams (optionally from the latest snapshot forward), and
periodically write a register snapshot so observations behind it can be
downsampled/truncated.
**Trigger:** Explicit rebuild command; scheduled or threshold-based snapshot.
**Inputs:** Observations, decisions, latest snapshot.
**Outputs:** Rebuilt register/findings/scores; new snapshots.
**Rules:** Rebuild must equal continuous computation (E6.4); decisions are never
pruned (E6.3); only observations behind a snapshot may be downsampled.
**Relates to:** G3.3; E6.3, E6.4; *snapshot/compaction*, *change-log* (E1).

### S2.14: Query and command API surface

**Description:** Core exposes a **query API** (estates, parcels, findings,
scores, freshness/coverage) and a **command API** (ingest a survey, record a
decision, trigger a rebuild). These are the only ways presentations read or
write.
**Trigger:** Calls from CLI, TUI, or sync mode.
**Inputs/Outputs:** As per each operation.
**Rules:** Core is the only writer of truth; presentations never bypass it to the
database; commands are transactional/idempotent (concurrency via Postgres).
**Relates to:** G3.4; S1.1; E6.3, E6.4.

---

## Surveyors (S1.2)

### S2.15: Cloud Asset Inventory survey

**Description:** Read the estate via CAI and translate results into `Observation`
values (existence, configuration, labels, hierarchy).
**Trigger:** Sync mode, or explicit on-demand survey.
**Inputs:** CAI API responses (read-only, ADC).
**Outputs:** Observations tagged with source = CAI and survey timestamp.
**Rules:** Read-only (E6.1); resilient to throttling/partial failure; emits only
CAI-visible parcels (E3.2).
**Relates to:** G4; E2.1, E3.2; *survey*, *observation* (E1).

### S2.16: Enrichment surveys (Monitoring, Billing)

**Description:** Query Monitoring and Billing for conformance facts CAI does not
carry (alerting presence, budget coverage), only where a rule needs them.
**Trigger:** Sync mode / on-demand survey.
**Inputs:** Monitoring and Billing API responses.
**Outputs:** Observations for the specific enrichment facts.
**Rules:** Only run where needed; absence of an enrichment surveyor yields
`unknown` for dependent rules (E3.4).
**Relates to:** E2.2, E2.3, E3.4.

### S2.17: Coverage recording

**Description:** Each survey records what it actually covered (which sources ran,
which scopes succeeded/failed).
**Trigger:** Every survey.
**Inputs:** Per-source success/failure during the survey.
**Outputs:** Coverage metadata attached to the survey.
**Rules:** Enables E6.5 (distinguish not-observed from absent) and honest
`unknown` accounting.
**Relates to:** E3.3, E6.5; *survey*, *coverage* (E1).

```
Types: SURVEY, COVERAGE, TIMESTAMP, OBSERVATION, SOURCE

Creators:
  begin_survey: TIMESTAMP → SURVEY

Queries:
  started_at:   SURVEY → TIMESTAMP
  coverage:     SURVEY → COVERAGE
  observations: SURVEY → SET[OBSERVATION]
  complete:     SURVEY → BOOLEAN

Commands:
  record_observation: SURVEY × OBSERVATION → SURVEY
  mark_covered:       SURVEY × SOURCE → SURVEY
  mark_failed:        SURVEY × SOURCE → SURVEY
  finish:             SURVEY → SURVEY
```

Command-query table (SURVEY):

```
                          | observations | coverage          | complete
--------------------------+--------------+-------------------+---------
begin_survey(ts)          | empty        | none              | false
record_observation(s,o)   | adds o       | —                 | —
mark_covered(s,src)       | —            | adds src=covered  | —
mark_failed(s,src)        | —            | adds src=failed   | —
finish(s)                 | —            | —                 | true
```

### S2.18: Observation production behind the surveyor port

**Description:** All surveyors produce the same `Observation` type behind the
surveyor port; core depends only on that port.
**Trigger:** Any survey.
**Inputs:** Source-specific data.
**Outputs:** Uniform observations.
**Rules:** A fake surveyor must satisfy the same port for tests (S6); core never
references GCP types.
**Relates to:** G3.4; S1.1, S1.2.

---

## Persistence adapter (S1.3)

### S2.19: Change-log fact storage

**Description:** Store observations and registered facts as change-log rows
(valid-from / valid-to), keyed on survey time, so unchanged facts are not
re-stored and diffs are queries.
**Trigger:** Survey ingest; register updates.
**Inputs:** Observations, records.
**Outputs:** Temporal fact rows.
**Rules:** Uni-temporal on survey time; decisions carry their own decision
timestamps (S2.20).
**Relates to:** G3.3; *change-log* (E1); E6.4.

### S2.20: Append-only decision log

**Description:** Persist decisions append-only, with decision timestamps; supersede
rather than overwrite.
**Trigger:** Adjudication command.
**Inputs:** Decisions.
**Outputs:** Durable decision history.
**Rules:** Never delete or prune decisions (E6.3).
**Relates to:** E6.3; *decision* (E1).

### S2.21: Materialized projection storage

**Description:** Store the register, findings, and scores as materialized
projections for fast query, marked as rebuildable.
**Trigger:** Reconciliation pass.
**Inputs:** Engine outputs.
**Outputs:** Queryable projections.
**Rules:** Always reconstructible from the ground-truth streams (E6.4).
**Relates to:** E6.4; S2.14.

### S2.22: Retention — snapshot and prune/downsample

**Description:** Periodically snapshot the register and downsample/truncate
observations behind the snapshot; retain full decision history.
**Trigger:** Scheduled or threshold-based.
**Inputs:** Streams, snapshots.
**Outputs:** Bounded storage with preserved rebuildability.
**Rules:** Only observations behind a snapshot may be pruned; decisions never
(E6.3); rebuild-from-snapshot must remain valid (E6.4).
**Relates to:** E4.2, E6.3, E6.4; *snapshot/compaction* (E1).

---

## CLI (S1.4)

### S2.23: Query commands

**Description:** One-shot commands to list/inspect estates, parcels, findings,
scores, and freshness/coverage.
**Trigger:** Owner invocation.
**Inputs:** Arguments/filters.
**Outputs:** Rendered results to stdout.
**Rules:** Read via core query API only.
**Relates to:** G5.2, G5.5; S3.1.

### S2.24: Adjudication commands

**Description:** Commands to adjudicate a finding (accept-reality / accept-model /
waive, with reason/expiry) and to classify parcels (assign to estate, set title,
set environment override), singly or as a selection by filter and/or explicit
parcels.
**Trigger:** Owner invocation.
**Inputs:** Finding/subject identifiers and outcome; for a selection, filters
and/or parcel identifiers.
**Outputs:** One or more decisions recorded via core command API.
**Rules:** Writes only through core commands (S2.14). A multi-parcel
classification is recorded all or nothing.
**Relates to:** G5.3, G5.4; S2.10.

### S2.25: Output formats

**Description:** Render results as human-readable text and as JSON for scripting.
**Trigger:** Output-format flag.
**Inputs:** Query results.
**Outputs:** Text or JSON.
**Rules:** JSON is stable enough to be the basis for a future MCP projection.
**Relates to:** G3.4, G6.2; S3.1.

---

## TUI (S1.5)

### S2.26: Estate navigation

**Description:** k9s-style keyboard navigation across estates → parcels →
findings, with filtering and selection.
**Trigger:** TUI session.
**Inputs:** Core query API; key input.
**Outputs:** Rendered interactive views.
**Rules:** Holds view state only; no domain state.
**Relates to:** G4, G5.2; S3.2; prior art: k9s.

### S2.27: Freshness/staleness display

**Description:** Always show how current the data is (last survey time, partial-
coverage warnings).
**Trigger:** Any view.
**Inputs:** Survey/coverage metadata via core query API.
**Outputs:** A visible freshness indicator.
**Rules:** Surfacing freshness is mandatory (E3.3); rendering never triggers a
survey.
**Relates to:** E3.3, E6.5.

### S2.28: Interactive adjudication

**Description:** Review a finding (model claim, reality claim, why they differ)
and adjudicate it inline.
**Trigger:** Owner action on a finding.
**Inputs:** Selected finding; chosen outcome.
**Outputs:** A decision via core command API.
**Rules:** Same command path as the CLI (S2.24).
**Relates to:** G5.3; S2.10.

### S2.29: On-demand survey (explicit)

**Description:** Let the owner trigger a survey from the TUI as an explicit
action, with progress feedback, running the same path as scheduled sync.
**Trigger:** Explicit owner action only.
**Inputs:** None beyond the action.
**Outputs:** A new survey and reconciliation.
**Rules:** Never triggered implicitly by opening a view (E3.3 design rule).
**Relates to:** G5.1; S2.31.

---

## Binary / composition root (S1.6)

### S2.30: Mode dispatch and composition root

**Description:** The single binary wires concrete adapters into core and
dispatches to sync, CLI, or TUI mode.
**Trigger:** Process invocation.
**Inputs:** Arguments/config.
**Outputs:** The selected mode running over a wired core.
**Rules:** One composition root; adapters chosen here, nowhere else.
**Relates to:** S1.6.

### S2.31: Scheduled sync mode

**Description:** A mode that performs a survey and reconciliation, intended to be
run on a schedule (cron/launchd).
**Trigger:** Scheduler.
**Inputs:** Wired surveyors and persistence.
**Outputs:** New observations and recomputed projections.
**Rules:** Same ingest path as on-demand survey (S2.29).
**Relates to:** G5.1; S2.15–S2.17.

### S2.32: Concurrency via Postgres

**Description:** Allow a scheduled sync and an interactive TUI to run as separate
processes sharing state through Postgres.
**Trigger:** Concurrent invocations.
**Inputs:** Shared database.
**Outputs:** Consistent shared state.
**Rules:** "Single writer" is logical (all writes via core commands); Postgres is
the concurrency boundary; commands transactional/idempotent.
**Relates to:** E2.6; S1.6; S2.14.
