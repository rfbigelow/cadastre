# Design: first-reconciliation

## Context

The ground-truth side exists: `core` holds observations, surveys, coverage,
parcel identity, the surveyor and persistence ports, and an ingest command;
`store/memory` and `store/postgres` implement the change-log; the CLI reads
parcels and freshness (see proposal.md — Why). This change adds the second
ground-truth stream (decisions) and everything derived from the two streams,
without persisting derivations. Constraints that shape it: the engine must be a
pure function (S2.3) and rebuild must equal continuous computation (E6.4);
decisions are append-only (E6.3); pins are defended (E6.6); the real estate has
no labels, so every mechanism must behave sensibly on an empty projection; the
Postgres port must not change, so the binary keeps building and running.

## Goals / Non-Goals

**Goals:**

- Fix the three shapes the next changes persist and render: the decision
  record, the finding identity + fingerprint, and the engine's input/output.
- Keep the engine free of I/O and time: everything it needs, including "now"
  for waiver expiry, is an explicit input.
- Make the whole S6.2 cycle runnable in a unit test with the fake surveyor and
  the in-memory store and decision log.

**Non-Goals:**

- No materialized projections, no snapshot, no rebuild command: projections
  are computed on read (S2.21/S2.13 later).
- No Postgres changes; no CLI changes beyond what compiles.
- No projection other than labels; no `stale` provenance; no scoring.

## Decisions

### D1: Package layout — model and engine in `core`, starter rules in `core/rules`

Domain types (estate, subject, record, register, rule interface, finding,
decision), the engine, and the decision-log port live in `core`. The three
starter rules live in `core/rules`, which imports `core`; the engine receives
rules as input, so `core` never imports `rules` and the dependency check from
first-survey still holds. The composition root passes `rules.Starter()`.
*Alternative rejected:* a separate `engine` package — the engine is the core;
splitting it invites a "core" that is only types.

### D2: Subjects and registered facts are distinct value objects

`Subject` is either a parcel identity or an estate name (one tagged value
type, ordered and comparable, so it can key maps and sort deterministically).
`RegisteredFact` is a closed enum — membership, environment, title — separate
from the surveyed `FactKey`; the two never share a namespace. A finding's fact
is a `FactRef`: a registered fact for classification drift, a rule name for
conformance drift. Values are typed (`EstateName`, `Environment`, `Title`) with
canonical forms, like the surveyed values.
*Alternative rejected:* reusing `FactKey` strings for registered facts — it
blurs "observed" and "determined", the distinction the whole register exists
to make.

### D3: One decision stream, supersession derived from order

A `Decision` carries: sequence (assigned by the log on append), decided-at,
kind, subject, fact, value (classifications, accept-reality), finding drift
type + fingerprint (adjudications), outcome, reason, optional expiry. Kinds:
`declare-estate`, `classify` (assign / set environment / set title, i.e. one
kind per registered fact), `adjudicate`. Its *key* is the finding identity for
adjudications and (subject, fact) for classifications. "Superseded" is a query:
a decision is superseded iff a later decision shares its key. Nothing is ever
updated in the log; E6.3 is structural.
*Alternative rejected:* an explicit `supersedes` pointer written at append time
— it is redundant with order and creates a second place the truth can drift.
*Alternative rejected:* a separate estate spec file — a third input to the
engine and to rebuild, for no gain while the owner is the only declarer.

### D4: The register holds asserted records; defaults are resolved on read

Resolution per (subject, fact): the effective classification decision (latest
by key) yields an adjudicated record; else label induction yields an induced
record; else no record, and the effective value is the default (commons /
unset / orphan) computed by the accessor. Membership induction requires the
named estate to be declared (a decision), so the register can never point at
an estate that does not exist and E6.2 stays total. Accept-reality is stored
as a `classify` decision, so it is indistinguishable from a manual
classification in the register — which is what "re-record from the
observation" means.
*Alternative rejected:* storing default records with provenance
`induced-from-default` — it makes "no one has said anything" look like a
determination and pads every query with 216 rows of nothing.

### D5: Engine shape — `Reconcile(Input) Output`, projections on read

`Input` = current fact rows (from the store), coverage of the latest survey,
the decision log in order, the rule set, the fact-supplier table (D6), and
`now`. `Output` = register, findings, and per-(rule, subject) results (kept for
scoring later). The engine sorts subjects and rules before iterating so output
is independent of map order and input order. `Service` builds `Input` from its
two ports and calls the engine inside every query that needs projections;
commands call it to validate (fingerprint match, estate declared) and then
append. Reconciling on every query is fine at personal scale (E4.2) and keeps
S2.21 a pure cache decision.
*Alternative rejected:* reconciling on ingest and caching in the service — that
is S2.21 without the durability, and it makes the service stateful.

### D6: Rules read through a recording fact view; unknown comes from a supplier table

