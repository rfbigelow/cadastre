# Tasks: stable-aggregate-waivers

## Notes for the implementer

- The groups are serial: group 2 uses the API from group 1.
- Each test names the spec scenario it covers in a comment. Use the fakes and
  in-memory stores only.
- No existing test should need to change. If one fails, the code is wrong.
- If `.claude/state/tests-locked` exists, a hook blocks edits to `*_test.go`.
  Ask the owner to lift it.
- Every task ends with `make verify` exiting 0, in addition to its own check.

## 1. Summaries in the recording fact view

- **Touches:** `core/facts.go`, `core/rule.go`, `core/evidence.go`, the new
  test file `core/summary_test.go`, `REVIEW.md`.

- [ ] 1.1 Add `Facts.Summarize` and the separate fingerprint basis (design D1,
      D2, D3), and have the evaluator digest the basis. Note on `Evidence`
      that a finding's fingerprint may digest a summary.
      - Verify in `core/summary_test.go`, using test-only rules, the
        conformance-rules scenarios "A summary ignores order and
        repetition", "Reads outside a summary still count",
        "Rules without a summary are unaffected" and "Unobservable read inside
        a summary".
      - Also verify that a nested summary enters the evidence but not the
        fingerprint.
- [ ] 1.2 Update `REVIEW.md`: under E6.5, a summary that lets an unobservable
      read produce anything but `unknown` is a blocker; and a rule's summary
      must determine its verdict. Verify by reading the rendered section
      against design D3 and the Risks list.

## 2. Single-location rule

- **Touches:** `core/rules/starter.go`, the new test files
  `core/rules/single_location_test.go` and `core/single_location_test.go`,
  `README.md`.
- **Depends on:** group 1.

- [ ] 2.1 Make `EstateSingleLocation` summarize its regions (design D4).
      - Verify in `core/rules/single_location_test.go` the scenario "A summary
        is recorded with the reads it summarizes", and that moving a member
        between zones of one region leaves the fingerprint unchanged.
      - Verify that `TestAggregatePredicateDetectsDisagreement` still passes
        unmodified (scenario "Evidence covers aggregate reads").
- [ ] 2.2 Verify in `core/single_location_test.go`, through `Reconcile` with
      the starter rules and a waiver in the log, the six scenarios of
      "Single-location decisions hold while the region set is unchanged" and
      the findings scenario "Material change alters the fingerprint".
- [ ] 2.3 Update the README Status section with the new behavior and the
      one-time re-adjudication (design D5). Verify that it matches the
      Migration Plan.

## 3. Integration check

- [ ] 3.1 Run `openspec validate --all --strict`, and confirm that
      `git diff --stat main -- cli store surveyor cmd` is empty.

## Workflow follow-up

- The owner re-adjudicates the reopened `estate-single-location` findings in
  the real register after merging.
- Archive the change and sync its specs. Close #15.
