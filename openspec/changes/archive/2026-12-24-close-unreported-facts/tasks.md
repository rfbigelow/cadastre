# Tasks: close-unreported-facts

## Notes for the implementer

- Group 2 is parallel-safe with group 1: they touch disjoint files.
- Each test names the spec scenario it covers in a comment. Use the fakes,
  stubs, and invented names only: the repo is public.
- The `SaveSurvey` signature change requires editing the existing calls in
  `store/postgres/store_test.go`. Add the new argument and nothing else; no
  assertion changes.
- The Postgres tests skip silently without Docker. Confirm that they ran.
- If `.claude/state/tests-locked` exists, a hook blocks edits to `*_test.go`.
  Ask the owner to lift it.
- Every task ends with `make verify` exiting 0, in addition to its own check.

## 1. Closing facts at ingest

- **Touches:** `core/service.go`, `core/facts.go`, `core/ports.go`,
  `store/memory/memory.go`, `store/postgres/store.go`, their tests, `REVIEW.md`,
  `README.md`.

- [x] 1.1 Add the parameter to `Store.SaveSurvey` and its contract comment, and
      have both stores close the given rows in the same transaction (design D1,
      D3). Verify in Postgres the scenarios "Removed labels are closed", "Diff
      reports the closed fact", "A fact reported again opens a new row" and
      "Failed ingest closes nothing".
- [x] 1.2 Compute the facts to close in `IngestSurvey` (design D2). Verify every
      scenario of "A fact no longer reported for an observed parcel is closed"
      through the service with the fake surveyor and the in-memory store,
      except "Failed ingest closes nothing", which 1.1 covers.
- [x] 1.3 Verify the four scenarios of "Removing a label ends what it induced"
      through the service. No change to `core/register.go` is expected.
- [x] 1.4 Update `REVIEW.md` under E6.5: closing a fact without a covered
      observation of its parcel by the fact's source is a blocker, and so is
      closing one outside the survey's own `SaveSurvey` transaction. Update
      README Status with the new behavior. Verify both against design D1, D2
      and the Migration Plan.

## 2. Missing data in the CAI surveyor (parallel-safe with group 1)

- **Touches:** `surveyor/cai/cai.go`, `surveyor/cai/cai_test.go`.

- [x] 2.1 Mark the scope failed when a listed asset has no data, after observing
      the rest of the scope (design D4). Verify the scenarios "Other resources
      are still observed" and "Data without optional fields is complete".

## 3. Integration check

- **Depends on:** groups 1 and 2.

- [x] 3.1 Verify the scenario "Missing data does not read as removed facts"
      through the service, with the CAI surveyor over a stub lister and the
      in-memory store.
- [x] 3.2 Run `openspec validate --all --strict`, and confirm that
      `git diff --stat main -- cli cmd core/engine.go core/register.go core/rules`
      is empty.

## Workflow follow-up

- The owner runs `sync` and confirms that no parcel's classification changed.
- Archive the change and sync its specs. Close #24.
