# Proposal: first-reconciliation

## Why

The first survey proved the ground-truth side: real observations flow through
the surveyor port into a change-log. Nothing yet turns them into a *model*. This
change builds M1 (P3): the domain model of estates and parcels, the register of
title with provenance, the pure reconciliation engine, multi-valued conformance
rules, atomic findings, and the owner's adjudication — the **first
reconciliation** of the estate against a declared model. It is done core-only,
proven through the S6.2 full cycle (ingest → reconcile → findings → adjudicate
→ re-reconcile) with the fake surveyor and the in-memory store, so the
conceptual model is exercised and stable before it is persisted in Postgres or
exposed in the CLI.

Two facts about the real estate shape the scope: the 216 surveyed parcels carry
**no labels at all** (E4.1's "partial projections" is, today, "none"), and M2's
survey/persistence half already exists. So induction is built as a general
label-convention mechanism that is honestly empty on day one, and the model
starts fully adjudicated; conformance drift (S2.4) is the day-one signal exactly
as S4.1 predicts.

## What Changes

- **Estates and the partition (S2.1):** owner-declared estates carrying
  environment and title; parcels assigned to exactly one estate (the commons by
  default), with environment inherited from the estate and overridable per
  parcel; title on parcels and estates.
- **Register with provenance (S2.2):** one resolved record per (subject, fact)
  for the registered facts membership, environment, title; provenance
  `induced-from-<source>` or `adjudicated`; adjudicated records are pinned and
  defended (E6.6).
- **Pure reconciliation engine (S2.3):** `(observations, decisions, rules) →
  (register, findings)`, deterministic, side-effect free, order-insensitive over
  observations. Projections are computed on read in this change; materializing
  them (S2.21) is a later cache, not a behavior change.
- **Induction from labels:** membership from an `estate` label naming a declared
  estate; parcel environment override from an `environment` label. No other
  projection in this change.
- **Conformance rules (S2.8) and conformance drift (S2.4):** selector +
  predicate rules evaluated to `not-applicable | pass | fail | waived |
  unknown`, with evidence recorded per evaluation. Three starter rules ship in
  code: every parcel is assigned out of the commons; every parcel has an
  effective environment; an estate's members share one location (aggregate).
- **Classification drift on pinned records (S2.5, pulled forward, partial):**
  the pinned-record case only — a fresh induction disagreeing with an
  adjudicated record raises a finding instead of overwriting (E6.6 is a hard
  invariant every change must preserve, so it cannot wait for M4). The `stale`
  provenance case stays deferred.
- **Atomic findings (S2.9) with evidence fingerprints (S2.11):** one finding per
  divergence with stable identity (subject, fact, type), register and observed
  claims, and a fingerprint over the normalized evidence consulted; state
  `open | resolved | reopened` is *derived* from decisions and fingerprints.
- **Adjudication and decisions (S2.10):** accept-reality / accept-model / waive
  (reason, optional expiry), bound to the fingerprint the owner saw; all owner
  declarations (declare estate, assign parcel, set title, set environment) are
  decisions too, so there are exactly two ground-truth streams and one replay
  (E6.4). Decisions are append-only; supersession is derived from order, never
  by mutation (E6.3).
- **Core API (S2.14):** commands `declare estate`, `assign parcel`, `set title`,
  `set environment`, `adjudicate`; queries `estates`, `estate`, `parcels`
  (now register-aware), `findings`, `record`. A decision-log port beside the
  observation store; in-memory implementation. The Postgres adapter and the CLI
  are **not** changed: the binary wires an empty decision log, so `parcels
  list` keeps rendering the commons until the next change persists decisions.

### PEGS coverage

- **Implements:** S2.1 (all but `set_spec_attr`), S2.2, S2.3, S2.4, S2.5
  (pinned-record case), S2.8, S2.9, S2.10, S2.11, S2.14 (commands: declare,
  assign, set title/environment, adjudicate; queries: estates, parcels,
  findings, record). Interfaces: S3.3. Verified by S6.1 (continuous vs replay),
  S6.2, S6.3, S6.4, S6.5, S6.6 (all but scoring), S6.9.
- **Deliberately defers:** S2.5 `stale` provenance; S2.6 projection
  disagreement (only one projection exists); S2.7 existence drift; S2.12
  scoring; S2.13 rebuild/snapshot (no materialized projections to rebuild
  yet); S2.16 enrichment; S2.20 Postgres decision log; S2.21 projection
  storage; S2.22 retention; S2.24 CLI adjudication and classification; S2.23
  findings/estates queries in the CLI; S2.26–S2.29 TUI; S2.32. Within S2.1:
  generic estate spec attributes (`set_spec_attr`); estate status beyond
  member count and open findings. Within S2.14: the rebuild command.

## Capabilities

### New Capabilities

- `estates`: owner-declared estates with environment and title; the membership
  partition over parcels with the commons as default; environment inheritance
  and per-parcel override; spec/status view of an estate (S2.1, E6.2).
- `register`: records for the registered facts (membership, environment,
  title) with provenance; induction from the label convention; pinned records
  defended against re-induction (S2.2, E6.6).
- `reconciliation`: the pure engine mapping ground truth and rules to the
  register and findings; determinism and replay equality; conformance drift
  and pinned-record classification drift detection (S2.3, S2.4, S2.5 partial,
  E6.4).
- `conformance-rules`: selector + predicate rules evaluated multi-valued
  against the register and surveyed facts, scalar and aggregate, with
  `unknown` for unobservable facts; the three starter rules (S2.8, E3.4, E4.5).
- `findings`: atomic findings with stable identity, claims, evidence
  fingerprint, and derived lifecycle state; reopen on materially changed
  evidence, silence on cosmetic churn (S2.9, S2.11).
- `adjudication`: decisions as the third source of truth — adjudication
  outcomes and owner classifications — append-only, superseded never deleted,
  bound to evidence; the decision-log port (S2.10, S2.14, E6.3).

### Modified Capabilities

- `parcels`: "every parcel belongs to the commons pending adjudication" becomes
  "every parcel belongs to exactly one estate as the register determines,
  commons by default"; parcel listing now reports the registered estate, title,
  and effective environment rather than constants.

## Impact

- `core` grows the domain model (estate, subject, record, register, rule,
  finding, decision), the engine, and the decision-log port; a `core/rules`
  package holds the starter rules. No new external dependencies.
- `store/memory` gains a decision log. `store/postgres` is untouched (its port
  is unchanged); the decision log for Postgres is the next change. The
  composition root wires an empty decision log.
- The `parcels` query result gains effective environment; the CLI keeps its
  current columns. Sync mode is unchanged: reconciliation runs on read, not on
  ingest, until projections are materialized.
- Establishes the engine's input/output shapes, the decision schema, and the
  finding identity/fingerprint scheme — the three things the next changes
  (Postgres decision log + projections, CLI adjudication) persist and render.
