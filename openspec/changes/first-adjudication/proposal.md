# Proposal: first-adjudication

## Why

`first-reconciliation` built the register, the engine, findings, and
adjudication in core, but the owner cannot reach any of it: the CLI only lists
parcels and freshness, and every parcel still shows as the commons. This change
delivers M3's "CLI usable end-to-end" for reconciliation (P3): the owner can
list estates and findings, see why a finding exists, declare estates, classify
parcels, and adjudicate findings from the command line, every write going
through the existing core commands (S2.14).

The first real use shapes the ergonomics. The real estate has 216 parcels in
one GCP project and no labels, so every parcel starts in the commons with two
conformance findings (`parcel-assigned`, `environment-set`), and the owner will
assign parcels by hand. Full CAI names are long, so the CLI needs short,
stateless ways to name a parcel or a finding on the command line.

## Prerequisite

This change depends on **`postgres-decision-log`**, which is planned
separately. That change adds the Postgres adapter for the existing
`core.DecisionLog` port and wires it in `cmd/cadastre/main.go` in place of
`core.NoDecisions{}`. Without it the binary's write commands fail with
`core.ErrNoDecisionLog`, and every query still shows the commons. This change
does **not** touch `store/postgres` or `cmd/cadastre/main.go`. Its tests run
against `store/memory` (observation store and decision log) and the fake
surveyor, never Postgres. The code and spec work can merge before or after
the prerequisite. The README "Status" and REVIEW.md edits land after it,
because it edits the same sections. The binary is not usable end to end until
both have merged.

## What Changes

- **Query commands (S2.23):**
  - `estates list` shows the commons and each declared estate with its spec
    (environment, title) and status (member count, open-finding count).
  - `estates show <estate>` shows one estate with its member parcels.
  - `findings list` shows the findings that need attention by default. Its
    filters are estate, parcel, rule, drift type, state, and "include
    resolved".
  - `findings show <finding>` gives G5.3's "why they differ": both claims,
    the evidence tuples, the full fingerprint, and the effective decision.
  - `parcels list` gains an environment column (effective environment) and an
    `--estate` filter, so the owner can list what is still in the commons.
- **Classification and adjudication commands (S2.24):**
  - Estate commands: `estates declare`, `estates set-environment`, and
    `estates set-title`.
  - Parcel commands: `parcels assign` (assigning to `commons` removes a parcel
    from its estate), `parcels set-environment`, and `parcels set-title`.
  - `findings adjudicate <finding> <outcome>` for accept-reality,
    accept-model, or waive. It takes a required `--fingerprint`, a `--reason`,
    and, for a waiver only, an `--expires`.
  - Each command calls exactly one core command, echoes the recorded decision,
    and on rejection exits non-zero with core's message, appending nothing.
- **Identifiers on the command line:**
  - A parcel is named by its full identity or by any unique path-segment
    suffix of it (`vm`, `instances/vm`).
  - A finding is named by a prefix of its **handle**, a stable digest of the
    finding identity that core derives. Text output shows the first 8
    characters of the handle.
  - Ambiguous and unmatched references are rejected and the candidates are
    listed.
- **Output formats (S2.25):** every new command renders text by default and
  JSON with `-o json`. The JSON field set for estates, parcels, findings, and
  decisions is fixed in design.md as the basis for a future MCP projection
  (G6.2). REVIEW.md gains a convention that renaming or removing a JSON field
  is a breaking change.
- **Small core additions:**
  - `FindingFilter` gains a fact (rule) filter.
  - `FindingID` gains a `Handle()`.
  - `Adjudicate` rejects a waiver without a reason, because the glossary says
    a waiver carries a reason.
  - No other core command or query changes. The engine is untouched.

### PEGS coverage

- **Implements:**
  - S2.23 query commands for estates, parcels, findings, and freshness (which
    already exists). Scores are excluded.
  - S2.24 adjudication and classification commands, including estate
    declaration.
  - S2.25 text and JSON output.
  - S3.1 CLI query and command subcommands. Sync already exists.
  - It exercises S2.10 and S2.14 through the CLI.
  - It preserves E6.1 (no command acts on the estate) and E6.3 (commands only
    append).
- **Deliberately defers:**
  - S2.12 scores and the `score` query. Scoring is M4.
  - S2.13 rebuild and the `rebuild` command.
  - S2.20 Postgres decision log. That is the prerequisite change.
  - S2.21 materialized projections. Reconciliation stays computed on read.
  - S2.31 on-demand survey.
  - S2.26–S2.29 TUI.
  - Bulk assignment of many parcels in one command, a CLI view of the
    decision log, and a CLI view of standing divergences. Each is an open
    question for the owner (see design.md, Open Questions).

## Capabilities

### New Capabilities

None. The CLI behavior extends the existing `cli` capability.

### Modified Capabilities

- `cli`:
  - Adds the estates and findings queries, the classification and
    adjudication commands, identifier resolution for parcels and findings,
    rejection reporting, and "commands never survey".
  - The parcels listing gains an effective-environment column and an estate
    filter.
  - JSON output requirements extend to write commands.
- `findings`:
  - The findings query gains a filter by fact (rule name).
  - Findings gain a stable handle derived from their identity.
- `adjudication`:
  - A waiver must carry a reason. The list of rejection reasons grows
    accordingly.

## Impact

- `cli/`:
  - `cli.go` is split by noun into `parcels.go`, `estates.go`, `findings.go`,
    shared resolution in `refs.go`, and shared rendering in `render.go`.
  - New test files and golden files under `cli/testdata/`.
  - The CLI test fixture switches from `core.NoDecisions{}` to
    `memory.NewDecisionLog()` with a fixed clock.
- `core/`:
  - `FindingID.Handle()`, `FindingFilter.Fact`, and the waiver-reason check in
    `Adjudicate`, each with tests.
  - No new ports and no engine change.
- `parcels_list.golden` changes, because the text listing gains an
  ENVIRONMENT column.
- REVIEW.md gains the JSON-stability convention. README's Status section is
  updated.
- No new external dependencies. `cmd/cadastre`, `store/postgres`, and
  `surveyor/*` are untouched.
