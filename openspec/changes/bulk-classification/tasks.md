# Tasks: bulk-classification

## Dependencies and parallelism

The groups run in this order:

1. Group 1 (serial). It changes the `DecisionLog` port and every
   implementation of it together, so the build never breaks.
2. Groups 2, 3 and 4, in parallel.
3. Group 5, after group 2.
4. Group 6.

**Parallel-safe groups.** Groups 2, 3 and 4 touch disjoint files and depend
only on group 1, so each can go to its own worktree:

- Group 2: core selection and the batch command.
- Group 3: the Postgres batch rollback test.
- Group 4: docs.

Group 5 (CLI) depends on group 2's core API.

**Testing conventions.**

- Each test names the spec scenario it covers in a comment.
- Core and CLI tests use `store/memory` and `surveyor/fake` only.
- Only group 3 and the shared suite in group 1 touch Postgres. Its tests skip
  silently when Docker is not running, so start Docker before running group 1
  or group 3.
- Test clocks are microsecond-or-coarser (`t0`, `day(n)`), because both logs
  truncate decision times to microseconds.

**Locked tests.** While `.claude/state/tests-locked` exists, a hook blocks
edits to `*_test.go`. Write each group's tests before the lock is in place,
or ask the owner to lift it. Every test this change adds is in a new file,
except for these:

- the shared suite `store/decisionlogtest/decisionlogtest.go`, which is not a
  `_test.go` file
- `cli/refs_test.go`
- `cli/parcels_test.go`

**Done means.** Every task ends with `make verify` exiting 0, in addition to
the check it names.

## 1. Decision-log batch append (serial, first)

- **Touches:**
  - `core/ports.go`
  - `store/memory/decisions.go`
  - `store/postgres/decisions.go`
  - `store/decisionlogtest/decisionlogtest.go`
  - the new test file `core/ports_test.go`
- **Depends on:** nothing.

- [x] 1.1 Add `AppendAll(ctx, []Decision) ([]Decision, error)` to the
      `DecisionLog` port, with the contract comment from design D8.
      - Implement `NoDecisions.AppendAll`: an empty slice returns `nil, nil`,
        and any other slice returns `ErrNoDecisionLog`.
      - Verify with `core/ports_test.go` for the decision-log scenario "A log
        with no store rejects a batch".
      - Also check in that test that an empty batch succeeds.
- [x] 1.2 Implement `memory.DecisionLog.AppendAll`.
      - Factor the time normalization out of `Append` into one helper that
        both methods use.
      - Assign sequences in slice order under the one mutex.
      - Verify that `go test ./store/memory` passes, including the shared
        suite.
- [x] 1.3 Implement `postgres.DecisionLog.AppendAll` (D8).
      - Factor the subject and fact encoding and the normalization out of
        `Append`.
      - An empty slice returns without a transaction.
      - Otherwise run `BeginTx`, one `insert ... returning seq` per decision
        in order, then `Commit`.
      - Roll back on any error.
      - Verify that, with Docker running, `go test ./store/postgres` passes,
        including the existing rollback test and the shared suite.
- [x] 1.4 Add these subtests to `decisionlogtest.Run`, named after the
      decision-log scenarios:
      - "Batch sequences follow batch order"
      - "Batch times are normalized"
      - "Batch and single appends interleave"
      - "Empty batch changes nothing"

      Verify that, with Docker running, both `TestDecisionLogConformance`
      (Postgres) and the memory log's suite run them and pass.

## 2. Core selection and batch classification (parallel-safe with groups 3 and 4)

- **Touches:**
  - `core/parcel.go`
  - `core/service.go`
  - the new test file `core/service_batch_test.go`
- **Depends on:** group 1.

- [x] 2.1 Add `ParcelFilter` with `IsZero` and `Matches` to `core/parcel.go`,
      and the `Service.Parcels(ctx, ParcelFilter)` query (D2).
      - The estate is normalized.
      - An undeclared estate is rejected with `ErrEstateUndeclared`.
      - Results are in identity order.
      - Verify with tests for each scenario in parcels "Parcels can be
        selected by a filter".
