# Proposal: inherited-classification

## Why

The owner has to repeat decisions the register could already answer. Google
rotates system-managed service account keys, and each new key lands in the
commons with two open findings, even when its service account is assigned
([#26](https://github.com/rfbigelow/cadastre/issues/26)). Setting an estate's
title leaves its members listed as `orphan`, although setting its environment
reaches them ([#17](https://github.com/rfbigelow/cadastre/issues/17)).

## What Changes

- **A service account key follows its service account.** A key with no
  membership record of its own belongs to its service account's estate, and
  takes the account's environment and title unless it has its own.
- **Surveys record what a key is part of.** The new observed fact is recorded
  only for service account keys. A key listed without a parent makes the survey
  partial, so it cannot fall out of its estate by omission.
- **Parcels inherit their estate's title,** as they already do its environment.
  A parcel's own title still wins. `orphan` remains the title of a parcel with
  nothing to inherit: one in the commons, or in an estate with no title.
- **Inherited values are not records.** Nothing is written to the decision log
  or the register, so inheritance follows later changes and never overrides a
  pin.

Listings change on upgrade: untitled parcels in a titled estate show that
estate's title at once, and keys move at the next `sync`.

### PEGS coverage

- **Implements:** S2.1 (title inheritance, and parcels that are part of
  another), S2.2 (resolution when there is no record), S2.15 and S2.19 (one more
  fact from the Cloud Asset Inventory survey).
- **Preserves:** E6.2 (one estate per parcel), E6.3, E6.5 (a failed survey moves
  nothing) and E6.6 (a pin always wins).
- **Deliberately defers:**
  - Inheritance for any other kind of parcel (S2.1); see design D1.
  - Marking inherited values in listings (S2.23). Environment has no mark today.
  - Inducing a title from who created a resource (S2.2).
  - Rules that exempt system-managed keys (S2.8).
- **Requirements books:** S2.1 and the glossary (E1) are updated, since both
  describe inheritance as covering environment only.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `survey`: a service account key is observed as part of its service account.
- `observation-store`: the fact vocabulary gains what a parcel is part of.
- `estates`: parts follow their whole, and title is inherited from the estate.
- `register`: a missing record can resolve to an inherited value.
- `parcels`: the commons is where a parcel lands with nothing to follow.

## Impact

- `core/`: one fact key, the supplier table, and the register's three
  effective-value methods. The engine and the rules do not change.
- `surveyor/cai` and `surveyor/fake`: supply the new fact.
- `cli/`: help text only.
- `store/` and `cmd/`: untouched. No migration and no new dependency.
- `requirements/`, README and REVIEW.md are updated.
