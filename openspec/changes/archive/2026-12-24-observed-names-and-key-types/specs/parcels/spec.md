# Spec Delta

## ADDED Requirements

### Requirement: Parcels carry their observed display name and key type

The parcel query SHALL return each parcel's currently observed display name and
key type, and SHALL leave either unset when it was not observed. (S2.1, S2.14,
S2.19, E6.5.)

#### Scenario: Observed values are returned

- **WHEN** a parcel was observed with display name `Training images`, a service
  account key with key type `system-managed`, and parcels are queried
- **THEN** the first carries that display name and no key type, and the second
  that key type and no display name

#### Scenario: Parcels surveyed before the facts existed

- **WHEN** the only survey of a parcel recorded neither fact, and parcels are
  queried
- **THEN** the parcel is returned with both unset and its other facts intact

### Requirement: Display name and key type do not affect classification

A parcel's display name and key type SHALL NOT change its membership, title, or
environment, and under the starter rules SHALL NOT raise, resolve, or reopen a
finding. (S2.2, S2.11, E6.3.)

#### Scenario: Decisions hold when the facts first appear

- **WHEN** a finding on a parcel is adjudicated, and the next survey observes
  the same facts plus a display name and a key type for the first time
- **THEN** the finding stays resolved with the same fingerprint, and the
  parcel's estate, title, and environment are unchanged

#### Scenario: System-managed key is an ordinary parcel

- **WHEN** a system-managed key is surveyed with no decisions and no labels
- **THEN** it is in the commons with title orphan, and has the same two open
  findings as any other unclassified parcel
