# Design: bulk-classification

## Context

See proposal.md, Why. Current state:

- **Core single-parcel commands.** `core/service.go` has `AssignParcel`,
  `SetEnvironment` and `SetTitle`. Each one reconciles, validates against the
  register (`Exists`, `Declared`, `checkClassifiable`), and appends one
  decision through `svc.append`. `svc.append` stamps `svc.now().UTC()` and
  calls `DecisionLog.Append`.
- **The decision-log port.** `core/ports.go` defines `DecisionLog` with
  `Append` and `All`. It has three implementations: `core.NoDecisions`,
  `store/memory.DecisionLog`, and `store/postgres.DecisionLog`. Postgres
  appends with one `insert ... returning seq`, and a `var _ core.DecisionLog`
  assertion pins it to the port. Both logs normalize times to UTC
  microseconds.
- **The shared contract suite.** `store/decisionlogtest.Run` holds the
  contract for both logs. Postgres has its own rollback test,
  `TestDecisionRejectedAppendLeavesLogUnchanged`, which relies on the
  database rejecting an unknown kind. The memory log accepts any content.
- **The CLI.** `cli/parcels.go` has `parcels list|assign|set-environment|set-title`.
  `cli/refs.go` resolves one parcel reference (full identity or whole-segment
  suffix) against `ListParcels`. `cli/render.go` holds `decisionDTO` and
  `decisionLine`, the single-decision echo, and fixes its JSON shape.
- **The register.** `Register.Record(subject, fact)` returns the record and its
  provenance (induced or adjudicated). `Register.Parcels()` is in identity
  order.

The constraints carry over from `first-adjudication`:

- S3.1: the CLI is stateless.
- S2.14: core is the only writer, and a rejected command leaves no trace.
- E6.3: the log is append-only, so a partial batch can never be compensated
  for, only prevented.
- REVIEW.md: changing the type of a JSON shape is a breaking change.

## Goals / Non-Goals

**Goals:**

- Classify a selection of parcels with one core command whose decisions land
  all together or not at all.
- Put selection in core, so the CLI, the dry run and the future TUI share one
  definition.
- Leave the engine, the decision schema, the single-parcel commands, and
  their CLI output untouched.

**Non-Goals:**

- No standing rules. No new decision kind or column, and no migration.
- No bulk adjudication of findings and no bulk estate commands.
- No closing of the gap between validating and appending (see Risks).
- Out of scope, as the owner asked:
  - free-text validation
  - `decisions list`
  - `findings list --standing`
  - freshness headers

## Decisions

### D1: Snapshot semantics

