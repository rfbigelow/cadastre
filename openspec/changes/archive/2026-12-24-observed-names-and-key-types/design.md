# Design: observed-names-and-key-types

## Context

See proposal.md for motivation. What shapes the approach:

- `observe` in `surveyor/cai/cai.go` turns one asset into observations. Its
  `displayName` helper actually computes the *name*: the last path segment.
- Facts are stored as `(subject, fact, value)` text rows, so a new fact key
  needs no migration.
- `StarterSuppliers` in `core/facts.go` lists the fact keys by hand. A key
  missing there reads as unobservable instead of absent.
- In the surveys recorded so far, `displayName` is a plain string on Vertex AI
  datasets and service accounts. Datasets shared display names (21 distinct
  among 27). They have since left the estate, so today only a service account
  has one; its name is its email address. `keyType` appears only on service
  account keys, as `SYSTEM_MANAGED`. No user-managed key has been observed, so
  `USER_MANAGED` comes from the IAM API's definition.

## Goals / Non-Goals

**Goals:** make parcels recognizable using data the survey already fetches,
without changing any register value, finding, or fingerprint.

**Non-Goals:** using either fact in a rule or a filter. Rules can read them
later through `Facts.Surveyed` without further groundwork.

## Decisions

### D1: Two new fact keys, extracted at survey time

Add `FactDisplayName` (`display-name`) and `FactKeyType` (`key-type`) with
typed values, and add both to `StarterSuppliers`.

- *Rejected: read them from the raw payload when listing.* It would put source
  formats behind a core query, and the change-log would not track renames.
- *Rejected: put the display name into the existing name fact.* That loses the
  name, and every affected parcel would show a false rename.

### D2: The adapter translates; core stores a neutral value

The CAI surveyor maps `SYSTEM_MANAGED` to `system-managed` by lowercasing and
replacing `_` with `-`, so a type Google adds later is still recorded. It reads
`keyType` only from `iam.googleapis.com/ServiceAccountKey`, since other asset
types may use the field for something else. Missing, empty, and
`KEY_TYPE_UNSPECIFIED` record nothing.

A display name is trimmed of surrounding whitespace by its core constructor.
Case and inner spacing are kept, because the owner chose them. A value that
isn't a string is ignored.

- *Rejected: a closed set of key types in core.* A new type would fail the
  survey or be dropped.
- *Rejected: treat a missing type as user-managed.* It conflates "not observed"
  with a value (E6.5).

### D3: Label system-managed keys instead of skipping them

Owner's decision. Skipping would hide something the source reported, and keys
already registered would look as if they had been deleted.

### D4: Display name gets its own column

The text columns become `NAME`, `DISPLAY NAME`, `TYPE`, and so on, with `-`
where no display name was observed. The listing spec said "display name" where it
meant the name; its delta corrects that.

- *Rejected: show the display name in `NAME`, falling back to the name* (raised
  in #16). It would hide a service account's email behind a less specific
  label, and `NAME` would stop being usable as a parcel reference. Parcels
  sharing a display name would also look alike.
- *Cost:* a wider table, mostly `-` in the current estate.

### D5: Key type is shown inside `TYPE`

Text output appends it in parentheses. A separate column would be empty for
nearly every parcel. JSON keeps `assetType` plain and adds `keyType`, and
`--asset-type` still matches the plain asset type.

### D6: Control characters are replaced only in text output

Display names are free text, so a tab or newline would break the table and an
escape sequence could reach the terminal. The text renderer replaces each
control character with a space. The stored fact and JSON keep the observed
value, which JSON encoding escapes.

### D7: Display names are not references

`matchParcel` in `cli/refs.go` stays as it is. Accepting a display name that
happens to be unique today would break scripts when a second parcel takes it.

## Risks / Trade-offs

- [A removed display name stays listed] Both stores close a fact only when a new
  value replaces it or the whole parcel is observed absent. If a display name
  is cleared while its parcel remains, the last value stays current. → Accepted
  here, as the effect is a stale label. **Labels already have this gap, with
  more serious effects:** a removed `estate` or `environment` label can keep
  inducing a value. That needs its own change, which would cover these facts
  too ([#24](https://github.com/rfbigelow/cadastre/issues/24)).
- [Key type may suggest findings are handled] → The proposal and README say
  that labeled keys still need classifying.
- [Scripts that parse the text table by position break] → JSON is the form for
  scripting (S2.25), and it only gains fields.

## Migration Plan

1. Install the new binary. Until the next survey, listings show no display
   names or key types.
2. Run `cadastre sync`. Both facts are recorded from then on; earlier surveys
   are not backfilled. No decision reopens.

Rollback: reinstall the old binary. It ignores the extra fact rows.
