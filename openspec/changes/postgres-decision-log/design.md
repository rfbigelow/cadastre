# Design: postgres-decision-log

## Context

See proposal.md (Why). Current state:

- `core.DecisionLog` (core/ports.go) has two methods. `Append(ctx, Decision)
  (Decision, error)` assigns the sequence. `All(ctx) ([]Decision, error)`
  returns every decision in sequence order. The port comment requires appends
  to be atomic and the log to be append-only (E6.3).
- `core.Decision` (core/decision.go) is a comparable struct. Its fields are
  `Seq int64`, `DecidedAt`, `Kind`, `Subject`, `Fact FactRef`, `Value`,
  `Drift`, `Fingerprint`, `Outcome`, `Reason`, and `Expiry` (zero means
  none). `Subject` and `FactRef` have unexported fields. Their `String()`
  forms are for display: `FactRef.String()` returns the same text for the
  registered fact `title` and a rule named `title`.
- `core.Service` stamps `DecidedAt` with `now().UTC()` at nanosecond
  precision and stores waiver expiries as `Expiry.UTC()`. It sorts the log
  with `InSequence` before use, so no consumer depends on the order `All`
  returns (REVIEW.md, E6.4).
- `store/memory.DecisionLog` is the reference implementation: a counter-based
  sequence starting at 1, and `All` returns a copy.
- `store/postgres` applies the embedded `migrations/*.sql` files in filename
  order, one transaction per file, recording each in `schema_migrations`.
  `Store` wraps a `pgxpool.Pool`. Its tests use `freshStore(t)`, which
  creates a new database on a disposable Docker Postgres (or on
  `CADASTRE_TEST_DATABASE_URL`) and skips when neither is available.
- `cmd/cadastre/main.go` wires `core.NoDecisions{}`.
- Postgres `timestamptz` stores microseconds. Go `time.Time` carries
  nanoseconds and a location.

## Goals / Non-Goals

**Goals:**

- Store every field of every decision kind in Postgres, read it back exactly,
  and give the in-memory and Postgres logs one shared contract test.
- Enforce E6.3 in the database as a backstop to the code, which has no
  update or delete path.
- Keep `core` unchanged apart from, at most, documentation comments.

**Non-Goals:**

- Materialized projections (S2.21): reconciliation stays computed on read
  from `Store` plus `DecisionLog` on every query. No register, findings, or
  supersession table.
- CLI commands, golden-file changes, and estate or findings listings. Those
  belong to `first-adjudication`.
- Cross-process concurrency control for commands. Validate-then-append in
  `core.Service` stays as it is (see Risks).
- Removing `core.NoDecisions`. It stays as an explicit empty log for tests
  and for any future composition that wants one.

## Decisions

### D1: A new `decision-log` capability, not an extension of an existing one

Decision persistence gets its own capability spec. `observation-store`'s
purpose and requirements cover only the observation change-log and raw
payloads, so adding decisions there would blur the two ground-truth streams
that design D9 of `first-reconciliation` deliberately kept as separate ports.
`adjudication` owns the domain rules of decisions: outcomes, fingerprint
binding, and derived supersession. It does not own their storage. Its
requirement "The decision log is append-only and supersession is derived"
already states the behavior, and this change makes it durable without
changing its text.
*Alternative rejected:* adding requirements to `observation-store`. It would
make that capability a catch-all "persistence" spec.
*Alternative rejected:* MODIFIED requirements in `adjudication`. They would
mix storage scenarios (reopen, SQL update rejected) into domain rules, and
they would collide with `first-adjudication`, which is planned in parallel
and is likely to touch `adjudication`.

### D2: Sequence is an int64 identity column

`seq bigint generated always as identity primary key`. `Append` inserts the
row and reads the assigned `seq` with `RETURNING`, all in one statement, so
the assignment is atomic with the insert. This settles the open question in
`first-reconciliation`'s design ("Decision sequence type (int64 vs. ULID)")
without editing the archive.
Contract: sequences strictly increase. They are not necessarily contiguous,
because a failed insert consumes an identity value. The shared suite asserts
"strictly increasing", not `1, 2, 3`. The memory log's own existing test may
keep asserting contiguity, since its counter has no gaps.
*Alternative rejected:* ULID. It would buy distributed, coordination-free
ids, but there is a single writer at personal scale. It would need a type
change to `Decision.Seq` and the `Superseded` map, would order only to
millisecond plus randomness within a process, and would stop matching the
in-memory counter.
*Alternative rejected:* `serial` / `bigserial`. These are equivalent in
practice, but `generated always as identity` rejects a client-supplied
`seq`, and `fact_log` in `0001_init.sql` already uses identity.

### D3: One column per field, with explicit discriminators for `Subject` and `FactRef`

Migration `0002_decisions.sql` adds this table:

