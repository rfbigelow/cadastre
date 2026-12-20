# Tasks: postgres-decision-log

Dependency order: (1 ∥ 2) → (3 ∥ 4) → 5.

- Groups 1 and 2 touch disjoint files and depend on nothing, so they are
  **parallel-safe** with each other.
- Groups 3 and 4 touch disjoint files. 3 depends on 1 and 2, and 4 depends on
  2, so they are **parallel-safe** with each other once 1 and 2 have landed.
- Group 5 is the integration check only.

Every task ends with `make verify` exiting 0 **with Docker running**, so the
`store/postgres` tests execute instead of skipping, in addition to the
task-specific check it names. New tests are new files or new functions. No
existing test is weakened (CLAUDE.md: fix the code, not the test). If
`.claude/state/tests-locked` exists, ask the orchestrator to lift it before
writing `_test.go` files.

## 1. Shared conformance suite and memory log normalization (parallel-safe with group 2)

Touches: `store/decisionlogtest/decisionlogtest.go` (new),
`store/memory/decisions.go`, `store/memory/decisions_test.go`. Depends on:
nothing. Disjoint from every file group 2 touches.

- [ ] 1.1 Create package `store/decisionlogtest` (non-`_test`, imports only
      `core`, `context`, `testing`, `time`) exporting `Run(t *testing.T,
      fresh func(t *testing.T) core.DecisionLog)`, per design D7. Each subtest
      gets a fresh, empty log and is named after the `decision-log` spec
      scenario it checks:
      "Sequences increase in append order", "Read order is sequence order",
      "Estate declaration round-trips", "Classifications round-trip" (a
      parcel membership, an estate environment, and a parcel title),
      "Accept-reality round-trips", "Waiver with expiry round-trips",
      "Adjudication without expiry reads back with no expiry", "Rule reference
      stays distinct from a registered fact" (rule named `title`), and "Times
      are kept to microsecond precision in UTC" (a nanosecond, non-UTC
      `DecidedAt` and `Expiry`). It also checks that mutating the slice `All`
      returns does not change the log. Round-trip checks compare whole
      `core.Decision` values with `==` against the decision `Append`
      returned, and assert that sequences are strictly increasing, not
      contiguous (design D2). Verify with `go vet ./store/decisionlogtest`
      and `go build ./...`
- [ ] 1.2 Normalize `DecidedAt` and a non-zero `Expiry` to
      `UTC().Truncate(time.Microsecond)` in `memory.DecisionLog.Append`,
      returning the normalized decision (design D4). Add
      `TestDecisionLogConformance` to `store/memory/decisions_test.go`,
      calling `decisionlogtest.Run` with `memory.NewDecisionLog()`. Leave
      `TestDecisionLogOrdering` and `TestNoDecisionsRejectsAppends` unchanged.
      Verify that `go test ./store/memory -run Decision -v` shows every
      suite subtest passing, and that `go test ./core` still passes, which
      shows the normalization changes no core behavior

## 2. Postgres migration and adapter (parallel-safe with group 1)

Touches: `store/postgres/migrations/0002_decisions.sql` (new),
`store/postgres/decisions.go` (new), `store/postgres/decisions_test.go`
(new). Depends on: nothing. Disjoint from every file group 1 touches.

- [ ] 2.1 Write `0002_decisions.sql`: the `decisions` table exactly as design
      D3 specifies (identity `seq`, discriminator columns, CHECKs only on
      `kind`, `subject_kind`, `fact_kind`, and the `fact_kind`/`fact`
      consistency check, nullable `expiry`), and the append-only guard from
      design D5 (a plpgsql function raising an exception that names E6.3 and
      `tg_op`, a statement-level `before update or delete` trigger, and a
      statement-level `before truncate` trigger). Verify only against the
      disposable test database, never the docker-compose dev database:
      `TestMigrationsApply` passes with Docker running, and the guard tests in
      2.3 exercise the triggers. Do not run the binary against the dev
      database until the migration file is final. `Migrate` records
      `0002_decisions.sql` as applied there and silently skips any later
      edit to it
- [ ] 2.2 Implement `postgres.DecisionLog` and `(*Store).DecisionLog()` in
      `store/postgres/decisions.go` per design D6. `Append` normalizes times
      (D4), encodes `Subject` and `FactRef` with their discriminators and a
      zero `Expiry` as NULL (D3), and runs one `insert ... returning seq`.
      `All` runs `select ... order by seq`, decodes the discriminators, scans
      times with `.UTC()`, and returns an error on an undecodable row. Add
      the compile-time assertion `var _ core.DecisionLog =
      (*DecisionLog)(nil)`. There are no other exported methods. Verify with
      `go build ./...` and `go vet ./store/postgres`
