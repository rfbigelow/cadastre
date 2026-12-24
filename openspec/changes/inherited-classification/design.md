# Design: inherited-classification

## Context

See proposal.md for motivation. What shapes the approach:

- `Register.Environment` already inherits: the parcel's record, else its
  estate's, else unset. An inherited value is resolved on read and is not a
  record. `Membership` and `Title` go straight from the record to a default.
- Listings, filters, members, finding counts and rules all read effective
  values through those three methods.
- Cloud Asset Inventory reports a parent for nearly every resource. In all
  eight surveys recorded so far, the one service account key's parent was
  exactly its service account's parcel identity. For almost everything else it
  was the project.
- A covering survey that doesn't report a fact closes it
  (`close-unreported-facts`).
- No starter rule reads title.

## Goals / Non-Goals

**Goals:** a rotated key needs no new decision, and title resolves the way
environment does.

**Non-Goals:** a general resource hierarchy.

## Decisions

### D1: The surveyor decides what is a part; core only follows it

Add a fact, `part-of`, whose value is the identity of another parcel. The CAI
surveyor records it only for `iam.googleapis.com/ServiceAccountKey`, from the
parent the source reports. Core knows that a part follows its whole, and nothing
about Google types.

- *Rejected: record every reported parent and let all parcels follow it.* The
  project is the parent of nearly everything, so assigning the project would
  empty the commons and hide what the owner has not judged.
- *Rejected: record every parent, and have core pick the asset types that
  follow.* That puts Google types in core.
- *Rejected: derive the account from the key's name.* The source reports the
  parent directly.

A key cannot exist without its account, so a missing parent means "not observed",
never "observed absent" (E6.5). The surveyor then handles it as it does a
resource without data: it records the rest of the scope and marks the scope
failed, so an earlier `part-of` stays current.

- *Rejected: treat a missing parent like any other optional fact.* The covered
  scope would close `part-of`, and one omission would drop the key into the
  commons and reopen its findings.

### D2: A part follows its whole only while it has no membership record

| Effective value | 1st | 2nd, if following | 3rd |
|---|---|---|---|
| membership | own record | the whole's membership | commons |
| environment | own record | the whole's effective environment | the estate's, else unset |
| title | own record | the whole's effective title | the estate's, else `orphan` |

A parcel is *following* when it has no membership record, induced or
adjudicated, and the parcel it is part of currently exists. When it is
following, the second column decides, even if the result is unset or `orphan`.

So an `estate` label on a key wins over its account, and assigning a key to the
commons detaches it. A key in a different estate from its account takes that
estate's environment and title, not the account's.

- *Rejected: inherit membership only.* A key would ignore its account's own
  environment or title and could raise a finding its account does not have.

### D3: Inherited values are not records

`Record` returns nothing for an inherited value, as for environment today. No
new provenance is needed, no pin can be overwritten (E6.6), and no
classification drift can arise from inheritance. Batch commands skip only
parcels whose adjudicated record already holds the value, so explicitly setting
an inherited value still records it.

- *Rejected: an `induced-from-parent` record.* It would store a copy of
  another parcel's value, and need rules for when the two disagree.

### D4: Following goes one level

A part takes the whole's value as resolved without any following of its own. A
loop or a self-reference therefore cannot recurse, and membership stays total
(E6.2) whatever a source reports. No source reports a part of a part.

- *Rejected: follow chains with a cycle guard.* It is more code for a case that
  does not exist.

### D5: Title inherits like environment

Owner's decision on #17. The cost: something Google created automatically shows
as `deliberately-mine` in an estate with that title until the owner overrides
it.

- *Rejected: only clarify the help text.* It keeps `orphan` on parcels whose
  estate the owner has already titled.

## Risks / Trade-offs

- [Bulk commands can detach keys] `parcels bulk assign --estate a b` also
  records each key that is in `a` by following, and those keys no longer follow.
  → Correct at the time, but the next rotated key follows its account again,
  which the same command also moved.
- [A pin cannot be undone] No command removes a record, so a key that was ever
  assigned never follows again, and a parcel with its own title never tracks its
  estate's. → Intended (E6.6). Rotation replaces system-managed keys, and the
  replacement follows; user-managed keys stay pinned.
- [A source that never reports a key's parent keeps the survey partial] → It is
  visible as a partial survey, and has not happened in any recorded survey.
- [The account is outside the surveyed scopes, or was deleted first] → The key
  has nothing to follow, so it is in the commons and visible as a finding.
- [Decisions on a key's findings] When a key starts following, a failing rule
  can start passing. Its finding disappears and the decision stays in the log.

## Migration Plan

1. Install the new binary. Titles inherit immediately; no survey is needed.
2. Run `cadastre sync`. Keys gain their `part-of` fact and follow from then on.
   `diff` shows the new fact once.

Rollback: reinstall the old binary. It ignores the extra fact rows, and no
decision was written.