```sql
create table decisions (
    seq          bigint generated always as identity primary key,
    decided_at   timestamptz not null,
    kind         text not null check (kind in ('declare-estate', 'classify', 'adjudicate')),
    subject_kind text not null check (subject_kind in ('parcel', 'estate')),
    subject      text not null,              -- parcel full resource name or estate name
    fact_kind    text check (fact_kind in ('registered', 'rule')),  -- null: no fact
    fact         text not null default '',
    value        text not null default '',
    drift        text not null default '',
    fingerprint  text not null default '',
    outcome      text not null default '',
    reason       text not null default '',
    expiry       timestamptz,                -- null: no expiry
    check ((fact_kind is null) = (fact = ''))
);
```

Encoding: `subject_kind` and `subject` come from `Subject.Kind()` plus
`Parcel().String()` or `Estate()`. `fact_kind` and `fact` come from
`FactRef.Registered()` / `Rule()`, with a zero `FactRef` stored as null and
`''`. A zero `Expiry` is stored as null. Empty strings stay `''`. Decoding
rebuilds the values with `ParcelSubject(NewParcelIdentity(...))`,
`EstateSubject`, `RegisteredRef`, and `RuleRef`. A row that cannot be decoded
(an unknown `subject_kind` or an invalid parcel identity) makes `All` return
an error. This follows `store.go`'s "stored subject invalid" pattern; rows
are never skipped.
CHECK constraints cover only the adapter's own structural discriminators
(`kind`, `subject_kind`, `fact_kind`). Domain vocabularies that are meant to
grow (drift types, with projection and existence drift coming in S2.5/S2.6,
outcomes, and registered-fact and rule names) are validated by core commands,
not the schema, so adding a drift type needs no migration.
*Alternative rejected:* parsing `Subject.String()` / `FactRef.String()` back.
It needs a new core parser, and it is lossy for `FactRef`, where a rule named
`title` would read back as the registered fact `title`.
*Alternative rejected:* storing the whole decision as `jsonb`. The round trip
is easy, but it gives up column constraints, lets the stored shape drift
silently with the Go struct, and makes the table harder to query when S2.21
materializes projections.
*Alternative rejected:* CHECK constraints on `drift` and `outcome`. Every
new drift type would then need a migration, and core already rejects invalid
outcomes before appending.
*Alternative rejected:* an explicit `superseded` or `supersedes` column.
Supersession stays derived from order (`core.Superseded`, design D3 of
`first-reconciliation`). A stored column would be a mutable second copy of
the truth and would break the append-only guard (D5).

### D4: Times are normalized to UTC microseconds by every log

Both logs normalize `DecidedAt` and a non-zero `Expiry` to
`t.UTC().Truncate(time.Microsecond)` on `Append`, and return the normalized
decision. Postgres reads are scanned back with `.UTC()`, as `store.go`
already does. Then the decision `Append` returns is `==` to the one `All`
later returns, in both adapters, and the shared suite can compare whole
`Decision` values with `==`. It needs no tolerance. The memory log gains this
normalization, a few lines in `store/memory/decisions.go`, so the reference
and the Postgres log stay behaviorally identical. A sub-microsecond shift in
a waiver expiry has no observable effect.
*Alternative rejected:* normalizing in `core.Service.append`. Callers of the
port other than `Service`, such as the suite, would still get lossy round
trips from Postgres, and it would put a storage precision into core.
*Alternative rejected:* storing Unix nanoseconds as `bigint`. It is lossless
but gives up `timestamptz` semantics and SQL legibility for a precision
nobody needs.
*Alternative rejected:* comparing times with a tolerance in tests. That
weakens "lossless" into "approximately equal", and it does not fix the
`Append`-versus-`All` mismatch for real callers.

### D5: The database rejects UPDATE, DELETE, and TRUNCATE on `decisions`

The same migration adds one plpgsql function that raises an exception naming
E6.3 and the operation (`tg_op`), and two statement-level triggers:
`before update or delete on decisions for each statement` and `before
truncate on decisions for each statement`. Statement-level triggers fire even
when no row matches, so a stray `delete from decisions where false` fails
too. This fits `Migrate`'s one-transaction-per-file model unchanged.
`ALTER TABLE ... ADD COLUMN` is still allowed, so the schema can grow. A
future migration that needs to rewrite rows would have to drop the trigger
explicitly, which is visible in review (REVIEW.md gains a bullet for this).
*Alternative rejected:* revoking UPDATE, DELETE, and TRUNCATE privileges.
The binary connects with a single role that owns the table (the superuser
`postgres` in the dev compose file). An owner can re-grant to itself and a
superuser bypasses privileges, so a revoke would protect nothing without a
second role, which would complicate migrations and the DSN story.
*Alternative rejected:* `CREATE RULE ... DO INSTEAD NOTHING`. It silently
swallows the statement, so a bug would look like success. An error is the
point.
*Alternative rejected:* relying on code alone. It is cheap to add the
backstop now, while the table is new, and E6.3 is the one invariant whose
violation cannot be rebuilt from anything (E6.4 rebuilds projections from
decisions, not the other way round).
Limitation, accepted: a superuser can still `ALTER TABLE ... DISABLE TRIGGER`
or drop the table. The guard stops accidents and bugs, not a determined
owner.

