# Tasks: first-adjudication

## Dependencies and parallelism

Groups run in this order:

1. Groups 1 and 6 first, in parallel.
2. Then group 2.
3. Then groups 3, 4 and 5, in parallel.
4. Then group 7.

**Parallel-safe groups.** These groups touch disjoint files:

- Group 1 (core) and group 6 (docs). Neither depends on the other.
- Groups 3 (parcels), 4 (estates) and 5 (findings). All three depend only on
  groups 1 and 2.

Each group in a set can go to its own worktree. Group 2 is the serial seam:

- It splits `cli/cli.go`.
- It wires `Root()` to the three noun commands, so groups 3 to 5 never edit
  `cli.go`.
- It owns the shared test fixture, so they never edit `cli_test.go`.

**Testing conventions.**

- Tests in groups 3 to 5 set up state through the core `Service` that the
  fixture exposes, not through another group's CLI commands. That keeps the
  three groups independent.
- Scenarios that span groups are tested once, end to end, in group 7.
- Each test names the scenario it covers in a comment.
- Tests use `store/memory` and `surveyor/fake` only. They never use Postgres
  or GCP.

**Locked tests.** While `.claude/state/tests-locked` exists, a hook blocks
edits to `*_test.go`. Write each group's tests before that lock is in place,
or ask the owner to lift it.

**Done means.** Every task ends with `make verify` exiting 0, in addition to
the check it names.

**Prerequisite.** `postgres-decision-log` is planned as a separate change. No
task here touches `cmd/cadastre/` or `store/postgres/`, and no persistence
requirement is added here (that change owns the `decision-log` capability).
Both decision logs normalize `DecidedAt` and `Expiry` to UTC truncated to
microseconds on append. Test clocks and golden files that show decision
times must therefore use microsecond-or-coarser instants (the fixture's
`day(n)` is whole seconds).

## 1. Core support (parallel-safe with group 6)

- **Touches:** `core/decision.go`, `core/service.go`, and the new test files
  `core/handle_test.go` and `core/service_first_adjudication_test.go`.
- **Depends on:** nothing.

- [ ] 1.1 Add `FindingID.Handle() string`: the lowercase hex SHA-256 of the
      subject's canonical form, the fact's canonical form, and the drift type,
      joined by `\x1f` (design D3). Verify with tests for the findings
      scenarios "Handle survives changed evidence" and "Distinct identities
      have distinct handles". For the first, run reconcile, then a survey
      that changes the evidence, then reconcile again, with the fake surveyor
      and the memory store.
- [ ] 1.2 Add `Fact *FactRef` to `FindingFilter` and apply it in
      `Service.Findings` (D6). Verify with a test for the findings scenario
      "Filter by fact", plus a check that a nil `Fact` filters nothing.
- [ ] 1.3 Add `ErrWaiverWithoutReason` and reject `OutcomeWaive` when the
      trimmed reason is empty. Do this before reconciling, next to the expiry
      check (D7). Verify with tests for the adjudication scenarios "Waiver
      without a reason rejected" (log unchanged, finding still open) and
      "Accept-model without a reason accepted". Also confirm that the existing
      `service_properties_test.go` random-command property still passes. If
      that property generates waivers, give them a non-empty reason, or treat
      the new rejection as allowed. Record which in the commit body.

## 2. CLI foundation (serial; after group 1)

- **Touches:**
  - `cli/cli.go`
  - The new files `cli/render.go`, `cli/refs.go`, `cli/parcels.go`,
    `cli/estates.go` and `cli/findings.go`
  - `cli/cli_test.go`
  - The new test files `cli/refs_test.go` and `cli/parcels_test.go`
- **Depends on:** group 1, because `Handle()` is used by `refs.go`.

- [ ] 2.1 Split `cli/cli.go` by noun (D11), changing no behavior.
      - Move `parcels list` and `parcelDTO` into `parcels.go`, behind
        `a.parcelsCmd(output)`.
      - Create `estates.go` and `findings.go` holding only the
        `a.estatesCmd(output)` and `a.findingsCmd(output)` group commands,
        with no subcommands yet.
      - Have `Root()` add all three.

      Verify that `go test ./cli` passes with every existing golden file
      byte-identical.
- [ ] 2.2 Switch the fixture in `cli_test.go`:
      - Use `memory.NewDecisionLog()` and
        `core.WithClock(func() time.Time { return day(1) })`.
      - Expose the `*core.Service` and the log.
      - Add a `logUnchanged(t, before)` helper that compares `All()`.
      - Add a multi-parcel fake surveyor seed in which every last segment
        is unique (for example `/instances/vm` and `/instances/db`), so that
        `vm` names one parcel in groups 3 to 7, and a helper that syncs it.
      - Add a separate collision seed that adds `/disks/vm` beside
        `/instances/vm`. Only the resolver tests in `refs_test.go` use it.
      - Move the existing parcels tests into `parcels_test.go`.

      Verify that all existing CLI tests pass unchanged against the new
      fixture.