- [x] 2.2 Extract the value checks of `AssignParcel`, `SetEnvironment` and
      `SetTitle` into one private helper (D5), keeping their errors and check
      order.
      - Verify that every existing core test passes unchanged, in particular
        `service_commands_test.go` and `service_properties_test.go`.
- [x] 2.3 Add `ParcelSelection`, `ParcelBatch`, `BatchPlan`, `BatchResult`,
      `ErrEmptySelection`, `ErrUnclassifiableFact`, and the
      `PlanParcelBatch` query (D3 to D7).
      - It reconciles once and validates in D5 order.
      - It forms the union of named parcels and filter matches, where a zero
        filter contributes none.
      - It splits the selection into record and skip by the
        adjudicated-record rule (D6).
      - Verify with tests for these adjudication scenarios:
        - "A batch can be planned without recording", all three scenarios
        - "An empty selection is rejected", both scenarios
        - every scenario of "Parcels already recorded with the value are
          skipped", asserted on the plan
- [x] 2.4 Add the `ClassifyParcels` command.
      - It uses the same plan computation from a single reconcile.
      - It reads the clock once and stamps every decision with that time.
      - It sorts the decisions by identity and calls `AppendAll` once.
      - When nothing is to be recorded it skips `AppendAll` and succeeds.
      - Verify with tests for every remaining scenario in the adjudication
        delta, among them "Batch decisions replay like single decisions",
        "Sequence follows parcel identity" and "A later parcel is not
        classified".
      - Verify "A failed append leaves no partial batch" with a local
        `failingLog` whose `AppendAll` errors. For that scenario, assert that
        `All()` is unchanged.

## 3. Postgres batch atomicity (parallel-safe with groups 2 and 4)

- **Touches:** the new file `store/postgres/decisions_batch_test.go`.
- **Depends on:** group 1.

- [x] 3.1 Add `TestDecisionRejectedBatchLeavesLogUnchanged` for the
      decision-log scenario "Rejected batch leaves the log unchanged".
      - Declare one estate.
      - Call `AppendAll` with two valid classify decisions followed by one
        whose kind is `bogus`, and expect an error.
      - Check that `All()` equals the log before the call.
      - Check that the next `Append` gets a sequence greater than every
        earlier one.
      - Verify that it passes with Docker running. Also verify that it fails
        if `AppendAll` is temporarily changed to insert outside a
        transaction, and record that check in the PR description.

## 4. Docs (parallel-safe with groups 2 and 3)

- **Touches:** `README.md` and `REVIEW.md`.
- **Depends on:** group 1. It can be written against the design.

- [x] 4.1 Update the README "Status" paragraph to mention the
      `parcels bulk assign|set-environment|set-title` commands with selection
      flags and `--dry-run`, the all-or-nothing batch, and the `parcels list`
      `--asset-type` and `--location` filters. Verify that the paragraph
      names only commands this change adds or that already exist.
- [x] 4.2 Add two bullets to REVIEW.md.
      - Under the E6.3 blocker: a multi-decision core command that appends
        through more than one `Append`/`AppendAll` call, or an `AppendAll`
        implementation that is not a single transaction, is a blocker,
        because a rejected batch must leave no trace.
      - Under "worth mentioning": a bulk CLI command whose `--dry-run` does
        not go through the core plan query, or a selection whose zero filter
        selects every parcel.

      Verify that `openspec validate --all --strict` still passes and the
      bullets name the D-numbers they enforce.

## 5. CLI bulk commands (after group 2)

- **Touches:**
  - `cli/refs.go`
  - `cli/parcels.go`
  - the new file `cli/bulk.go`
  - `cli/refs_test.go` and `cli/parcels_test.go`
  - the new file `cli/bulk_test.go`
  - new golden files `cli/testdata/parcels_bulk_*.golden`
- **Depends on:** group 2.
- **Order:** these tasks are serial, because they share `parcels.go`.
- **Not touched:** `cli/cli.go`, `cli/cli_test.go`, `cli/render.go`, and every
  existing golden file.