### D6: Adapter shape: `postgres.DecisionLog`, obtained from the `Store`

```go
// store/postgres/decisions.go
type DecisionLog struct{ pool *pgxpool.Pool }
func (st *Store) DecisionLog() *DecisionLog
func (l *DecisionLog) Append(ctx context.Context, d core.Decision) (core.Decision, error)
func (l *DecisionLog) All(ctx context.Context) ([]core.Decision, error)
var _ core.DecisionLog = (*DecisionLog)(nil)
```

The log shares the store's pool. `Open` already runs every migration, so
there is still one connect-and-migrate path. `Append` is a single `insert ...
returning seq`, atomic without an explicit transaction. `All` is `select ...
order by seq`. The adapter has no other exported methods: no update, delete,
or prune (E6.3).
*Alternative rejected:* putting `Append` / `All` on `*Store` itself. It would
make one type implement two ports, blurring the separation design D9 chose,
and the method names say nothing about which stream they touch.
*Alternative rejected:* a separate `OpenDecisionLog(dsn)`. It would mean a
second pool and a second migration run per process for the same database.

### D7: A shared port-conformance suite in `store/decisionlogtest`

A non-`_test` package `store/decisionlogtest` exports
`Run(t *testing.T, fresh func(t *testing.T) core.DecisionLog)`. It runs
subtests, each on a fresh, empty log, that cover the scenarios of the
requirements "The decision log assigns increasing sequences" and "Every
decision kind round-trips losslessly". It also checks that mutating the slice
`All` returns does not change the log. `store/memory/decisions_test.go` and
`store/postgres/decisions_test.go` both call it. It lives under `store/` so
it is outside `core`'s import check (`core/arch_test.go`) and is never
imported by non-test code, so it never reaches the binary.
Scenarios that only Postgres can exhibit are tested in
`store/postgres/decisions_test.go` alone: a rejected append (an unknown
`kind` fails the CHECK constraint), reopening the database, supersession
after a restart through `core.Service`, and the UPDATE/DELETE/TRUNCATE
guard. The memory log never rejects an append and cannot be reopened.
Raw-SQL tests need the database's DSN, and `freshStore` returns only a
`*Store`. A new helper in the new test file (for example `freshDSN(t)`,
built on the existing `adminDatabase`) creates the database and returns its
DSN, so `store_test.go` is not edited.
*Alternative rejected:* duplicating contract tests per adapter. The two would
drift, and the point is to prove the Postgres log behaves like the
reference.
*Alternative rejected:* putting the suite in `core` as `core/coretest`. Core
packages should stay free of test-harness code, and the suite is about
adapters.

### D8: Composition root wires `st.DecisionLog()`

`cmd/cadastre/main.go` passes `st.DecisionLog()` to `core.NewService` in
place of `core.NoDecisions{}`, and the comment about design D9 is replaced.
No CLI command issues decision commands yet, so every existing command's
output and golden files are unchanged. The only effect visible from the
binary is the new `decisions` table in the database after the first run.

## Risks / Trade-offs

- [Identity values are allocated at insert time but become visible at commit,
  so two concurrent appenders could make seq 5 visible before seq 4] → Each
  append is a single autocommit statement, there is a single operator, and
  consumers sort by `Seq` (`InSequence`), so a later read always sees the
  final order. Supersession could briefly be computed without the
  in-flight decision, which is the same as reading a moment earlier.
- [Validate-then-append across processes: two processes could both pass
  validation, for example declaring the same estate twice] → Pre-existing in
  `core.Service`, and unchanged by this change. Closing it (an advisory lock
  or a serializable transaction spanning reconcile plus append) would change
  the port or Service shape. The owner accepted this risk at
  single-operator scale (2026-12-19); it is to be closed with the
  concurrency work (S2.32, milestone M5).
- [Time normalization changes the memory log's returned values] → Only
  sub-microsecond digits and the location change. Core already passes UTC.
  Existing core tests use whole-second clocks.
- [A future migration needs to backfill a decisions column] → It must
  `drop trigger` / recreate it explicitly in the same migration. REVIEW.md
  flags any migration touching the guard as needing an E6.3 justification.
- [Postgres tests skip silently without Docker, so the suite could pass
  vacuously] → Every task's check runs `make verify` with Docker running, and
  the report must show `store/postgres` tests ran (`go test -v -run
  Decision ./store/postgres` lists non-skipped tests).

## Migration Plan

`0002_decisions.sql` is additive. On the next `postgres.Open` against an
existing database, `Migrate` applies it in one transaction and records it in
`schema_migrations`. No data migration is needed, because no decisions were
ever persisted. Rollback means deploying the previous binary: it ignores the
`decisions` table, and `schema_migrations` keeps the row, so re-upgrading is
a no-op. No down-migration is provided, because dropping decisions would
violate E6.3.