- [ ] 2.3 Add the subject and decision DTOs to `render.go`, following the D9
      table (`?` fields omitted when empty, `kind`/`seq`/`decidedAt`/`subject`
      always present). Add the decision echo: the one-line text form from D10,
      and the decision object for `-o json`. Verify with a unit test in
      `refs_test.go` or a new `render_test.go`. Feed it a classify decision and
      an adjudicate decision, and check that the JSON parses with the expected
      keys and that the text line matches D10.
- [ ] 2.4 Implement `resolveParcel` and `resolveFinding` in `refs.go` (D2, D5):
      - full identity or whole-segment suffix for parcels;
      - a handle prefix of at least 4 characters for findings, matched
        against all findings including resolved ones;
      - typed `ErrNoMatch` and `ErrAmbiguous` errors, the ambiguity error
        listing the candidates.

      Verify with tests in `refs_test.go` for the cli scenarios "Full identity
      resolves", "Segment suffix resolves", "Partial segment does not match",
      "Ambiguous suffix rejected", "Unique prefix resolves", "Ambiguous prefix
      rejected" (generate fixture parcels until two handles share 4
      characters, as in D12), "Unknown prefix rejected", and "Prefix too short
      rejected".

## 3. Parcels commands (parallel-safe with groups 4 and 5)

- **Touches:** `cli/parcels.go`, `cli/parcels_test.go`, and
  `cli/testdata/parcels_*.golden`.
- **Depends on:** group 2.

- [ ] 3.1 `parcels list` gets:
      - an ENVIRONMENT column, rendered `-` when unset (D10);
      - an `--estate` filter that checks the estate through `svc.Estate`
        first, so an undeclared name is rejected.

      Regenerate `parcels_list.golden` with `go test ./cli -update` and review
      the diff: only the new column. Verify with tests for "Listing after a
      survey", "Listing reflects classification" (state seeded through core),
      "Listing the commons", and "Filtering by an undeclared estate is
      rejected".
- [ ] 3.2 Add `parcels assign <parcel> <estate>`, which resolves the parcel and
      calls `AssignParcel`, then echoes the decision. Verify with tests for:
      - "Echo after assignment", with a golden file
        `parcels_assign.golden` and the JSON form;
      - "Assigning back to the commons";
      - "Assignment to an undeclared estate rejected from the command line"
        (log unchanged);
      - "Unknown parcel leaves no trace";
      - "Assignment clears the assignment finding", asserted through
        `svc.Findings` rather than `findings list`.
- [ ] 3.3 Add `parcels set-environment <parcel> <env>` and
      `parcels set-title <parcel> <title>` through `SetEnvironment` and
      `SetTitle` with `ParcelSubject`. Verify with tests for "Setting a
      parcel's title and environment" and for an invalid title being rejected
      with core's message and the log unchanged.

## 4. Estates commands (parallel-safe with groups 3 and 5)

- **Touches:** `cli/estates.go`, `cli/estates_test.go`, and
  `cli/testdata/estates_*.golden`.
- **Depends on:** group 2.

- [ ] 4.1 Add `estates list`, with the text table and the JSON estate object
      from D9 and D10. Verify with tests for "Only the commons before any
      declaration" and "Declared estates carry spec and status", with golden
      file `estates_list.golden` and a JSON round-trip.
- [ ] 4.2 Add `estates show <estate>`, which lists spec, status and member
      identities. Verify with tests for "Showing an estate" (golden file
      `estates_show.golden`) and "Showing an undeclared estate is rejected".
- [ ] 4.3 Add `estates declare`, `estates set-environment` and
      `estates set-title` through `DeclareEstate`, `SetEnvironment` and
      `SetTitle` with `EstateSubject`, each echoing the decision. Verify with
      tests for:
      - "Declaring and classifying an estate", asserting that the log grows by
        exactly three and checking the result through `svc.Estate`;
      - "Duplicate declaration rejected from the command line" (log
        unchanged);
      - declaring `commons` being rejected.

## 5. Findings commands (parallel-safe with groups 3 and 4)

- **Touches:** `cli/findings.go`, `cli/findings_test.go`, and
  `cli/testdata/findings_*.golden`.
- **Depends on:** group 2.

- [ ] 5.1 Add `findings list`, with the text table and the JSON finding object
      from D9 and D10 (`decision` set to `null` when there is none). Verify
      with tests for:
      - "First reconciliation from the command line" (golden file
        `findings_list.golden`);
      - "Resolved findings are hidden by default", with the adjudication
        seeded through core;
      - "JSON carries full identifiers": a 64-character handle and
        fingerprint, and a structured subject.