- [x] 5.1 Add `resolveParcels(ctx, svc, refs)` to `refs.go` (D12).
      - It lists the parcels once and uses the same per-reference rule as
        `resolveParcel`, through a shared helper.
      - It fails on the first bad reference, in argument order.
      - It deduplicates its result.
      - Verify with tests in `refs_test.go` covering: two references
        resolved, `vm` and `instances/vm` deduplicated to one, an ambiguous
        reference reporting its candidates, and an unknown reference
        rejected.
- [x] 5.2 Switch `parcels list` to `svc.Parcels` and add `--asset-type` and
      `--location` (D2).
      - Verify with a test for the cli scenario "Listing by asset type and
        location" in `parcels_test.go`.
      - Verify that every existing `parcels list` test and
        `parcels_list.golden` are unchanged.
- [x] 5.3 In `bulk.go`, add `a.parcelsBulkCmd(output)` with `assign`,
      `set-environment` and `set-title` (D10), plus the batch DTO and the
      text and JSON echo (D11). Register it in `parcelsCmd` in `parcels.go`.
      - The last positional argument is the value.
      - The flags are `--asset-type`, `--location`, `--estate` and
        `--dry-run`.
      - `set-title` parses the title before connecting.
      - A real run calls only `ClassifyParcels`, and `--dry-run` calls only
        `PlanParcelBatch`.
      - Verify with tests in `bulk_test.go` for every scenario in these cli
        requirements:
        - "Parcels are classified in bulk from the command line"
        - "Every bulk reference must resolve before anything is recorded"
        - "Bulk rejections exit non-zero and record nothing"
        - "A bulk command can be previewed with a dry run"
        - "A bulk command echoes the batch it recorded"
        - the "Bulk command output as JSON" scenario of "Output renders as
          text or JSON"
      - Every rejection test asserts `logUnchanged`.
      - Fix the text layouts in the golden files `parcels_bulk_assign.golden`,
        `parcels_bulk_dry_run.golden` and `parcels_bulk_skipped.golden`. Use a
        local fake surveyor (routes, a subnetwork, and `/instances/vm` beside
        `/disks/vm`) built with `fakeResource`.
- [x] 5.4 Verify the cli scenario "Single-parcel command output is unchanged"
      with two checks:
      - `git diff --exit-code cli/testdata/parcels_assign.golden` shows the
        file unchanged.
      - The existing JSON echo test of `parcels assign` in `parcels_test.go`
        passes unmodified.
- [x] 5.5 Add `TestBulkCommandsNeverSurvey` to `bulk_test.go` for the existing
      cli requirement "Commands never survey". `workflow_test.go` enumerates
      commands and expects exactly one decision each, so it is not edited.
      - Run each bulk verb, real and `--dry-run`, on a fixture whose
        surveyor factory records being built.
      - Verify the test passes and asserts `surveyorsBuilt` stays false.

## 6. Integration check

- [x] 6.1 Run `openspec validate bulk-classification --strict` and `make
      verify` with Docker running, so the Postgres tests run rather than
      skip. Paste both outputs into the PR. Both must exit 0.
- [x] 6.2 Owner-run acceptance, not automated: it needs a database already
      synced from the real estate, and it never runs `sync` itself. Use a
      binary built from the branch against the dev Postgres
      (`docker compose up -d`).
      - Run `estates declare networking`.
      - Run `parcels bulk assign networking --asset-type
        compute.googleapis.com/Route --estate commons --dry-run`, and check
        that it lists the routes and records nothing.
      - Run the same command without `--dry-run`.
      - Run it again unchanged, and check that it is rejected as an empty
        selection with the log unchanged.
      - Run `parcels bulk assign networking --asset-type
        compute.googleapis.com/Route` (no estate filter), and check that it
        reports every route as skipped with 0 recorded.
      - Verify that `parcels list --estate networking` lists exactly the
        routes.

## Workflow follow-up

- After review, archive the change with `openspec archive bulk-classification`
  and sync its deltas into `openspec/specs/`.
- S2.24 was reworded in the planning PR (owner decision, 2026-12-20); no
  requirements edit remains for this change.
