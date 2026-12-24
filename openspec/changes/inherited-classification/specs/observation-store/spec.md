# Spec Delta

## MODIFIED Requirements

### Requirement: A starter fact vocabulary is extracted per parcel

For every observed resource, the store SHALL hold change-log rows for the
facts: existence, asset type, location, name, display name, key type, labels,
and the parcel it is part of, where present. A display name that is empty or
only whitespace counts as not present. (S2.19; vocabulary grows in later
changes.)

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

#### Scenario: Part-of is stored for a key

- **WHEN** a survey observes a service account key as part of its service
  account
- **THEN** the store holds a row for the key naming the service account's parcel
