# Proposal: postgres-decision-log

## Why

`first-reconciliation` made decisions the third source of truth, but only in
memory: the binary wires `core.NoDecisions{}`, so every estate declaration,
classification, and adjudication is lost when the process exits, and the CLI
cannot record one at all. Step 1 of milestone M2's decision half is to make the
decision stream durable in Postgres behind the existing `core.DecisionLog`
port, with the append-only invariant (E6.3) enforced in the database as well as
in code. Step 2, the separate change `first-adjudication`, adds the CLI
commands that write and list decisions on top of this.

## What Changes

- **Append-only decision log in Postgres (S2.20, E6.3):** a new migration
  `0002_decisions.sql` adds a `decisions` table with an int64 identity
  sequence and one column per `core.Decision` field, plus database triggers
  that reject `UPDATE`, `DELETE`, and `TRUNCATE` on it.
- **Postgres adapter for the `DecisionLog` port:** `store/postgres` gains a
  `DecisionLog` type sharing the store's connection pool. `Append` inserts
  one row in one statement and returns the decision as stored, with its
  sequence. `All` returns every decision in sequence order. Every decision
  kind round-trips losslessly: estate declarations, classifications
  (membership, environment, title, accept-reality), and finding adjudications
  with fingerprint, outcome, reason, and optional expiry. The adapter has no
  update or delete path.
- **Shared port-conformance suite:** a small test-support package runs the
  same `DecisionLog` contract tests against the in-memory log and the
  Postgres log, so both adapters provably behave the same.
- **Composition root:** `cmd/cadastre` wires the Postgres decision log in
  place of `core.NoDecisions{}`. CLI behavior does not change. No CLI command
  writes decisions yet, so the binary's output is identical. Decisions written
  through core commands (today only in tests) now persist.
- **Docs:** README "Status" and REVIEW.md (E6.3: migrations must not weaken
  the decisions guard) are updated to match.

PEGS sections implemented: **S2.20** (append-only decision log), with
**E6.3** enforced in code and in the database. S2.19's note that decisions
carry their own decision timestamps is honored: `decided_at` is a column, not
survey time.

Deliberately deferred:

- **S2.21 materialized projections:** the register, findings, and scores stay
  computed on read from the two ground-truth streams. Nothing derived is
  stored.
- **S2.22 retention and snapshots:** decisions are never pruned in any case
  (E6.3).
- **S2.23 / S2.24 CLI commands** for estates, findings, adjudication, and
  classification belong to `first-adjudication`.
- Supersession stays derived from sequence order (`core.Superseded`). It is
  not a stored or mutable column.

## Capabilities

### New Capabilities

- `decision-log`: durable, append-only persistence of the decision stream.
  It covers sequence assignment and ordering, lossless round-trip of every
  decision kind, atomic append, survival across process restarts, and a
  database-level append-only guard. This is a new capability rather than an
  extension of `observation-store`, because that capability is scoped to the
  observation change-log, and rather than of `adjudication`, which owns the
  domain rules for decisions, not their storage (see design D1).

### Modified Capabilities

None. The `adjudication` requirement "The decision log is append-only and
supersession is derived" is unchanged; this change makes it hold durably. The
`runtime` requirement already says the Postgres adapters are wired in the one
composition root.

## Impact

- New: `store/postgres/migrations/0002_decisions.sql`,
  `store/postgres/decisions.go`, `store/postgres/decisions_test.go`,
  `store/postgres/decisions_conformance_test.go`, and a
  test-support package `store/decisionlogtest/` (non-`_test` package, imports
  `core` and `testing`).
- Changed: `store/memory/decisions_test.go` (it also runs the shared suite),
  `cmd/cadastre/main.go` (wiring), `README.md` (Status), `REVIEW.md` (E6.3
  bullet).
- Unchanged: `core/` (ports, `Decision`, `Service`), `cli/` and its golden
  files, and the `0001_init.sql` schema.
- Existing databases pick up the new table on the next `postgres.Open`,
  through the existing `Migrate`. No data migration is needed, because no
  decisions were ever persisted.