- [ ] 2.3 Add `store/postgres/decisions_test.go` with a `freshDSN(t)` helper
      built on the existing `adminDatabase` (it creates a database and
      returns its DSN; `store_test.go` is not edited), plus the
      Postgres-only scenario tests from design D7, each named after its
      spec scenario:
      "Rejected append leaves the log unchanged" (an unknown `Kind` fails,
      `All` is unchanged, and the next valid append's seq exceeds all
      earlier ones); "Log is identical after reopening the database" (append,
      `Close`, `postgres.Open` the same DSN, and `All` is equal);
      "Supersession is derived after a restart" (build a `core.Service` over
      the Store and its `DecisionLog()` with `rules.Starter()`,
      `core.StarterSuppliers(core.SourceCAI)`, and a fixed `WithClock`;
      `DeclareEstate("payments")`, then `SetEnvironment` `dev` then `prod`;
      reopen; a new Service's `Decisions` shows three decisions with only the
      `dev` one superseded, and `Record(EstateSubject("payments"),
      FactEnvironment)` is `prod`); and "Update is rejected", "Delete is
      rejected", "Truncate is rejected" (raw SQL through a `pgxpool` on the
      DSN fails, and `All` is unchanged). Verify that `go test ./store/postgres
      -run Decision -v` with Docker running lists these tests as PASS, not
      SKIP

## 3. Postgres runs the shared suite (parallel-safe with group 4)

Touches: `store/postgres/decisions_conformance_test.go` (new). Depends on:
groups 1 and 2.

- [ ] 3.1 Add `TestDecisionLogConformance` to
      `store/postgres/decisions_conformance_test.go`, calling
      `decisionlogtest.Run` with a `fresh` function that opens
      `freshStore(t).DecisionLog()`. Verify that `go test ./store/postgres -run
      DecisionLogConformance -v` with Docker running shows every suite
      subtest as PASS, the same set that passes for `store/memory`

## 4. Composition root and docs (parallel-safe with group 3)

Touches: `cmd/cadastre/main.go`, `core/ports.go` (comments only),
`README.md`, `REVIEW.md`. Depends on: group 2.

- [ ] 4.1 In `cmd/cadastre/main.go`, pass `st.DecisionLog()` to
      `core.NewService` in place of `core.NoDecisions{}`, and replace the
      design-D9 comment (design D8). Verify that `go build -o cadastre
      ./cmd/cadastre` succeeds, that `go test ./cli` passes with no golden
      file changes (`git status cli/testdata` is clean). Only after groups 2
      and 3 have passed and `0002_decisions.sql` is final, run a single smoke
      check against the dev compose database: `cadastre parcels list --db
      <dev compose DSN>` prints the same output as before and `\d decisions`
      shows the table and both triggers
- [ ] 4.2 Update doc comments in `core/ports.go`, without code changes:
      `DecisionLog` states the time-normalization contract (UTC, microsecond)
      and that sequences are strictly increasing but not necessarily
      contiguous. `NoDecisions` no longer says the composition root wires it.
      Verify that `go test ./core` passes, including `TestCoreImportsOnlyStdlib`
- [ ] 4.3 Update README "Status": decisions now persist in Postgres
      (append-only, guarded in the database), and the CLI commands that write
      them come with `first-adjudication`. Add to REVIEW.md's E6.3 blocker:
      "a migration that drops, disables, or bypasses the `decisions`
      append-only triggers, or that updates or deletes decision rows". Verify
      by reading both files against design D5 and D8

## 5. Integration check

Touches: nothing new.

- [ ] 5.1 With Docker running, run `make verify` and
      `openspec validate --all --strict`. Both must exit 0. Paste the
      `make verify` output, and confirm with `go test ./store/postgres -v -run
      Decision` that no decision test was skipped

## Workflow follow-up

- Open a pull request from `docs/plan-decision-log-and-adjudication` (or the
  implementation branch the orchestrator chooses) per CLAUDE.md's Git
  workflow. Do not commit to `main`.
- After review, archive the change so `openspec/specs/decision-log/spec.md`
  is created from the delta.