A rule is `Name() string`, `AppliesTo(subject, RegisterView) bool`, and
`Evaluate(subject, Facts) Verdict`. `Facts` is a view the engine hands the
predicate; every read (registered fact, surveyed fact, members of an estate,
a member's fact) is recorded as an evidence tuple (subject, fact, canonical
value), and the engine derives the fingerprint from the sorted tuples — rules
never declare their inputs. Label reads are recorded per key (`labels/estate`)
even though the store holds one labels fact, so a change in an unrelated label
does not reopen a finding. A read of a surveyed fact that has no row returns
"absent" if some registered supplier for that fact key has covered the
subject's scope, and "unobservable" otherwise; a predicate that touches an
unobservable fact yields `unknown`. The supplier table (fact key → sources)
lives in `core` and currently says CAI supplies the starter vocabulary; a
test rule reading an unregistered key exercises `unknown` (E3.4).
*Alternative rejected:* rules listing the facts they consult — it drifts from
what the predicate actually reads, and aggregate rules cannot list members in
advance.

### D7: Finding identity, fingerprint, and derived state

Identity = (subject, fact ref, drift type). Fingerprint = SHA-256 over the
canonical, sorted evidence tuples of that evaluation (for classification drift:
the induced value's evidence, i.e. the label read). State is computed from the
effective adjudication for the identity: none → open; fingerprint equal and
(not a waiver, or a waiver with no expiry, or expiry > now) → resolved;
otherwise → reopened. Standing
divergences are the findings whose effective decision is accept-model and
whose state is resolved. Because state is derived, the S2.9 `resolve`/`reopen`
commands have no imperative form: they are what decisions and surveys do.
*Alternative rejected:* storing finding state — it is exactly the kind of
projection E6.4 says must be rebuildable, so it must be derivable anyway.

### D8: Command validation

`Adjudicate` reconciles, finds the finding by identity, rejects if absent
(nothing to adjudicate), rejects if the supplied fingerprint differs from the
current one, rejects accept-reality unless the finding's fact is a registered
fact, then appends. `AssignParcel` rejects undeclared estates and unknown
parcels (identity not in the current fact rows); `DeclareEstate` rejects
duplicates and the commons. All validation reads ground truth first, then
appends once; the in-memory log's append is atomic by construction, and the
port contract says the same for any implementation.
*Alternative rejected:* appending every command unvalidated and letting the
engine ignore decisions that do not apply — it would leave rejected commands
in the log (the adjudication spec requires that they leave no trace), bind
decisions to evidence the owner never saw (S2.10, S2.11), and allow a
membership decision naming an undeclared estate, which the partition (E6.2)
cannot resolve.

### D9: Ports — `DecisionLog` beside `Store`; Postgres untouched

```
type DecisionLog interface {
    Append(ctx, Decision) (Decision, error)   // assigns sequence, returns it
    All(ctx) ([]Decision, error)              // in sequence order
}
```
`Store` is unchanged. `Service` takes both. The composition root passes
`core.NoDecisions{}`, whose `All` is empty and whose `Append` returns
`ErrNoDecisionLog`; the CLI issues no decision commands in this change, so the
binary behaves exactly as before while `ListParcels` now goes through the
engine. The Postgres decision log is the next change.
*Alternative rejected:* widening `Store` — it would force a Postgres change
into this core-only milestone and conflate the two streams in one port.

### D10: Testing seams

The S6.2 cycle test lives in `core` and uses the fake surveyor, the memory
store, and the memory decision log. Determinism (S6.1) is tested by shuffling
observation order and by step-wise vs. one-shot reconciliation over the same
scripted sequence. The partition (S6.3) is tested by applying random command
sequences and asserting the invariant after each. Pin defense (S6.4), no-nag
and reopen (S6.5), multi-valued results (S6.6), and atomicity (S6.9) each get
a scenario-shaped test named after its spec scenario.
*Alternative rejected:* proving the cycle through the CLI or against Postgres
— S6.2 requires every flow to be exercised through the core API alone with a
fake surveyor and a test adapter, and this change leaves both the CLI and
`store/postgres` untouched, so neither can drive decisions yet.

## Risks / Trade-offs

- [Evidence recorded at whole-fact granularity reopens findings spuriously]
  → the recording view records label reads per key (D6); other starter facts
  are scalars.
- [Reconciling on every query gets slow as rules multiply] → personal scale
  (E4.2); S2.21 materializes the same `Output` when it matters.
- [The `estate` / `environment` label keys are guessed, since no labels exist]
  → they are two constants in `core`; changing them is a rebuild, like a rule
  change (E4.5), and induced records recompute on the next reconciliation.
- [The binary's empty decision log looks like a lie] → `NoDecisions` is
  explicit and errors on write; no command can reach it from the CLI yet.
- [`now` as an engine input makes waiver expiry depend on when you ask] →
  intended: state is a function of ground truth *and* the moment; tests pass a
  fixed clock.
- [Accept-reality rejected on conformance findings surprises the owner] → the
  rejection names waive as the outcome for "this is fine"; revisit if a
  conformance rule ever compares register to observation.

## Migration Plan

No schema or data change. The binary's behavior is unchanged for `sync`,
`parcels list`, and `freshness`; `parcels list` additionally returns effective
environment in JSON. The next change adds the Postgres decision log and wires
it in place of `NoDecisions`.

## Open Questions

- Whether `estate-single-location` should also ignore multi-region locations
  (`us`, `eu`) or treat them as regional — settled at implementation against
  the real location values; does not change specs or tasks.
- Decision sequence type (int64 vs. ULID) — a persistence detail for the next
  change; the in-memory log uses a counter.
