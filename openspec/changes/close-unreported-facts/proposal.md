# Proposal: close-unreported-facts

## Why

When a resource still exists but a survey no longer reports one of its facts,
cadastre keeps the last value as current
([#24](https://github.com/rfbigelow/cadastre/issues/24)). A removed `estate` or
`environment` label therefore keeps classifying the parcel. The register then
holds a value no current observation supports, and no finding says so.

## What Changes

- **Ingest closes facts the source stopped reporting.** When a survey observes
  a parcel in a covered scope without a fact the same source reported before,
  that fact ends at the survey time. This applies to labels, location, display
  name, key type, and any fact added later.
- **Failed scopes still prove nothing.** A fact stays current unless the parcel
  was observed in a scope the survey covered (E6.5).
- **Removing a label takes effect at the next survey.** Membership or
  environment induced from it is no longer held. Pinned records are unaffected.
- **A resource without its data makes the scope partial.** If Cloud Asset
  Inventory lists a resource but omits its contents, its facts were not
  observed. The scope is marked failed, so nothing in it is closed.

**Visible effect to accept:** removing an `environment` label can change a
parcel's effective environment to its estate's without raising a finding. This
is how induced records already follow a *changed* label.

### PEGS coverage

- **Implements:** S2.19 (a fact's valid interval ends when it stops being
  observed), S2.2 (induced records follow current observations), and S2.17
  (coverage stays honest when a source omits a resource's data).
- **Preserves:** E6.3, E6.4, E6.5 and E6.6.
- **Deliberately defers:**
  - Existence drift findings (S2.7).
  - A finding or notice when an induced value disappears.
  - Closing facts supplied by enrichment sources (S2.16); none exist yet.
  - Detecting the absence of whole parcels after the surveyed scopes change.
- **Requirements books:** no change. No interface in S3 changes.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `observation-store`: a fact no longer reported for an observed parcel is
  closed.
- `register`: induction ends when the label it came from is removed.
- `survey`: a resource listed without its data makes its scope partial.

## Impact

- `core/service.go`: ingest computes the facts to close, as it does for absent
  parcels. `core/facts.go` answers whether a source supplies a fact.
- `core/ports.go`: `Store.SaveSurvey` gains a parameter. Both stores and the
  existing test calls are updated.
- `store/memory` and `store/postgres`: apply the closures in the same
  transaction.
- `surveyor/cai`: the missing-data check.
- `cli/`, the engine and the rules do not change. No migration and no new
  dependency.
- `REVIEW.md` and README Status are updated.