A batch resolves its selection to the concrete parcels that exist and match
at command time. It records one ordinary `classify` decision per parcel and
records nothing about the selection itself. Replaying the log therefore needs
no new code, and E6.4 holds trivially (adjudication spec "Batch decisions
replay like single decisions"). A parcel first surveyed later lands in the
commons with title orphan, like any new parcel.

*Alternative rejected:* **a standing selector rule**, such as "every
`compute.googleapis.com/Route` belongs to `networking`". It needs:

- a new decision kind and schema column
- engine changes, because the register would have to evaluate selectors on
  every reconciliation
- precedence rules between a selector and a per-parcel decision
- a story for supersession when two selectors overlap

It also classifies parcels the owner has never seen, which conflicts with the
spirit of S2.11 (decisions bound to what the owner saw). The owner chose
snapshot semantics. Label-based induction already covers standing
classification, through the owner's own labels.

### D2: Selection lives in core as `ParcelFilter`

```go
// core/parcel.go
type ParcelFilter struct {
    AssetType AssetType   // "" does not filter
    Location  Location    // "" does not filter
    Estate    *EstateName // nil does not filter; the commons is a valid value
}
func (f ParcelFilter) IsZero() bool
func (f ParcelFilter) Matches(p Parcel) bool // pure, conjunctive

// core/service.go
func (svc *Service) Parcels(ctx context.Context, f ParcelFilter) ([]Parcel, error)
```

`Parcels` builds on `ListParcels`. It normalizes the estate with
`NewEstateName`, rejects an estate that is neither the commons nor declared
(`ErrEstateUndeclared`), and returns the matches in identity order. Asset
type and location match the canonical observed value exactly. `ListParcels`
keeps its signature, and `cli/refs.go` and the existing tests keep calling it.
`Estate` is a pointer, as in `FindingFilter`, so "no filter" and "the commons"
stay distinct.

`parcels list` moves its `--estate` filtering from the CLI to `Parcels`, and
gains `--asset-type` and `--location`. The listing and a bulk selection then
mean the same thing by the same flags.

*Alternatives rejected:*

- **Filtering in the CLI.** The TUI would have to reimplement it, and S2.14
  puts filtering in the query API. `first-adjudication` D6 made the same call
  for findings.
- **Changing `ListParcels` to take a filter.** It churns every caller and every
  locked test for no gain.
- **Prefix, glob, or substring matching on asset type.** For write commands a
  surprising match is worse than a rejection (`first-adjudication` D2). Exact
  values are visible in the `TYPE` column of `parcels list`.
- **Repeatable flags** (`--asset-type A --asset-type B` meaning A or B). Four
  commands for four asset types are clearer to review with `--dry-run` than
  one command mixing AND across flags with OR within one. Repeatable flags can
  be added later without breaking anything. A repeated flag keeps cobra's
  default (the last value wins). See Open Questions.

### D3: A selection is named parcels together with filter matches

```go
type ParcelSelection struct {
    Parcels []ParcelIdentity // explicitly named
    Filter  ParcelFilter
}
```

The selected set is the named parcels together with the parcels the filter
matches, deduplicated. A zero filter contributes **nothing**. It never means
"every parcel". A selection that resolves to no parcel is rejected
(`ErrEmptySelection`), whether no criteria were given or the criteria
matched nothing. Every named parcel must currently exist
(`ErrUnknownParcel`).

Union is the right reading because a named parcel is an exact, unambiguous
choice by the owner, and a filter builds a set. "These routes, plus that
network" is the natural sentence.

*Alternatives rejected:*

- **Intersection, with filters as guards on named parcels.** A named parcel
  that fails a filter would silently drop out, so the owner named something
  and it was not classified. Rejecting it instead makes the flags mean two
  different things depending on whether names are present.
- **Forbidding names and filters together.** It is simpler, but it blocks a
  sensible use and gains nothing, because the dry run shows the exact set.
- **A zero filter meaning every parcel.** One mistyped command would then
  classify the whole estate. To select every parcel the owner can still say
  so explicitly, for example with `--estate commons`.

### D4: One batch command and one plan query in core

```go
type ParcelBatch struct {
    Selection ParcelSelection
    Fact      RegisteredFact // membership, environment, or title
    Value     string         // estate name, environment, or title
}

type BatchPlan struct {
    Matched []ParcelIdentity // every selected parcel, identity order
    Record  []ParcelIdentity // to be recorded, identity order
    Skipped []ParcelIdentity // already recorded with this value (D6)
    Fact    RegisteredFact
    Value   string           // normalized canonical value
}

type BatchResult struct {
    BatchPlan
    Decisions []Decision // as the log returned them, identity order
}

func (svc *Service) PlanParcelBatch(ctx context.Context, b ParcelBatch) (BatchPlan, error)
func (svc *Service) ClassifyParcels(ctx context.Context, b ParcelBatch) (BatchResult, error)
```

`ClassifyParcels` reconciles **once**. From that output it computes the plan
through the same private function `PlanParcelBatch` uses. If `Record` is
non-empty, it builds one decision per parcel and calls `AppendAll` once. If
`Record` is empty (everything was skipped), it appends nothing and succeeds.
It never calls `AppendAll` with an empty slice.

`PlanParcelBatch` is a query. It runs the same validation and returns the
same rejections, so a dry run fails exactly when the real run would.

*Alternatives rejected:*

- **Three typed batch commands** (`AssignParcels`, `SetParcelsEnvironment`,
  `SetParcelsTitle`), each with its own plan query. That makes six exported
  methods with identical selection and skip logic. One command keyed by
  `RegisteredFact` keeps one code path, and the CLI already maps each verb to
  one fact.
- **A `DryRun bool` on the command.** A command that sometimes does not
  command blurs S2.14's query/command split. A separate query is easier to
  test and is what the TUI will call to render a preview.
- **A CLI loop over the single commands.** It is not atomic (proposal, Why),
  and REVIEW.md flags a CLI write that calls more than one core command.
- **A generic `RecordDecisions([]Decision)` command.** It would let
  presentations build arbitrary decisions and bypass the per-kind validation.

### D5: Validation order and the new rejections

The checks run in this order. Each rejection returns before anything is
appended.

1. **The fact.** It must be membership, environment, or title. Otherwise the
   command fails with `ErrUnclassifiableFact` (new).
2. **The value is normalized and checked without reconciling, exactly as the
   single commands check it.**
   - An environment goes through `NewEnvironment` and must not be unset
     (`ErrInvalidEnvironment`).
   - A title must be `Valid()` (`ErrInvalidTitle`).
   - An estate goes through `NewEstateName`.
3. **Reconcile once. Then check against the register.**
   - A membership target must be the commons or declared
     (`ErrEstateUndeclared`).
   - A filter estate must be the commons or declared (`ErrEstateUndeclared`).
   - Every named parcel must exist (`ErrUnknownParcel`). The error names the
     first unknown identity in identity order.
4. **Resolve the selection.** An empty result fails with `ErrEmptySelection`
   (new), whose message is "selection matches no parcel".
5. **Split the resolved set into `Record` and `Skipped` (D6).**

The single commands and the batch share the value checks through one private
helper, `classificationValue(fact, value) (string, error)`. A refactor moves
the existing checks into it without changing their errors or their order, so
the existing tests pass unchanged.

### D6: Already-recorded parcels are skipped and reported

A selected parcel is skipped when `Register.Record(ParcelSubject(p), fact)`
exists, has provenance **adjudicated**, and holds exactly the batch's
normalized value. Skipped parcels are listed in the plan, the result, and the
echo. A batch whose parcels are all skipped succeeds and records nothing.

A parcel is still recorded when its value comes from anywhere else. A new
decision there changes the register:

- **A value induced from a label.** The decision pins the record, and E6.6
  then defends it against later relabelling.
- **An environment inherited from the estate.** The decision creates the
  parcel's own override, which survives a later change to the estate's
  environment.
- **A default** (commons membership or orphan title with no record). The
  decision pins it, so a later label cannot induce a different value.

Comparing effective values (`p.Estate == target`) would skip all three cases
wrongly. The owner's real estate has no labels, so nothing in production would
reveal the mistake. The scenarios cover all three (adjudication spec "Parcels
already recorded with the value are skipped").

Skipping is the right default for these reasons:

- S2.14 asks for idempotent commands. Running the same batch twice yields the
  same register and the same log.
- An append-only log cannot shed noise later (E6.3), so a redundant decision
  is noise kept forever.
- When a fixed selection is classified again (an asset-type filter or named
  parcels), or a title or environment is set over a set that partly has it,
  overlap with earlier work is expected, not an error. An assignment
  filtered by `--estate commons` is different: its first run moves the
  parcels out of the commons, so a re-run matches nothing and is rejected as
  an empty selection (D3). The cli spec states this, so the owner is not
  surprised.

*Alternatives rejected:*

- **Rejecting the whole batch when any parcel is already recorded.** The
  owner would have to hand-craft a selection that excludes earlier work.
  Overlap is expected, so this would make the common case fail.
- **Recording anyway.** This is noise in an append-only log, and re-running a
  batch would double it.
- **Rejecting a batch where every parcel is skipped.** Re-running a batch
  should succeed, not fail. An empty *selection* is different, because it
  almost certainly means a mistyped filter, and it is rejected (D3).

### D7: Identity order and one decision time

`Record` is sorted by `ParcelIdentity` canonical string, ascending. That is
the order `Register.Parcels()` already uses. Decisions are built in that order
and passed to `AppendAll`, so sequences increase in identity order. Every
decision in the batch carries the same `DecidedAt`, read once from the clock
and normalized to UTC like `svc.append`. The batch was one act of the owner,
and one timestamp keeps it recognizable in a future `decisions list`. The
order is deterministic, so golden files are stable. Reconciliation does not
depend on it, because each decision has its own (subject, fact) key.

*Alternative rejected:* **CLI argument order.** It makes the log depend on
how the command was typed, and a filter has no order of its own.

### D8: `DecisionLog.AppendAll`

```go
// AppendAll records decisions atomically, in slice order: every decision is
// logged with strictly increasing sequences, or none is. It normalizes and
// returns the decisions exactly as Append does. An empty slice succeeds and
// changes nothing.
AppendAll(ctx context.Context, ds []Decision) ([]Decision, error)
```

The implementations:

- **`store/memory`.** It normalizes each decision with the same code as
  `Append`, factored into one helper, and assigns sequences under the mutex
  already held. It cannot fail partway.
- **`store/postgres`.**
  - It runs `pool.BeginTx`, then one `insert ... returning seq` per decision
    in slice order, then commits.
  - Any error rolls back and returns the error, so none of the batch is left.
    Sequences consumed by a rolled-back transaction leave gaps, which the
    port already allows.
  - Encoding the subject and fact is factored out of `Append` into a helper
    shared by both methods.
  - An empty slice returns without opening a transaction.
- **`core.NoDecisions`.** An empty slice returns `nil, nil`. Any other slice
  fails with `ErrNoDecisionLog`, matching `Append`.

`Append` stays on the port. Estates, adjudication and the single-parcel
commands still use it.

*Alternatives rejected:*

- **Replacing `Append` with `AppendAll`.** It shrinks the port, but it churns
  every caller and the locked tests, and a batch of one reads worse at every
  single-decision call site.
- **A multi-row `insert ... values (...), (...) returning seq`.** Postgres
  does not guarantee that `RETURNING` rows come back in `VALUES` order. We
  would have to match each returned row to its input by content, which is
  fragile when two decisions in a batch could be identical. Inserting row by
  row in one transaction is unambiguous, and at personal scale (E4.2) a few
  hundred round trips inside one transaction is acceptable.
- **A transaction or unit-of-work port** (`Begin`/`Commit` exposed to core).
  It leaks a storage concept into core, and `AppendAll` is the only atomic
  unit core needs.

### D9: The single-parcel commands do not become a batch of one

In core, `AssignParcel`, `SetEnvironment` and `SetTitle` keep their
signatures, their behavior, and their single `Append`. In the CLI,
`parcels assign|set-environment|set-title` keep calling them, and their
output stays byte-identical. `parcels_assign.golden` must not change. The
only thing the single and batch commands share is the private value helper
(D5).

*Alternative rejected:* **routing the single commands through the batch.**
Under D6 a single command on an already-recorded parcel would record no
decision. It would then have nothing to echo, and that breaks the
single-decision JSON contract (cli spec "Command output as JSON") and the
existing echo scenario. `SetEnvironment` and `SetTitle` also serve estates,
which the batch does not. Whether the single commands should also become
idempotent is a separate change in observable behavior, so it is an open
question.

### D10: The CLI surface is `parcels bulk assign|set-environment|set-title`

```
cadastre parcels bulk assign          [<parcel>...] <estate>      [selection] [--dry-run]
cadastre parcels bulk set-environment [<parcel>...] <environment> [selection] [--dry-run]
cadastre parcels bulk set-title       [<parcel>...] <title>       [selection] [--dry-run]

selection: --asset-type TYPE  --location LOC  --estate ESTATE
```

The last positional argument is always the value. Any arguments before it
are parcel references (`cobra.MinimumNArgs(1)`). The group sits under the
`parcels` noun, so `parcels --help` shows it and the noun-verb tree from
`first-adjudication` D1 holds. `bulk` is a modifier, and the verbs are the
same three. Each command has exactly one output shape (D11). The single verbs
keep theirs.

For `set-title`, the CLI parses the title with `core.ParseTitle` before
connecting, as `parcels set-title` does. That gives the same early, friendly
error, and core still validates the title.

*Alternatives rejected:*

- **Selection flags on the existing verbs**, as in
  `parcels assign [<parcel>...] <estate> --asset-type ...`.
  - The JSON output would be a decision object for one reference and a batch
    object otherwise. A verb whose top-level JSON type depends on its
    argument count is the breaking-type change REVIEW.md warns about for the
    MCP projection.
  - The skip rule (D6) would also change what the single form does.
- **A top-level `classify` group.** `first-adjudication` D1 already rejected
  it in favor of the noun-verb tree.
- **Sibling verbs** (`parcels assign-many`, `set-title-many`, ...). These are
  three more siblings in `parcels --help`, with names that do not group.
- **The value as a flag** (`--to payments`). It is unlike every other
  classification command, where the value is positional.

### D11: The batch echo

**The text echo.** It reuses `decisionLine` for each recorded decision, so a
batch line reads exactly like a single command's echo. Skipped parcels follow,
then a summary line:

```
decision 12 recorded: classify parcel://compute.googleapis.com/projects/p/global/routes/a membership=networking
decision 13 recorded: classify parcel://compute.googleapis.com/projects/p/global/routes/b membership=networking
skipped parcel://compute.googleapis.com/projects/p/global/routes/c: membership is already networking
2 recorded, 1 skipped
```

**The dry run, in text.**

```
would record: parcel://.../routes/a membership=networking
would record: parcel://.../routes/b membership=networking
would skip: parcel://.../routes/c: membership is already networking
dry run: 2 would be recorded, 1 skipped; nothing was recorded
```

The text echo prints one line per decision, about 50 lines for the largest
type in the owner's estate, and the summary comes **last**, so it stays
visible at the bottom of the terminal. Per-decision lines make the output an
audit of exactly what entered the log, and each line carries the sequence
the owner may later need. The summary does not print a sequence range. The
port allows gaps, and a range would suggest the sequences are contiguous.

**The JSON echo.** It is one object, the same shape for a real run and a dry
run:

```json
{
  "dryRun": false,
  "fact": "membership",
  "value": "networking",
  "matched":  ["//compute.googleapis.com/.../routes/a", "...b", "...c"],
  "skipped":  ["//compute.googleapis.com/.../routes/c"],
  "decisions": [ { "seq": 12, "decidedAt": "...", "kind": "classify", "subject": {...}, "fact": "membership", "value": "networking" }, ... ]
}
```

The rules for this object:

- `decisions` reuses `decisionDTO` unchanged.
- In a dry run, `decisions` is `[]`. The parcels that would be recorded are
  `matched` minus `skipped`, so no placeholder decisions with a zero `seq`
  appear.
- Arrays are `[]`, never `null`.
- `value` is the normalized canonical value core used.
- The DTO lives in `cli/bulk.go`, so `render.go` is not edited.

*Alternatives rejected:*

- **A summary-only text echo** (`52 decisions recorded`). The owner could not
  see which parcels were touched without listing again. The cli spec "echoes
  the recorded decision" asks for the sequence, subject, fact and value of
  what was recorded.
- **A JSON top-level array of decisions.** It has nowhere to put `skipped` or
  `dryRun`, and adding them later would change the type.
- **A `wouldRecord` array on the dry run.** It is redundant with
  `matched` − `skipped`, and adding it later would not break anything.

### D12: Resolving several references

`cli/refs.go` gains `resolveParcels(ctx, svc, refs []string)
([]core.ParcelIdentity, error)`. It calls `ListParcels` once and applies the
same per-reference rule as `resolveParcel`, sharing a helper so that one rule
governs both. It fails on the first reference that is unmatched or
ambiguous, in argument order, with the same error types. It deduplicates
the result, so `vm` and `instances/vm` naming the same parcel count once.
Resolution happens before any core call, so a bad reference leaves no trace
(cli spec "Every bulk reference must resolve before anything is recorded").

### D13: Test layout

- **Core.** A new file `core/service_batch_test.go` traces to the adjudication
  and parcels scenarios.
  - It uses the existing `world` helper from `service_commands_test.go`,
    which is read but not edited.
  - It defines a local `failingLog` that wraps `memory.DecisionLog` and fails
    `AppendAll`, for the scenario "A failed append leaves no partial batch".
- **The decision-log contract.** New subtests in `store/decisionlogtest` cover
  the four "appended in order" scenarios, so both logs run them.
- **Postgres.** The rollback scenario is a Postgres-only test in a new file,
  `store/postgres/decisions_batch_test.go`. It mirrors
  `TestDecisionRejectedAppendLeavesLogUnchanged`, with a bogus-kind decision
  last in the batch. The memory log cannot be made to fail on content, so this
  test cannot live in the shared suite.
- **`NoDecisions`.** Its scenario is tested in core.
- **CLI.** `cli/bulk_test.go` covers the bulk commands, and the
  `parcels list` filter scenario goes in `cli/parcels_test.go`.
  - A local `bulkSurveyor` (routes, a subnetwork, colliding `vm` names) is
    built with the existing `fakeResource` helper. `cli_test.go` is not
    edited.
  - The golden files are `parcels_bulk_assign.golden`,
    `parcels_bulk_dry_run.golden` and `parcels_bulk_skipped.golden`.
- **Clocks and times.** Test clocks stay microsecond-or-coarser (`day(n)`,
  `t0`), so the echoed `decidedAt` values match either log.

## Risks / Trade-offs

- **[Risk] A survey can run between the batch's reconcile and its
  `AppendAll`.** A parcel could vanish, or an estate's state could change.
  → This is the same window the single commands have today. The
  `AppendAll` transaction makes the batch atomic against other appends, but
  not against reconciliation input. The register still guards the partition
  on replay (`Register.applies`), so E6.2 holds whatever is logged. Closing
  the window needs validation inside the store transaction, which is out of
  scope.
- **[Trade-off] Re-running an assignment filtered by `--estate commons` is
  rejected, not skipped.** Its parcels have left the commons. → The cli spec
  states it, and the message says the selection matches no parcel.
- **[Risk] A broad filter classifies more than the owner meant.** → Use
  `--dry-run`. The empty-selection rejection catches a mistyped value. A zero
  filter never means every parcel (D3). Decisions are append-only, but any
  mistake can be superseded by a later batch, for example `parcels bulk
  assign commons <same selection>`.
- **[Trade-off] The per-decision echo is long for large batches.** → The
  summary line comes last, and `-o json` is available for scripting.
- **[Trade-off] A few hundred single-row inserts in one Postgres
  transaction.** → This is fine at personal scale (E4.2). Revisit with
  `COPY` or `unnest` if batches ever grow by orders of magnitude.
- **[Trade-off] A batch reconciles twice in the CLI**, once to resolve
  references and once in core. → `first-adjudication` D5 already accepted
  this cost.

## Migration Plan

There is no schema migration. `AppendAll` uses the existing `decisions`
table, its constraints, and its append-only triggers. Adding a method to the
port is a compile-time change, and every implementation is in this
repository. Group 1 of tasks.md lands the port change and all three
implementations together, so the build never breaks. Rollback means reverting
the change. Decisions a batch recorded are ordinary classify decisions and
stay valid.

## Owner Decisions

Confirmed by the owner on 2026-12-20:

- S2.24 is reworded in the planning PR to cover classifying parcels singly or
  as a selection, recorded all or nothing.
- The single-parcel commands keep recording repeat decisions; they do not skip
  a no-op (D9).
- Repeatable selection flags are left out (D2).
- `parcels list` gains `--asset-type` and `--location`, sharing the bulk
  selection's filter.
- A survey between a batch's validation and its append is an accepted risk,
  the same window the single commands already have.
- Re-running a bulk command whose filtered parcels have all left the filtered
  estate is rejected as an empty selection.

## Open Questions

None of these changes this change's specs or tasks. Each would be its own
follow-up.

- **Should the single-parcel commands also skip a no-op?** Deferred by the
  owner. Today `parcels assign vm payments` run twice records two decisions.
  Making it idempotent would change what it echoes when nothing is recorded
  (D9).
- **Repeatable selection flags** (`--asset-type A --asset-type B`, OR within a
  flag). Deferred by the owner; these can be added later without breaking
  anything (D2).
