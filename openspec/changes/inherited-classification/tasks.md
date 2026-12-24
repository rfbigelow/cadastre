# Tasks: inherited-classification

## Notes for the implementer

- Group 2 depends on group 1. Group 3 depends only on task 1.1, and touches
  different files from group 2.
- Each test names the spec scenario it covers in a comment. Use stubs, fakes,
  and invented names only: the repo is public.
- If `.claude/state/tests-locked` exists, a hook blocks edits to `*_test.go`.
  Ask the owner to lift it.
- Every task ends with `make verify` exiting 0, in addition to its own check.

## 1. The part-of fact and title inheritance

- **Touches:** `core/fact.go`, `core/facts.go`, `core/register.go`,
  `core/view.go`, `surveyor/fake/fake.go`, `cli/estates.go`,
  `requirements/`, and core tests.

- [x] 1.1 Add the `part-of` fact key and its value, list it in
      `StarterSuppliers`, and let the fake surveyor supply it (design D1).
      Verify the observation-store scenario "Part-of is stored for a key".
- [x] 1.2 Make `Register.Title` inherit the estate's title (design D5), and say
      so in the `estates set-title` help. Verify the three new scenarios of
      "Title is recorded on estates and parcels" and the register scenario
      "Setting an inherited value records it", for a single command and a batch.
- [x] 1.3 Update S2.1 (its rules and the PARCEL queries and table) and the
      glossary's *title*, *parcel* and *commons* entries for inheritance and
      parts. Verify that they agree with the estates delta, using the PEGS
      review checklist.

## 2. Following in the register

- **Touches:** `core/register.go`, core tests, `REVIEW.md`.
- **Depends on:** group 1.

- [x] 2.1 Resolve membership, environment and title for a part as design D2 and
      D4 describe. Verify every scenario of "A part follows the parcel it is part
      of", "Inherited membership is not a record", and "Listing shows inherited
      values".
- [x] 2.2 Extend the partition property test so that some parcels are part of
      others, loops included. Verify the scenario "Partition holds under any
      command sequence", and that existing tests pass with no changed assertion.
- [x] 2.3 Add to REVIEW.md, under E6.2 and E6.6, that a parcel with its own
      membership record never follows another, and that an inherited value is
      never stored as a record.

## 3. CAI surveyor

- **Touches:** `surveyor/cai/cai.go`, `surveyor/cai/cai_test.go`, `README.md`.
- **Depends on:** task 1.1.

- [x] 3.1 Record `part-of` for service account keys from the reported parent
      (design D1), and fail the scope when a key has none, as `errMissingData`
      does for missing data. Verify the four scenarios of "A service account key
      is observed as part of its service account".
- [x] 3.2 Update the README Status section: titles inherit at once, and keys
      follow their service account after the next `sync`. Correct the sentence
      saying that a system-managed key still needs classifying like any other
      parcel. Verify that it matches the Migration Plan.

## 4. Integration check

- [x] 4.1 Run `openspec validate --all --strict`, and confirm that
      `git diff --stat main -- store cmd core/engine.go core/rules` is empty.

## Workflow follow-up

- The owner runs `sync` against the real estate, and checks that the key follows
  its service account unless pinned, and that untitled members of titled estates
  show the estate's title.
- Archive the change and sync its specs. Close #17 and #26.
