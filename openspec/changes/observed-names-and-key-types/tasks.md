# Tasks: observed-names-and-key-types

## Notes for the implementer

- Groups 2 and 3 both depend on group 1. They touch disjoint files and are
  parallel-safe with each other.
- Each test names the spec scenario it covers in a comment. Use stubs, fakes,
  and invented names only: the repo is public.
- If `.claude/state/tests-locked` exists, a hook blocks edits to `*_test.go`.
  Ask the owner to lift it.
- Every task ends with `make verify` exiting 0, in addition to its own check.

## 1. Facts and parcels in core

- **Touches:** `core/fact.go`, `core/facts.go`, `core/parcel.go`,
  `core/service.go`, `surveyor/fake/fake.go`, and core tests.

- [ ] 1.1 Add the two fact keys and value types (design D1, D2), and list both
      keys in `StarterSuppliers`. Verify that the display name constructor trims
      surrounding whitespace and keeps case, and that an unobserved value on a
      covered parcel reads as absent, not unobservable.
- [ ] 1.2 Add both fields to `Parcel`, fill them in `parcelsAndRegister`, and
      let the fake surveyor supply them. Verify the scenarios of "Parcels carry
      their observed display name and key type".
- [ ] 1.3 Verify, through the fake surveyor and in-memory stores, the scenarios
      of "Display name and key type do not affect classification" and the
      observation-store scenarios "Display name is stored beside the name" and
      "Renaming a display name is a change".

## 2. CAI surveyor (parallel-safe with group 3)

- **Touches:** `surveyor/cai/cai.go`, `surveyor/cai/cai_test.go`.
- **Depends on:** group 1.

- [ ] 2.1 Rename the existing `displayName` helper to say that it computes the
      name, then record the display name (design D2). Verify the scenario
      "Blank display name is not stored", that a non-string value is ignored,
      and that `TestTranslation` passes unmodified.
- [ ] 2.2 Record the key type (design D2). Verify the four scenarios of
      "Service account keys are observed whatever their type".

## 3. Parcel listing (parallel-safe with group 2)

- **Touches:** `cli/parcels.go`, `cli/parcels_test.go`, `cli/refs_test.go`,
  `cli/testdata/parcels_list.golden`, `README.md`.
- **Depends on:** group 1.

- [ ] 3.1 Render the display name column, the key type, and the JSON fields
      (design D4, D5, D6). Verify the scenarios "Listing display names",
      "Listing key types" and "Control characters cannot break the text
      listing". Refresh the golden file and check that the new column is its
      only difference.
- [ ] 3.2 Verify the scenario "Display name as a reference is rejected". No
      change to `cli/refs.go` is expected (design D7).
- [ ] 3.3 Update the README Status section: the new facts, that they appear
      after the next `sync`, and that labeled keys still need classifying.
      Verify that it matches the Migration Plan.

## 4. Integration check

- [ ] 4.1 Run `openspec validate --all --strict`, and confirm that
      `git diff --stat main -- store cmd` is empty.

## Workflow follow-up

- The owner runs `sync` against the real estate and checks that the service
  account's display name and the system-managed key's type are listed.
- Archive the change and sync its specs. Close #16 and #18.
