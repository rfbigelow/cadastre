# Review guide

The AI reviewer reads this file. Also read CLAUDE.md for the architecture,
conventions and vocabulary that the rules below refer to. The invariants are
defined in `requirements/environment/e6-invariants.md`.

## Blockers (must fix before merge)

Invariants (E6). Any change that breaks one is a blocker:

- **E6.1 read-only:** any create, update or delete call against GCP, or
  credentials or scopes wider than read-only.
- **E6.2 partition:** a parcel can end up in no estate, or in more than one; or
  a parcel with its own membership record follows the parcel it is part of
  (inherited-classification D2).
- **E6.3 append-only decisions:** decisions updated, deleted or pruned instead
  of superseded; a migration that drops, disables, or bypasses the
  `decisions` append-only triggers, or that updates or deletes decision rows;
  a multi-decision core command that appends through more than one
  `Append`/`AppendAll` call, or an `AppendAll` implementation that is not a
  single transaction, because a rejected batch must leave no trace
  (bulk-classification D4, D8).
- **E6.4 rebuildable:** state that exists only in a projection (register,
  findings, scores) and could not be rebuilt by replaying observations and
  decisions; or reconciliation output that depends on the order a port
  returns facts or decisions in (decisions apply in `Seq` order, via
  `core.InSequence`).
- **E6.5 coverage:** absence treated as "observed absent" without checking the
  survey's coverage, or `unknown` scored as a failure; or a rule's summary
  (`Facts.Summarize`) that lets an unobservable read produce anything but
  `unknown`; or a fact closed when its own source did not observe the parcel in
  a covered scope, or closed outside the survey's `SaveSurvey` transaction
  (close-unreported-facts D1, D2).
- **E6.6 pins:** re-induction that overwrites a pinned (adjudicated) record
  instead of raising a finding; or an inherited value stored as a record
  (inherited-classification D3).

Architecture:

- `core/` reaching GCP, storage or rendering. `core/arch_test.go` catches
  imports; also look for the same thing done indirectly, such as GCP types
  passed in through a port.
- Mutations that bypass core commands, or presentations (`cli/`, the TUI)
  that touch Postgres directly.
- An impure reconciliation engine: clock, I/O or randomness inside it instead
  of passed in.

Tests:

- New behavior or a bug fix without a test, or a test that doesn't trace to
  a spec scenario.
- A rule that summarizes its reads (`Facts.Summarize`) when the summary does
  not determine its verdict, so a material change would not reopen a decision;
  or one without tests of which changes reopen a decision and which don't.
- Tests that call live GCP.
- A test weakened or changed to make failing code pass.

Specs and changes (`openspec/`):

- A requirement without a WHEN/THEN scenario that a test could check.
- A requirement that doesn't cite the PEGS ids it derives from (S2.x, S3.x,
  E6.x).
- A proposal that doesn't say which S2/S3 sections it implements and which it
  defers.
- Code whose behavior contradicts a scenario in the change it implements.

## Worth mentioning (not blocking)

- Synonyms for the cadastral vocabulary (estate, parcel, title, survey,
  commons, register, finding, decision) in code, CLI text or specs.
- Renaming or removing a CLI JSON field, or changing its type: this breaks
  the future MCP projection (S2.25, G6.2). Adding a field does not.
- A PR title whose type doesn't match the change, or a breaking change (as
  defined in CLAUDE.md) without `!`: the title sets the next version and the
  changelog entry.
- A CLI write command that calls more than one core command, or that fills in
  a fingerprint the owner did not supply (decisions are bound to the evidence
  the owner saw, S2.11).
- A bulk CLI command whose `--dry-run` does not go through the core plan
  query (`PlanParcelBatch`), or a selection whose zero filter selects every
  parcel instead of nothing (bulk-classification D3, D4).
- CLI golden files under `cli/testdata/` that changed without a matching
  change in behavior.
- README "Status", CLAUDE.md or specs that no longer match the code.

## Ignore

- Formatting, `go vet`, build and test results: `make verify` runs in CI.
- OpenSpec structure and syntax: `openspec validate --all --strict` runs in CI.
- Release PRs from release-please (`chore(main): release ...`): the version and
  `CHANGELOG.md` are generated.
- The contents of reusable workflows from `rfbigelow/ci-workflows`; they are
  reviewed in that repo.
