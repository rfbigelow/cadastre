# observation-store Specification

## Purpose

Temporal persistence of observations as a change-log: per-fact rows valid over
an interval of survey time, so unchanged facts are not re-stored and diffs are
queries, with the raw survey payload retained alongside.

## Requirements

### Requirement: Observations are stored as change-log fact rows

Each observation SHALL be decomposed into per-fact rows carrying valid-from /
valid-to bounds keyed on survey time. A fact unchanged since the previous
survey SHALL NOT produce a new row; its existing row remains valid. A changed
fact SHALL close the prior row at the new survey time and open a new one.
(S2.19, S3.5.)

#### Scenario: Unchanged fact is not re-stored

- **WHEN** two consecutive surveys observe the same value for a fact
- **THEN** the store holds one row for that fact, valid across both surveys

#### Scenario: Changed fact closes and opens rows

- **WHEN** a survey observes a different value for a fact than the previous
  survey did
- **THEN** the prior row's validity ends at the new survey time and a new row
  begins there with the new value

### Requirement: A starter fact vocabulary is extracted per parcel

For every observed resource, the store SHALL hold change-log rows for the
facts: existence, asset type, location, name, display name, key type, and
labels, where present. A display name that is empty or only whitespace counts
as not present. (S2.19; vocabulary grows in later changes.)

#### Scenario: Facts extracted from a CAI observation

- **WHEN** a survey observes a resource with an asset type, location, name,
  and labels
- **THEN** the store holds a change-log row for each of those facts plus
  existence

#### Scenario: Display name is stored beside the name

- **WHEN** a survey observes a resource named `1234567890` with display name
  `Training images`
- **THEN** the store holds a name row with `1234567890` and a display name row
  with `Training images`

#### Scenario: Blank display name is not stored

- **WHEN** a survey observes a resource with no display name, or one that is
  empty or only whitespace
- **THEN** the store holds no display name row for it, and its name row is
  unaffected

#### Scenario: Renaming a display name is a change

- **WHEN** a resource's display name differs between two consecutive surveys
- **THEN** a diff over those surveys reports the display name with its old and
  new values, and no change to the name

### Requirement: Raw survey payload is retained

The raw source payload backing each observation SHALL be retained, linked to
its survey, so future fact extraction and debugging can reach evidence the
starter vocabulary does not cover. (S2.19 groundwork; supports later S2.11
normalization work.)

#### Scenario: Raw payload retrievable

- **WHEN** the owner asks for the raw payload behind a parcel's observation in
  a given survey
- **THEN** the payload as received from the source is returned

### Requirement: Diffs between surveys are queries

The store SHALL answer what changed for a parcel, or across the estate,
between two survey times as a query over the change-log, without replaying
source payloads. (S2.19.)

#### Scenario: Diff across two surveys

- **WHEN** a fact changed value between survey T1 and survey T2
- **THEN** a diff query over [T1, T2] reports that fact with its old and new
  values
