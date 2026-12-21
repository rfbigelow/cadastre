# Proposal: bulk-classification

## Why

The owner's estate has 216 parcels, all in the commons with title orphan and no
labels. 170 of them belong to four asset types: 52
`serviceusage.googleapis.com/Service`, 46 `compute.googleapis.com/Route`, 45
`compute.googleapis.com/Subnetwork`, and 27 `aiplatform.googleapis.com/Dataset`.
`first-adjudication` gave the owner one command per parcel. Classifying the
estate that way is impractical. A shell loop over single commands can fail
partway and leave half a batch in the decision log, but a rejected command
must leave no trace (S2.14). This change resolves the "Bulk assignment" open
question in `archive/2026-12-19-first-adjudication/design.md`. The owner
classifies many parcels in one command, and that command records all of its
decisions or none.

## What Changes

- **A core parcel filter (S2.14 query API).** `ParcelFilter` selects parcels
  by asset type, location and estate (the commons included). Criteria combine
  conjunctively. A new `Parcels(ctx, ParcelFilter)` query applies it, so the
  CLI and the future TUI share one selection rule.
- **A core batch classification command (S2.14, S2.1, S2.10).**
  - It takes a parcel selection (a filter and/or explicit parcel identities),
    a registered fact (membership, environment or title) and one value.
  - At command time it resolves the selection to the concrete parcels that
    match (snapshot semantics) and validates the value and every parcel with
    the same checks as the single-parcel commands.
  - It then appends one ordinary classify decision per parcel, atomically and
    in identity order. All decisions in a batch carry one decision time.
  - A parcel whose register already holds an adjudicated record with the
    target value is skipped and reported, so re-running a batch is idempotent.
  - A selection that matches no parcel is rejected.
  - A companion plan query returns the same result without appending. It
    backs `--dry-run` and the future TUI.
- **A decision-log port addition (S2.20, E6.3).** `DecisionLog.AppendAll`
  appends a slice of decisions atomically: all are logged, in slice order, or
  none are. It is implemented in `store/memory` and in `store/postgres` (one
  transaction), and `core.NoDecisions` rejects it. The decision schema and
  the engine do not change.
- **CLI (S2.24, S2.25, S3.1).**
  - A new `parcels bulk assign|set-environment|set-title` group. Each takes
    zero or more parcel references followed by the value, plus `--asset-type`,
    `--location`, `--estate` and `--dry-run`.
  - Each command echoes every recorded decision, every skipped parcel and a
    summary line. With `-o json` it prints one batch object.
  - `parcels list` gains `--asset-type` and `--location`, so the listing and
    a bulk selection use the same filter.
  - The existing single-parcel commands and their output are unchanged.
- **Not a standing rule.** A bulk command does not record a selector. Parcels
  that appear later land in the commons as usual.

### PEGS coverage

- **Implements:**
  - S2.24, classification of parcels, extended to many parcels per command.
  - S2.14, a new core command and query, transactional and idempotent.
  - S2.25, text and JSON output for the batch result.
  - S3.1, new CLI subcommands.
  - It exercises S2.1 and S2.10 (classifications are decisions).
  - It preserves E6.2 (membership values are validated as today, and the
    register still guards the partition), E6.3 (the batch only appends) and
    E6.4 (each decision is an ordinary classify decision, replayed as today).
- **Deliberately defers:**
  - Standing selector rules that classify future parcels.
  - Bulk adjudication of findings and bulk estate commands.
  - Free-text validation of values, a `decisions list` view,
    `findings list --standing`, and freshness headers on queries. These
    remain open questions from `first-adjudication`.
  - S2.12 scores, S2.13 rebuild, S2.21 materialized projections, and the
    S2.26–S2.29 TUI.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `parcels`: parcels can be selected by a filter of asset type, location and
  estate.
- `adjudication`: parcels are classified in batches, resolved at command time,
  all or nothing, with already-recorded parcels skipped.
- `decision-log`: a batch of decisions is appended atomically, in order.
- `cli`:
  - Adds the `parcels bulk` commands with selection, dry run, and the batch
    echo.
  - `parcels list` gains asset-type and location filters.
  - The single-decision echo and JSON requirements are scoped to
    single-subject commands, and a bulk JSON scenario is added.

## Impact

- `core/`:
  - New code: `ParcelFilter`, the `Parcels` query, the batch command and its
    plan query (`ParcelBatch`, `BatchPlan`).
  - New rejections: `ErrEmptySelection` and `ErrUnclassifiableFact`.
  - `DecisionLog.AppendAll` on the port, and `NoDecisions.AppendAll`.
  - Single-parcel commands keep their signatures and behavior.
- `store/memory`, `store/postgres`: `AppendAll`. Postgres runs it in one
  transaction. No migration.
- `store/decisionlogtest`: new shared-suite subtests for `AppendAll`.
  `store/postgres` gains a rollback test.
- `cli/`:
  - New `parcels bulk` commands and the batch JSON and text echo, in a new
    file `cli/bulk.go`.
  - Multi-reference resolution in `cli/refs.go`.
  - `parcels list` gains the new filters.
  - New golden files.
- README Status and REVIEW.md are updated.
- `cmd/cadastre` and `surveyor/*` are untouched. No new dependencies.