- [ ] 5.2 Add the filters `--estate`, `--parcel`, `--rule`, `--drift`,
      `--state` and `--all`. They map to `FindingFilter`. The estate is
      checked through `svc.Estate`, the parcel resolved with `resolveParcel`,
      and drift and state validated against the core constants. Verify with
      tests for "Filter by rule", "Filter by estate", "Filter by parcel, drift
      type, and state", "Include resolved findings", and "Invalid filter value
      rejected".
- [ ] 5.3 Add `findings show <finding>`, which prints the full fingerprint,
      the claims, the evidence tuples and the effective decision. Verify with
      tests for "Showing a conformance finding" (golden file
      `findings_show.golden`) and "Showing an adjudicated finding" (waiver
      seeded through core with a reason and an expiry).
- [ ] 5.4 Add `findings adjudicate <finding> <outcome> --fingerprint FP
      [--reason R] [--expires T]`. Validate the outcome and parse `--expires`
      as in D8. Resolve the finding, check the fingerprint prefix (at least 8
      characters), then pass the full current fingerprint, or the supplied
      value unchanged if it does not match (D4), to `Adjudicate`. Echo the
      decision. Verify with tests for:
      - "Adjudicating with the abbreviated fingerprint", asserting that the
        logged decision carries the full fingerprint;
      - "Stale fingerprint rejected from the command line", where the evidence
        is changed by a second fake survey;
      - "Missing or short fingerprint rejected" and "Unknown outcome
        rejected";
      - "Accept-reality refused for conformance": the error mentions `waive`,
        the log is unchanged, and the finding is still open;
      - "Accept-reality on classification drift", with the pin and label
        seeded through core and the fake surveyor;
      - "Waive with a date expiry", with the expiry exactly
        2027-02-01T00:00:00Z (end of the named day, D8);
      - "Waive without a reason rejected", "Expiry on a non-waiver rejected"
        and "Malformed expiry rejected".

## 6. Docs (parallel-safe with group 1)

- **Touches:** `REVIEW.md` and `README.md`.
- **Depends on:** nothing in this change. `postgres-decision-log` also edits
  README "Status" and REVIEW.md (its decision-log append-only rules). These
  edits land after that change and must merge with its text. Extend its
  wording; do not rewrite it.

- [ ] 6.1 Add a "worth mentioning" item to REVIEW.md: renaming or removing a
      CLI JSON field, or changing its type, breaks the future MCP projection
      (S2.25, G6.2), and adding a field does not. Also add: CLI write commands
      must go through a single core command, and the CLI must never fill in a
      fingerprint the owner did not supply. Verify by rereading REVIEW.md
      against design D4 and D9.
- [ ] 6.2 Update the README "Status" section. Describe `first-adjudication` as
      bringing CLI queries (estates, findings) and classification and
      adjudication commands, depending on `postgres-decision-log` for
      persistence. List the new commands in any command list README carries.
      Verify that every command named in README exists in design D1.

## 7. Integration (serial; after groups 3, 4 and 5)

- **Touches:** the new test file `cli/workflow_test.go`.

- [ ] 7.1 Add an end-to-end test of the hand-assignment workflow over the
      memory store and the fake surveyor:
      1. `sync`.
      2. `findings list` shows two open conformance findings per parcel.
      3. `estates declare payments`.
      4. `parcels assign vm payments`.
      5. `findings list` no longer shows vm's `parcel-assigned` finding.
      6. `estates set-environment payments prod`.
      7. `findings list --estate payments` is empty.
      8. `estates list` shows `payments` with one member and zero open
         findings.

      Verify that the test passes and traces to "Assignment clears the
      assignment finding", "Declaring and classifying an estate" and "Listing
      reflects classification".
- [ ] 7.2 Add a test that runs every classification and adjudication command
      with a `Surveyors` factory that fails if it is invoked. Verify that the
      test covers "Commands never survey" and that the factory is never
      called.
- [ ] 7.3 Run `make verify` (exit 0) and `openspec validate --all --strict`
      (pass), and paste both outputs in the pull request.

## Workflow follow-up

- Land on a `feat/first-adjudication` branch through a pull request, merged
  with a merge commit. Groups 1 to 5 and 7 can merge before or after
  `postgres-decision-log`. Group 6's README and REVIEW.md edits land after it.
  If this change merges first, carry group 6 in a follow-up commit once the
  prerequisite has merged.
- After merge, archive the change with `openspec archive first-adjudication`
  so the deltas sync into `openspec/specs/`.
